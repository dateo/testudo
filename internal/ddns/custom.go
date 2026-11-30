package ddns

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/noahzmr/testudo/internal/model"
)

// Vars are the values of a custom provider's placeholders.
type Vars struct {
	Hostname, IPv4, IPv6, Username, Secret string
}

// BasicAuth is the credentials of an HTTP basic authorization header
// (RFC 7617): base64 of the user name, a colon and the secret. Empty when
// there is neither.
func BasicAuth(user, secret string) string {
	if user == "" && secret == "" {
		return ""
	}
	return base64.StdEncoding.EncodeToString([]byte(user + ":" + secret))
}

// ip is the IPv4 address, else the IPv6 one.
func (v Vars) ip() string {
	if v.IPv4 != "" {
		return v.IPv4
	}
	return v.IPv6
}

// Expand fills a template's placeholders; esc escapes each value for
// where it goes (a URL's query or path, or nothing for a header or the
// body). Unknown placeholders stay as they are; validation refuses them
// when the entry is saved.
func Expand(tpl string, v Vars, esc func(string) string) string {
	if esc == nil {
		esc = func(s string) string { return s }
	}
	return strings.NewReplacer(
		"{hostname}", esc(v.Hostname), "{ipv4}", esc(v.IPv4), "{ipv6}", esc(v.IPv6), "{ip}", esc(v.ip()),
		"{username}", esc(v.Username), "{secret}", esc(v.Secret), "{basic}", esc(BasicAuth(v.Username, v.Secret)),
	).Replace(tpl)
}

// ExpandURL fills a URL template: values in the query are query-escaped,
// values elsewhere path-escaped.
func ExpandURL(tpl string, v Vars) string {
	path, query, hasQuery := strings.Cut(tpl, "?")
	out := Expand(path, v, url.PathEscape)
	if hasQuery {
		out += "?" + Expand(query, v, url.QueryEscape)
	}
	return out
}

// custom sends the entry's templated request: once per name when a
// template names {hostname}, else once for all of them. The worst answer
// decides.
func (c *Client) custom(ctx context.Context, r Request) Answer {
	e := r.Entry
	perName := strings.Contains(e.CustomURL, "{hostname}") || strings.Contains(e.CustomBody, "{hostname}")
	for _, v := range e.CustomHeaders {
		perName = perName || strings.Contains(v, "{hostname}")
	}
	names := e.Hostnames
	if !perName {
		names = []string{strings.Join(e.Hostnames, ",")}
	}
	var texts []string
	worst := Answer{Class: NoChange}
	for _, h := range names {
		v := Vars{Hostname: h, Username: r.Username, Secret: r.Secret}
		if r.Addrs.V4.IsValid() {
			v.IPv4 = r.Addrs.V4.String()
		}
		if r.Addrs.V6.IsValid() {
			v.IPv6 = r.Addrs.V6.String()
		}
		a := c.customOne(ctx, e, v)
		texts = append(texts, a.Text)
		switch {
		case a.Class == Stop:
			return Answer{Class: Stop, Text: a.Text}
		case a.Class == Retry:
			worst.Class = Retry
		case a.Class == Good && worst.Class == NoChange:
			worst.Class = Good
		}
	}
	worst.Text = strings.Join(texts, "; ")
	return worst
}

func (c *Client) customOne(ctx context.Context, e *model.DynamicDNS, v Vars) Answer {
	method := e.CustomMethod
	if method == "" {
		method = http.MethodGet
	}
	var body *strings.Reader
	if e.CustomBody != "" {
		body = strings.NewReader(Expand(e.CustomBody, v, nil))
	}
	var req *http.Request
	var err error
	if body != nil {
		req, err = http.NewRequestWithContext(ctx, method, ExpandURL(e.CustomURL, v), body)
	} else {
		req, err = http.NewRequestWithContext(ctx, method, ExpandURL(e.CustomURL, v), nil)
	}
	if err != nil {
		return Answer{Class: Stop, Text: "the URL is not valid"}
	}
	keys := make([]string, 0, len(e.CustomHeaders))
	for k := range e.CustomHeaders {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		req.Header.Set(k, Expand(e.CustomHeaders[k], v, nil))
	}
	code, text, err := c.do(req)
	if err != nil {
		return httpError(err)
	}
	return CustomVerdict(e, code, text)
}

// CustomVerdict classes a custom provider's answer: HTTP 401 and 403 and
// a match of the stop expression stop; a success code (and a match of the
// success expression, when there is one) worked; anything else is retried.
func CustomVerdict(e *model.DynamicDNS, code int, body string) Answer {
	text := fmt.Sprintf("HTTP %d %s", code, strings.TrimSpace(body))
	if code == http.StatusUnauthorized || code == http.StatusForbidden {
		return Answer{Class: Stop, Text: text}
	}
	if e.CustomStop != "" {
		if re, err := regexp.Compile(e.CustomStop); err == nil && re.MatchString(body) {
			return Answer{Class: Stop, Text: text}
		}
	}
	codes, err := model.ParseDDNSCodes(e.CustomSuccess)
	if err != nil {
		return Answer{Class: Stop, Text: "the success codes are not valid: " + err.Error()}
	}
	ok := false
	for _, r := range codes {
		if code >= r[0] && code <= r[1] {
			ok = true
		}
	}
	if ok && e.CustomSuccessMatch != "" {
		re, err := regexp.Compile(e.CustomSuccessMatch)
		ok = err == nil && re.MatchString(body)
	}
	if ok {
		return Answer{Class: Good, Text: text}
	}
	return Answer{Class: Retry, Text: text}
}
