// Command drill rehearses what a cluster's operators hope never to do, on
// containers that stand in for machines: each node is a privileged
// container on a network of its own, with the real daemon, talked to over
// its console API as an operator's tools would.
//
//	go run ./scripts/drill restore   # lose the whole cluster, bring it back from one backup
//	go run ./scripts/drill upgrade   # replace the build of a running cluster node by node
//
// On real machines the steps are the same; each step prints what it does.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var (
	image   = flag.String("image", "testudo-netns:12", "the image the nodes run in")
	network = flag.String("network", "testudo-drill", "the container network")
	subnet  = flag.String("subnet", "172.30.0.0/24", "the network's addresses")
	oldRef  = flag.String("from", "origin/main", "upgrade: the build to start from (a git reference)")
	keep    = flag.Bool("keep", false, "leave the containers running at the end")
)

func main() {
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: drill [flags] restore|upgrade")
		os.Exit(2)
	}
	var err error
	switch flag.Arg(0) {
	case "restore":
		err = restoreDrill()
	case "upgrade":
		err = upgradeDrill()
	default:
		err = fmt.Errorf("unknown drill %q", flag.Arg(0))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "drill failed:", err)
		os.Exit(1)
	}
	fmt.Println("drill passed")
}

func step(format string, args ...any) { fmt.Printf("== "+format+"\n", args...) }

func run(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// build compiles the daemon from dir into out.
func build(dir, out string) error {
	cmd := exec.Command("go", "build", "-o", out, "./cmd/testudo")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("build in %s: %v: %s", dir, err, b)
	}
	return nil
}

// ---- nodes ----------------------------------------------------------------

type node struct {
	name, ip, container string
	bin                 string // the daemon inside the container
	pw                  string
	hc                  *http.Client
}

func ipOf(n int) string {
	prefix := strings.TrimSuffix(strings.SplitN(*subnet, "/", 2)[0], "0")
	return fmt.Sprintf("%s%d", prefix, 10+n)
}

