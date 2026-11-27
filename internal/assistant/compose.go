package assistant

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/a2ui"
)

var (
	citeRe    = regexp.MustCompile(`\[(\d+(?:\s*,\s*\d+)*)\]`)
	imageRe   = regexp.MustCompile(`!\[([^\]]*)\]\([^)]*\)`)
	linkRe    = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]*)\)`)
	htmlOpen  = regexp.MustCompile(`<([A-Za-z/!])`)
	wsRunRe   = regexp.MustCompile(`[ \t]+\n`)
	notVerMsg = "(not verified)"
)

// compose builds the answer's surface from the model's typed answer
// (AI5): a source is listed, and its citations kept, only when the model
// read the concept this turn; other citations are marked. The model's
// text loses what the catalog does not allow (images, HTML, links out of
// the console) before it is checked.
func (s *Service) compose(convID string, t *turn, a answerArgs) (string, a2ui.Message) {
	newN, byID := map[int]int{}, map[string]int{}
	var sources []any
	unverified := 0
	for i, id := range a.Sources {
		p, ok := t.read[strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(id, "docs:"), "/"), ".md")]
		if !ok {
			continue
		}
		if n, dup := byID[p.ID]; dup {
			newN[i+1] = n
			continue
		}
		n := len(sources) + 1
		byID[p.ID] = n
		newN[i+1] = n
		src := map[string]any{"n": n, "id": p.ID, "title": p.Title, "trust": p.Trust}
		if p.Stale {
			src["stale"] = true
		}
		sources = append(sources, src)
	}
	text := citeRe.ReplaceAllStringFunc(a.Text, func(m string) string {
		var out strings.Builder
		for _, part := range strings.Split(strings.Trim(m, "[]"), ",") {
			n, _ := strconv.Atoi(strings.TrimSpace(part))
			if nn, ok := newN[n]; ok {
				out.WriteString("[" + strconv.Itoa(nn) + "]")
			} else {
				unverified++
				if !strings.HasSuffix(out.String(), notVerMsg) {
					out.WriteString(notVerMsg)
				}
			}
		}
		return out.String()
	})
	text = clean(text)

	surf := a2ui.NewSurface("turn_" + convID[:8] + "_" + t.nonce[:6])
	var kids []string
	if strings.TrimSpace(text) != "" {
		props := map[string]any{"text": text}
		if len(sources) > 0 {
			props["sources"] = sources
		}
		kids = append(kids, surf.Add("Text", props))
	}
	navs, dropped := s.navigation(t, a.Navigate)
	var gaps []string
	for _, g := range a.Gaps {
		if g = strings.TrimSpace(clean(g)); g != "" {
			gaps = append(gaps, g)
		}
	}
	if len(gaps) > 0 {
		kids = append(kids, surf.Add("Banner", map[string]any{"tone": "info", "title": "Not in the documentation", "text": strings.Join(gaps, " ")}))
	}
	if unverified > 0 {
		kids = append(kids, surf.Add("Banner", map[string]any{"tone": "info", "title": "Not verified",
			"text": "Some statements cite pages I did not read in this turn. They are marked not verified; check them before you rely on them."}))
	} else if len(sources) == 0 && len(navs) == 0 && len(t.denied) == 0 && strings.TrimSpace(text) != "" && len(gaps) == 0 {
		kids = append(kids, surf.Add("Banner", map[string]any{"tone": "info", "title": "No sources",
			"text": "This answer does not cite the documentation. Check it before you rely on it."}))
	}
	for _, nb := range navs {
		kids = append(kids, surf.Add("NavigateButton", nb))
	}
	if dropped > 0 {
		kids = append(kids, surf.Add("Banner", map[string]any{"tone": "info", "title": "Not verified",
			"text": "The answer named a page or object I did not look up in this turn; it is left out."}))
	}
	if len(t.denied) > 0 {
		d := t.denied[0]
		kids = append(kids, surf.Add("Banner", map[string]any{"tone": "warning", "title": "Not permitted",
			"text": fmt.Sprintf("%s needs %s: view. Ask an administrator for it.", strings.Join(d.Path, " › "), permLabel(d.Perm))}))
	}
	if len(kids) == 0 {
		kids = append(kids, surf.Add("Banner", map[string]any{"tone": "info", "title": "No answer", "text": "The model gave no answer. Ask again, perhaps in other words."}))
	}
	surf.Root("Stack", map[string]any{"children": kids})
	return text, surf.Create()
}

// navigation turns the answer's pages into NavigateButton props: only
// pages and objects find_page showed this turn, with the address built
// here (Target.Link). It answers how many the model named that were not.
func (s *Service) navigation(t *turn, args []navArg) ([]map[string]any, int) {
	var out []map[string]any
	dropped := 0
	seen := map[string]bool{}
	for _, a := range args {
		if len(out) == 3 {
			break
		}
		tg, ok := t.targets[strings.TrimSpace(a.Page)]
		var obj ObjectHit
		if a.Object != "" {
			o, found := t.found[strings.TrimSpace(a.Object)]
			if !found {
				dropped++
			} else if og, ok2 := s.Nav.OfKind(o.Kind); ok2 {
				obj = o
				if !ok || tg.Kind != o.Kind {
					tg, ok = og, true
				}
			}
		}
		if !ok {
			dropped++
			continue
		}
		route, query, _ := tg.Link(a.Filter, obj.ID)
		key := route + "?" + query
		if seen[key] {
			continue
		}
		seen[key] = true
		path := append([]string(nil), tg.Path...)
		title := path[len(path)-1]
		if obj.ID != "" {
			path = append(path, obj.Name)
			title = obj.Name
		} else if q := strings.TrimSpace(a.Filter); q != "" && query != "" {
			title += " · " + q
		}
		nb := map[string]any{"title": clean(title), "path": toAny(path), "route": route}
		if query != "" {
			nb["query"] = query
		}
		if len(out) == 0 {
			nb["primary"] = true
		}
		out = append(out, nb)
	}
	return out, dropped
}

func toAny(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

// permLabel names a permission resource for a person ("firewall.filter_rule" → "Firewall · Filter rule").
func permLabel(res string) string {
	area, kind, ok := strings.Cut(res, ".")
	if !ok {
		return res
	}
	up := func(s string) string {
		s = strings.ReplaceAll(s, "_", " ")
		if s == "" {
			return s
		}
		return strings.ToUpper(s[:1]) + s[1:]
	}
	return up(area) + " · " + up(kind)
}

// clean removes what the catalog does not allow from the model's text.
func clean(s string) string {
	s = imageRe.ReplaceAllString(s, "$1")
	s = linkRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := linkRe.FindStringSubmatch(m)
		if strings.HasPrefix(sub[2], "#/") || strings.HasPrefix(sub[2], "docs:") {
			return m
		}
		return sub[1]
	})
	s = htmlOpen.ReplaceAllString(s, "‹$1")
	return strings.TrimSpace(wsRunRe.ReplaceAllString(s, "\n"))
}

// refusedSurface replaces an answer that failed the catalog's check.
func (s *Service) refusedSurface(convID string) a2ui.Message {
	surf := a2ui.NewSurface("turn_" + convID[:8] + "_refused")
	b := surf.Add("Banner", map[string]any{"tone": "danger", "title": "Not shown",
		"text": "The assistant produced something it may not show. The turn is in the audit log."})
	surf.Root("Stack", map[string]any{"children": []string{b}})
	return surf.Create()
}

func httpClient(timeout time.Duration) *http.Client { return &http.Client{Timeout: timeout} }
