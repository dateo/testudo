package intel

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Download describes one fetch of a source: its URL template, its token
// and the validators of the last download, for a conditional request.
type Download struct {
	URL, Token string
	// Auth says how Token is presented when the URL has no {token}.
	Auth               Auth
	ETag, LastModified string
	// Dir is where the download is kept while it is read.
	Dir    string
	Client *http.Client
	Now    time.Time
	Agent  string
}

// Auth is how a credential is presented: bearer, header (Header), query
// (Param), basic (User and the token as password); empty for a token of
// before credentials.
type Auth struct {
	Kind, Header, Param, User string
}

// Downloaded is a fetched file, or nothing when the source said that
// nothing changed.
type Downloaded struct {
	NotModified        bool
	ETag, LastModified string
	// URL is what was asked, with the token masked.
	URL  string
	file *os.File
	size int64
}

// Close removes the downloaded file.
func (d *Downloaded) Close() {
	if d.file != nil {
		d.file.Close()
		os.Remove(d.file.Name())
		d.file = nil
	}
}

func expand(u string, now time.Time, token string) string {
	return strings.NewReplacer("{yyyy}", now.Format("2006"), "{mm}", now.Format("01"), "{token}", token).Replace(u)
}

// Fetch asks the source. The month in a URL that names one falls back to
// the month before while the new month's file is not out; the token never
// shows in errors or in the returned URL.
func Fetch(ctx context.Context, d Download) (*Downloaded, error) {
	if !strings.HasPrefix(d.URL, "https://") && !strings.HasPrefix(d.URL, "http://") {
		return nil, errors.New("intel: only http and https sources are supported")
	}
	if d.Client == nil {
		d.Client = http.DefaultClient
	}
	if d.Now.IsZero() {
		d.Now = time.Now()
	}
	now := d.Now.UTC()
	mask := func(err error) error {
		if d.Token == "" {
			return err
		}
		return errors.New(strings.ReplaceAll(err.Error(), d.Token, "****"))
	}
	res, err := d.get(ctx, expand(d.URL, now, d.Token))
	shown := expand(d.URL, now, "****")
	if err == nil && res.StatusCode == http.StatusNotFound && strings.Contains(d.URL, "{mm}") {
		res.Body.Close()
		res, err = d.get(ctx, expand(d.URL, now.AddDate(0, -1, 0), d.Token))
		shown = expand(d.URL, now.AddDate(0, -1, 0), "****")
	}
	if err != nil {
		return nil, mask(fmt.Errorf("intel: %w", err))
	}
	defer res.Body.Close()
	out := &Downloaded{URL: shown, ETag: res.Header.Get("ETag"), LastModified: res.Header.Get("Last-Modified")}
	switch {
	case res.StatusCode == http.StatusNotModified && (d.ETag != "" || d.LastModified != ""):
		out.NotModified, out.ETag, out.LastModified = true, d.ETag, d.LastModified
		return out, nil
	case res.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("intel: %s answered %s", shown, res.Status)
	}
	if err := os.MkdirAll(d.Dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.CreateTemp(d.Dir, "download-*")
	if err != nil {
		return nil, err
	}
	out.file = f
	n, err := io.Copy(f, io.LimitReader(res.Body, maxDownload+1))
	if err == nil && n > maxDownload {
		err = fmt.Errorf("intel: the download is larger than %d bytes", maxDownload)
	}
	if err != nil {
		out.Close()
		return nil, mask(fmt.Errorf("intel: download: %w", err))
	}
	out.size = n
	return out, nil
}

func (d Download) get(ctx context.Context, u string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	agent := d.Agent
	if agent == "" {
		agent = "testudo-intel"
	}
	req.Header.Set("User-Agent", agent)
	if d.Token != "" && !strings.Contains(d.URL, "{token}") {
		switch d.Auth.Kind {
		case "basic":
			req.SetBasicAuth(d.Auth.User, d.Token)
		case "header":
			req.Header.Set(d.Auth.Header, d.Token)
		case "query":
			q := req.URL.Query()
			q.Set(d.Auth.Param, d.Token)
			req.URL.RawQuery = q.Encode()
		case "bearer":
			req.Header.Set("Authorization", "Bearer "+d.Token)
		default:
			// A token from before credentials: id:key is basic.
			if user, pass, ok := strings.Cut(d.Token, ":"); ok {
				req.SetBasicAuth(user, pass)
			} else {
				req.Header.Set("Authorization", "Bearer "+d.Token)
			}
		}
	}
	if d.ETag != "" {
		req.Header.Set("If-None-Match", d.ETag)
	}
	if d.LastModified != "" {
		req.Header.Set("If-Modified-Since", d.LastModified)
	}
	return d.Client.Do(req)
}

// Open reads the download: gzip, tar (in gzip or not) and zip are taken
// apart, and the member that ends in member (or the first file) is read.
func (d *Downloaded) Open(member string) (io.Reader, error) {
	var r io.Reader
	err := d.Walk(member, func(_ string, body io.Reader) error {
		r = body
		return errStopWalk
	})
	if errors.Is(err, errStopWalk) && r != nil {
		return r, nil
	}
	if err == nil {
		err = fmt.Errorf("intel: no %s file in the download", member)
	}
	return nil, err
}

var errStopWalk = errors.New("stop")

// Walk calls fn for every file of the download whose name ends in suffix
// (every file for ""); a plain or gzipped file is one file. fn must read
// the body before it returns, unless it returns an error to stop.
func (d *Downloaded) Walk(suffix string, fn func(name string, body io.Reader) error) error {
	f := d.file
	if f == nil {
		return errors.New("intel: nothing was downloaded")
	}
	head := make([]byte, 512)
	n, _ := f.ReadAt(head, 0)
	head = head[:n]
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	match := func(name string) bool { return suffix == "" || strings.HasSuffix(name, suffix) }
	switch {
	case bytes.HasPrefix(head, []byte("PK\x03\x04")):
		zr, err := zip.NewReader(f, d.size)
		if err != nil {
			return fmt.Errorf("intel: zip: %w", err)
		}
		for _, zf := range zr.File {
			if zf.FileInfo().IsDir() || !match(zf.Name) {
				continue
			}
			rc, err := zf.Open()
			if err != nil {
				return err
			}
			err = fn(zf.Name, io.LimitReader(rc, maxDownload*4))
			if errors.Is(err, errStopWalk) {
				return err // Open reads on from rc
			}
			rc.Close()
			if err != nil {
				return err
			}
		}
		return nil
	case bytes.HasPrefix(head, []byte{0x1f, 0x8b}):
		zr, err := gzip.NewReader(bufio.NewReader(f))
		if err != nil {
			return fmt.Errorf("intel: gzip: %w", err)
		}
		br := bufio.NewReaderSize(io.LimitReader(zr, maxDownload*4), 1<<16)
		if peek, _ := br.Peek(263); len(peek) == 263 && string(peek[257:262]) == "ustar" {
			return walkTar(br, match, fn)
		}
		return fn(strings.TrimSuffix(f.Name(), ".gz"), br)
	case len(head) >= 262 && string(head[257:262]) == "ustar":
		return walkTar(bufio.NewReader(f), match, fn)
	}
	return fn(f.Name(), bufio.NewReader(f))
}

func walkTar(r io.Reader, match func(string) bool, fn func(string, io.Reader) error) error {
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("intel: tar: %w", err)
		}
		if h.Typeflag == tar.TypeReg && match(h.Name) {
			if err := fn(h.Name, tr); err != nil {
				return err
			}
		}
	}
}
