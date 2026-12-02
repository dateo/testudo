package web

import (
	"bytes"
	"html/template"
	"strings"
	"testing"
	"time"
)

func TestLoginStepsBoundAndSingleUse(t *testing.T) {
	var l loginSteps
	now := time.Now()
	tok := l.start("olivia", "192.0.2.10", now)
	if _, ok := l.user(tok, "192.0.2.99", now); ok {
		t.Fatal("a step must not be usable from another address")
	}
	tok = l.start("olivia", "192.0.2.10", now)
	if u, ok := l.user(tok, "192.0.2.10", now); !ok || u != "olivia" {
		t.Fatalf("user = %q %v", u, ok)
	}
	if _, ok := l.user(tok, "192.0.2.10", now.Add(loginStepTTL+time.Second)); ok {
		t.Fatal("an expired step must not be usable")
	}
	tok = l.start("olivia", "192.0.2.10", now)
	for i := 1; i < loginStepTries; i++ {
		if !l.failed(tok) {
			t.Fatalf("step gave up after %d wrong codes", i)
		}
	}
	if l.failed(tok) {
		t.Fatalf("step allowed more than %d wrong codes", loginStepTries)
	}
	if _, ok := l.user(tok, "192.0.2.10", now); ok {
		t.Fatal("a step that ran out of tries must be gone")
	}
}

// The second step asks for the code alone; the first never shows a code
// field unless the host's PAM stack asks for both at once.
func TestLoginPageSteps(t *testing.T) {
	b, err := assetsFS.ReadFile("assets/login.html")
	if err != nil {
		t.Fatal(err)
	}
	tmpl := template.Must(template.New("login").Parse(string(b)))
	render := func(v loginView) string {
		var out bytes.Buffer
		if err := tmpl.Execute(&out, v); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	first := render(loginView{})
	if !strings.Contains(first, `name="password"`) || strings.Contains(first, `name="code"`) {
		t.Fatal("step 1 must ask for the password and not for a code")
	}
	second := render(loginView{Step: "code", Username: "olivia"})
	if strings.Contains(second, `name="password"`) || !strings.Contains(second, `name="code"`) || !strings.Contains(second, `name="step" value="code"`) {
		t.Fatal("step 2 must ask for the code alone")
	}
	if !strings.Contains(render(loginView{NeedCode: true}), `name="code"`) {
		t.Fatal("a PAM stack that wants a code gets the code field beside the password")
	}
	setup := render(loginView{Step: "setup", MinPassword: 10})
	for _, want := range []string{`name="step" value="setup"`, `name="setup_code"`, `name="username"`, `name="password2"`, `minlength="10"`, `href="/login?signin=1"`} {
		if !strings.Contains(setup, want) {
			t.Fatalf("the setup step has no %s", want)
		}
	}
	if strings.Contains(setup, `name="code"`) {
		t.Fatal("the setup step must not ask for a one-time code")
	}
	mfa := render(loginView{Step: "mfa-setup", Username: "dirk"})
	for _, want := range []string{`id="mfa-start"`, `id="mfa-form"`, `id="mfa-code"`, `/static/mfa-setup.js`, `id="mfa-signout"`} {
		if !strings.Contains(mfa, want) {
			t.Fatalf("the second factor's set-up has no %s", want)
		}
	}
	if strings.Contains(mfa, `name="password"`) || strings.Contains(mfa, `action="/login"`) {
		t.Fatal("the set-up of a second factor must not ask for the password or post to the sign-in")
	}
	if strings.Contains(first, "mfa-setup.js") {
		t.Fatal("the sign-in page loads the set-up's script")
	}
	notice := render(loginView{NoticeTitle: "Authorized use only", NoticeText: []string{"Access is logged."}})
	if !strings.Contains(notice, "<b>Authorized use only</b>") {
		t.Fatal("the sign-in notice is missing")
	}
}