// newNode starts a machine (container) for a node; bins is mounted at
// /opt.
func newNode(name, machine string, n int, bins string) (*node, error) {
	nd := &node{name: name, ip: ipOf(n), container: "testudo-drill-" + machine, bin: "/opt/new/testudo"}
	_, _ = run("docker", "rm", "-f", nd.container)
	if _, err := run("docker", "run", "-d", "--name", nd.container, "--hostname", name, "--network", *network, "--ip", nd.ip,
		"--privileged", "-v", bins+":/opt:ro", *image, "sleep", "infinity"); err != nil {
		return nil, err
	}
	jar, _ := cookiejar.New(nil)
	nd.hc = &http.Client{Jar: jar, Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return nd, nil
}

func (n *node) exec(args ...string) (string, error) {
	return run("docker", append([]string{"exec", n.container}, args...)...)
}

// start runs the daemon with the node's build.
func (n *node) start() error {
	cmd := fmt.Sprintf("%s web --listen 0.0.0.0:8080 --storage /var/lib/testudo --db /var/lib/testudo/testudo.db --node-name %s --cluster-raft %s:7946 --cluster-api %s:7947 >>/var/lib/testudo-stderr.log 2>&1",
		n.bin, n.name, n.ip, n.ip)
	_, err := run("docker", "exec", "-d", n.container, "sh", "-c", "mkdir -p /var/lib/testudo && exec "+cmd)
	return err
}

func (n *node) stop() error {
	_, err := n.exec("sh", "-c", "for p in $(pidof testudo); do kill -TERM $p; done; for i in $(seq 1 75); do pidof testudo >/dev/null || exit 0; sleep 0.2; done; for p in $(pidof testudo); do kill -KILL $p; done; exit 0")
	return err
}

// login waits for the console and logs in as the administrator.
func (n *node) login() error {
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		if n.pw == "" {
			if out, err := n.exec("cat", "/var/lib/testudo-stderr.log"); err == nil {
				if m := regexp.MustCompile(`password: (\S+)`).FindStringSubmatch(out); m != nil {
					n.pw = m[1]
				}
			}
		}
		if n.pw != "" {
			res, err := n.hc.PostForm(n.base()+"/login", url.Values{"username": {"testudo"}, "password": {n.pw}})
			if err == nil {
				res.Body.Close()
				if res.StatusCode == http.StatusSeeOther {
					return nil
				}
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	log, _ := n.exec("tail", "-20", "/var/lib/testudo-stderr.log")
	return fmt.Errorf("%s: the console did not come up:\n%s", n.name, log)
}

func (n *node) base() string { return "http://" + n.ip + ":8080" }

// relogin logs in again with pw, after the node's users changed.
func (n *node) relogin(pw string) error {
	n.pw = pw
	jar, _ := cookiejar.New(nil)
	n.hc.Jar = jar
	return n.login()
}

// call sends a request to the node's API and decodes the answer into out.
func (n *node) call(method, path string, body, out any) error {
	var rd io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		rd = bytes.NewReader(raw)
	}
	req, _ := http.NewRequest(method, n.base()+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Origin", n.base())
	res, err := n.hc.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("%s %s %s: %s %s", n.name, method, path, res.Status, strings.TrimSpace(string(raw)))
	}
	if res.Header.Get("Testudo-Pending") != "" {
		if err := n.call("POST", "/api/v1/apply/confirm", nil, nil); err != nil {
			return err
		}
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}

type clusterStatus struct {
	Member  bool   `json:"member"`
	Quorum  bool   `json:"quorum"`
	Leader  string `json:"leader"`
	Members []struct {
		ID    string `json:"id"`
		Build string `json:"build"`
		Role  string `json:"role"`
	} `json:"members"`
}

func (n *node) status() (clusterStatus, error) {
	var st clusterStatus
	err := n.call("GET", "/api/v1/cluster", nil, &st)
	return st, err
}

func (n *node) aliases() (int, error) {
	var list []map[string]any
	err := n.call("GET", "/api/v1/aliases", nil, &list)
	return len(list), err
}

func wait(what string, d time.Duration, ok func() bool) error {
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if ok() {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return errors.New("never: " + what)
}

// form makes a cluster of the nodes: init on the first, a token each for
// the others.
func form(nodes ...*node) error {
	if err := nodes[0].call("POST", "/api/v1/cluster/init", nil, nil); err != nil {
		return err
	}
	for _, n := range nodes[1:] {
		if err := join(nodes[0], n); err != nil {
			return err
		}
		// A member takes the cluster's users: its administrator is the
		// cluster's now.
		if err := n.relogin(nodes[0].pw); err != nil {
			return err
		}
	}
	return allVote(nodes[0], len(nodes))
}

// allVote waits until the cluster has n members, each of them a voter.
func allVote(via *node, n int) error {
	return wait(fmt.Sprintf("%d voters with a leader", n), 90*time.Second, func() bool {
		st, err := via.status()
		if err != nil || !st.Quorum || len(st.Members) != n {
			return false
		}
		for _, m := range st.Members {
			if m.Role != "leader" && m.Role != "voter" {
				return false
			}
		}
		return true
	})
}

func join(via, n *node) error {
	var tok struct {
		Token string `json:"token"`
	}
	// A member that just came up announces what it can do within seconds;
	// until then the cluster may refuse a token.
	var err error
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(time.Second) {
		if err = via.call("POST", "/api/v1/cluster/token", map[string]any{"voter": true}, &tok); err == nil {
			break
		}
	}
	if err != nil {
		return err
	}
	return n.call("POST", "/api/v1/cluster/join", map[string]any{"token": tok.Token}, nil)
}

// writeAliases makes count aliases through n. While the leadership moves
// a write may be refused for a moment (no leader, or another one by now);
// it is tried again, as an operator would.
func writeAliases(n *node, prefix string, count int) error {
	for i := range count {
		body := map[string]any{"name": fmt.Sprintf("%s-%d", prefix, i), "type": "host", "entries": []string{fmt.Sprintf("192.0.2.%d", 10+i)}}
		var err error
		for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(time.Second) {
			err = n.call("POST", "/api/v1/aliases", body, nil)
			if err == nil || !(strings.Contains(err.Error(), " 421 ") || strings.Contains(err.Error(), " 503 ") || strings.Contains(err.Error(), "connect")) {
				break
			}
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// sameModel waits until every node has want aliases.
func sameModel(want int, nodes ...*node) error {
	for _, n := range nodes {
		if err := wait(fmt.Sprintf("%s has %d aliases", n.name, want), 60*time.Second, func() bool {
			got, err := n.aliases()
			return err == nil && got == want
		}); err != nil {
			return err
		}
	}
	return nil
}

func setup() (bins string, cleanup func(), err error) {
	// What an earlier drill left.
	if out, _ := run("docker", "ps", "-aq", "--filter", "name=testudo-drill-"); strings.TrimSpace(out) != "" {
		_, _ = run("docker", append([]string{"rm", "-f"}, strings.Fields(out)...)...)
	}
	_, _ = run("docker", "network", "rm", *network)
	if _, err := run("docker", "network", "create", "--subnet", *subnet, *network); err != nil {
		return "", nil, err
	}
	bins, err = os.MkdirTemp("", "testudo-drill-")
	if err != nil {
		return "", nil, err
	}
	cleanup = func() {
		if *keep {
			fmt.Println("containers kept; remove them with: docker rm -f $(docker ps -aq --filter name=testudo-drill-) && docker network rm " + *network)
			return
		}
		if out, _ := run("docker", "ps", "-aq", "--filter", "name=testudo-drill-"); strings.TrimSpace(out) != "" {
			_, _ = run("docker", append([]string{"rm", "-f"}, strings.Fields(out)...)...)
		}
		_, _ = run("docker", "network", "rm", *network)
		os.RemoveAll(bins)
	}
	return bins, cleanup, nil
}

// ---- the drills -------------------------------------------------------------

// restoreDrill: a cluster of three is lost with every machine; one
// member's backup brings it back on new machines, with its model and its
// identity, and new members join it.
func restoreDrill() error {
	bins, cleanup, err := setup()
	if err != nil {
		return err
	}
	defer cleanup()
	step("build the daemon")
	if err := build(".", filepath.Join(bins, "new", "testudo")); err != nil {
		return err
	}
	step("three machines, one cluster, a model")
	var nodes []*node
	for i, name := range []string{"n1", "n2", "n3"} {
		n, err := newNode(name, name, i+1, bins)
		if err != nil {
			return err
		}
		if err := n.start(); err != nil {
			return err
		}
		if err := n.login(); err != nil {
			return err
		}
		nodes = append(nodes, n)
	}
	if err := form(nodes...); err != nil {
		return err
	}
	if err := writeAliases(nodes[0], "before", 5); err != nil {
		return err
	}
	if err := sameModel(5, nodes...); err != nil {
		return err
	}
	step("a backup of n2, with the consensus state, kept off the machines")
	out, err := nodes[1].exec("sh", "-c", "TESTUDO_BACKUP_PASSPHRASE='drill passphrase 1' /opt/new/testudo backup create --storage /var/lib/testudo --out /tmp/n2.tbak")
	fmt.Print(out)
	if err != nil {
		return err
	}
	archive := filepath.Join(bins, "n2.tbak")
	if _, err := run("docker", "cp", nodes[1].container+":/tmp/n2.tbak", archive); err != nil {
		return err
	}
	step("every machine is lost")
	for _, n := range nodes {
		if _, err := run("docker", "rm", "-f", n.container); err != nil {
			return err
		}
	}
	step("a new machine restores n2 with the consensus state and recovers it as a cluster of one")
	r1, err := newNode("n2", "r1", 21, bins)
	if err != nil {
		return err
	}
	if _, err := r1.exec("sh", "-c", "mkdir -p /var/lib/testudo && TESTUDO_BACKUP_PASSPHRASE='drill passphrase 1' /opt/new/testudo backup restore --cluster --storage /var/lib/testudo --in /opt/n2.tbak"); err != nil {
		return err
	}
	if _, err := r1.exec("/opt/new/testudo", "cluster", "recover", "--unsafe", "--storage", "/var/lib/testudo", "--node-name", "n2", "--cluster-raft", r1.ip+":7946"); err != nil {
		return err
	}
	if err := r1.start(); err != nil {
		return err
	}
	// The users came back with the archive: the old administrator logs in.
	r1.pw = nodes[0].pw
	if err := r1.login(); err != nil {
		return err
	}
	var last clusterStatus
	if err := wait("the recovered member leads", 60*time.Second, func() bool {
		st, err := r1.status()
		last = st
		return err == nil && st.Member && st.Quorum && st.Leader == "n2"
	}); err != nil {
		raw, _ := json.Marshal(last)
		return fmt.Errorf("%w: %s", err, raw)
	}
	fmt.Printf("members after the recovery: %d\n", len(last.Members))
	if err := sameModel(5, r1); err != nil {
		return err
	}
	step("two new machines join with fresh tokens; a change reaches them")
	r2, err := newNode("r2", "r2", 22, bins)
	if err != nil {
		return err
	}
	r3, err := newNode("r3", "r3", 23, bins)
	if err != nil {
		return err
	}
	for _, n := range []*node{r2, r3} {
		if err := n.start(); err != nil {
			return err
		}
		if err := n.login(); err != nil {
			return err
		}
		if err := join(r1, n); err != nil {
			return err
		}
		if err := n.relogin(r1.pw); err != nil {
			return err
		}
	}
	if err := writeAliases(r1, "after", 2); err != nil {
		return err
	}
	return sameModel(7, r1, r2, r3)
}

// upgradeDrill: a cluster of three runs an older build; each node in turn
// is stopped, given the new build and started again, while the cluster
// keeps its majority and takes changes; at the end every member runs the
// new build and has every change.
func upgradeDrill() error {
	bins, cleanup, err := setup()
	if err != nil {
		return err
	}
	defer cleanup()
	step("build %s and the working tree", *oldRef)
	wt, err := os.MkdirTemp("", "testudo-drill-old-")
	if err != nil {
		return err
	}
	os.Remove(wt)
	if _, err := run("git", "worktree", "add", "--detach", wt, *oldRef); err != nil {
		return err
	}
	defer run("git", "worktree", "remove", "--force", wt)
	if err := build(wt, filepath.Join(bins, "old", "testudo")); err != nil {
		return err
	}
	if err := build(".", filepath.Join(bins, "new", "testudo")); err != nil {
		return err
	}
	step("three machines on the old build, one cluster, a model")
	var nodes []*node
	for i, name := range []string{"n1", "n2", "n3"} {
		n, err := newNode(name, name, i+1, bins)
		if err != nil {
			return err
		}
		n.bin = "/opt/old/testudo"
		if err := n.start(); err != nil {
			return err
		}
		if err := n.login(); err != nil {
			return err
		}
		nodes = append(nodes, n)
	}
	if err := form(nodes...); err != nil {
		return err
	}
	if err := writeAliases(nodes[0], "old", 3); err != nil {
		return err
	}
	want := 3
	if err := sameModel(want, nodes...); err != nil {
		return err
	}
	for i, n := range nodes {
		// One node at a time, and only while every member votes: the
		// others keep a majority while it is down.
		if err := allVote(nodes[(i+1)%len(nodes)], len(nodes)); err != nil {
			return err
		}
		step("upgrade %s", n.name)
		if err := n.stop(); err != nil {
			return err
		}
		other := nodes[(i+1)%len(nodes)]
		if err := wait("the others keep a majority", 60*time.Second, func() bool {
			st, err := other.status()
			return err == nil && st.Quorum
		}); err != nil {
			return err
		}
		n.bin = "/opt/new/testudo"
		if err := n.start(); err != nil {
			return err
		}
		if err := n.relogin(n.pw); err != nil {
			return err
		}
		if err := writeAliases(other, "during-"+n.name, 1); err != nil {
			return err
		}
		want++
		if err := sameModel(want, nodes...); err != nil {
			return err
		}
	}
	// The last node announces its build within seconds of its start.
	builds := map[string]bool{}
	err = wait("every member on the new build", 60*time.Second, func() bool {
		st, err := nodes[0].status()
		if err != nil {
			return false
		}
		builds = map[string]bool{}
		for _, m := range st.Members {
			builds[m.Build] = true
		}
		return len(builds) == 1
	})
	fmt.Printf("members' builds at the end: %v\n", builds)
	if err != nil {
		return fmt.Errorf("%w: %v", err, builds)
	}
	return nil
}
