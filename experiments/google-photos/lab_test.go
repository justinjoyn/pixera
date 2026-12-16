package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/oauth2"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}
}

func TestSafety(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PIXERA_LAB_DIR", dir)
	for _, args := range []string{"auth", "refresh", "upload --case D01 --file example.jpg", "resume", "check --case D01", "upload --live --file ../escape.jpg --case D01", "upload --live --case D01 --file a.jpg --repeat 6", "check --live --case ../../login", "upload --live --file a.jpg --case D01 --interrupt --repeat 2"} {
		if err := run(t.Context(), strings.Fields(args)); err == nil || err.Error() != usage {
			t.Errorf("unsafe flags accepted %q", args)
		}
	}
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"fixtures"}); err != nil {
		t.Fatal(err)
	}
	l := &lab{dir: dir}
	a, err := l.openFixture("D01.jpg")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := l.openFixture("D02.jpg")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	h1, _, _ := digest(a)
	h2, _, _ := digest(b)
	if h1 == h2 {
		t.Fatal("identical fixtures")
	}
	if err := os.Symlink(a.Name(), filepath.Join(dir, "fixtures", "link.jpg")); err != nil {
		t.Fatal(err)
	}
	if _, err := l.openFixture("link.jpg"); err == nil {
		t.Fatal("followed symlink")
	}
}

func TestOAuthGuards(t *testing.T) {
	ch := make(chan string, 1)
	h := callback("127.0.0.1:1234", "random", ch)
	for _, uri := range []string{"http://127.0.0.1:1234/?code=secret&state=bad", "http://example.com/?code=secret&state=random", "http://127.0.0.1:1234/?state=random&code=secret"} {
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest("GET", uri, nil))
		if strings.Contains(w.Body.String(), "secret") {
			t.Fatal("echoed code")
		}
		if w.Code != 400 && len(ch) == 0 {
			t.Fatal("unexpected response")
		}
	}
	if len(ch) != 1 || <-ch != "secret" {
		t.Fatal("invalid callback")
	}
	c := &http.Client{Transport: roundTrip(func(*http.Request) (*http.Response, error) {
		return response(200, `{"sub":"subject","email":"test@example.invalid","email_verified":true}`), nil
	})}
	for _, tc := range []struct {
		email, prior string
		ok           bool
	}{{"test@example.invalid", "", true}, {"test@example.invalid", "someone", false}, {"other@example.invalid", "", false}} {
		if _, err := identity(t.Context(), c, tc.email, tc.prior); (err == nil) != tc.ok {
			t.Fatalf("identity validation %v", err)
		}
	}
}

const filename = "private.mp4"
const success = `{"newMediaItemResults":[{"status":{"code":0},"mediaItem":{"id":"private-id","filename":"private.mp4","mediaMetadata":{"video":{"status":"PROCESSING"}}}}]}`

type fakePhotos struct {
	t                     *testing.T
	data                  []byte
	sent                  bytes.Buffer
	creates, queries      int
	creation              string
	failUpload, queryCode int
}

func newLab(t *testing.T, n int) (*lab, *fakePhotos) {
	t.Helper()
	g := &fakePhotos{t: t, data: bytes.Repeat([]byte{123}, n), creation: success, queryCode: 200}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "fixtures"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fixtures", filename), g.data, 0600); err != nil {
		t.Fatal(err)
	}
	return &lab{dir: dir, api: "https://photos.invalid/v1", account: "one", client: &http.Client{Transport: roundTrip(g.reply)}}, g
}

func (g *fakePhotos) reply(r *http.Request) (*http.Response, error) {
	t := g.t
	if r.URL.Host != "photos.invalid" {
		t.Fatal("unexpected origin")
	}
	res := response(200, "")
	switch r.URL.Path {
	case "/v1/uploads":
		if r.Header.Get("X-Goog-Upload-Command") != "start" || r.Header.Get("X-Goog-Upload-Raw-Size") != strconv.Itoa(len(g.data)) || r.Header.Get("X-Goog-Upload-Content-Type") != "video/mp4" {
			t.Fatal("bad start")
		}
		res.Header.Set("X-Goog-Upload-URL", "https://photos.invalid/upload?secret=session")
		res.Header.Set("X-Goog-Upload-Chunk-Granularity", "262144")
	case "/upload":
		command := r.Header.Get("X-Goog-Upload-Command")
		if command == "query" {
			g.queries++
			res.StatusCode = g.queryCode
			res.Header.Set("X-Goog-Upload-Status", "active")
			res.Header.Set("X-Goog-Upload-Size-Received", strconv.Itoa(g.sent.Len()))
			return res, nil
		}
		if g.failUpload != 0 {
			return response(g.failUpload, "private-error"), nil
		}
		if r.Header.Get("X-Goog-Upload-Offset") != strconv.Itoa(g.sent.Len()) {
			t.Fatal("wrong offset")
		}
		n, err := io.Copy(&g.sent, r.Body)
		if err != nil || n != r.ContentLength {
			t.Fatal("bad length")
		}
		if command == "upload, finalize" {
			return response(200, "private-token"), nil
		}
		if command != "upload" {
			t.Fatal("bad chunk command")
		}
	case "/v1/mediaItems:batchCreate":
		g.creates++
		body, _ := io.ReadAll(r.Body)
		if !json.Valid(body) || !bytes.Contains(body, []byte(filename)) || !bytes.Contains(body, []byte("private-token")) || !bytes.Equal(g.data, g.sent.Bytes()) {
			t.Fatal("incorrect bytes or creation payload")
		}
		if g.creation == "lost" {
			return nil, errors.New("private-error")
		}
		return response(200, g.creation), nil
	case "/v1/mediaItems/private-id":
		if r.Method != "GET" {
			t.Fatal("expected item read")
		}
		return response(200, `{"id":"private-id","mediaMetadata":{"width":"800","height":"600","video":{"status":"READY"}}}`), nil
	default:
		t.Fatal("unexpected API request")
	}
	return res, nil
}

func TestResumeAndReadiness(t *testing.T) {
	l, g := newLab(t, 9<<20)
	ctx := t.Context()
	if err := l.transfer(ctx, "R01", filename, true, false); err != nil {
		t.Fatal(err)
	}
	if g.sent.Len() != 8<<20 || g.creates != 0 {
		t.Fatal("unexpected pause")
	}
	l.account = "two"
	if err := l.transfer(ctx, "", "", false, true); err != errIdentity {
		t.Fatal("cross-account transfer")
	}
	l.account = "one"
	if err := l.transfer(ctx, "", "", false, true); err != nil {
		t.Fatal(err)
	}
	if g.creates != 1 || g.queries != 1 {
		t.Fatal("wrong request sequence")
	}
	if err := l.check(ctx, "R01"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(l.dir, "observations.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"private", "secret", "session", "https://", l.dir} {
		if strings.Contains(string(data), s) {
			t.Fatal("sensitive log")
		}
	}
	for _, s := range []string{"PROCESSING", "READY", `"resumed_at":8388608`, `"media_bytes_read_for_http":1048576`, fingerprint("private-id")} {
		if !strings.Contains(string(data), s) {
			t.Fatal("missing observation", s)
		}
	}
	if err := l.report(); err != nil {
		t.Fatal(err)
	}
}

func TestLostCreateNeverRetries(t *testing.T) {
	for _, body := range []string{"lost", "{}", `{"newMediaItemResults":[{}]}`} {
		l, g := newLab(t, 512)
		g.creation = body
		ctx := t.Context()
		if err := l.transfer(ctx, "R02", filename, false, false); err != errHold {
			t.Fatal(err)
		}
		if err := l.transfer(ctx, "", "", false, true); err != errHold {
			t.Fatal(err)
		}
		if err := l.transfer(ctx, "R02", filename, false, false); err == nil {
			t.Fatal("started another upload")
		}
		if g.creates != 1 || g.queries != 0 {
			t.Fatal("blind retry")
		}
	}
}

func TestRetryAndExpiry(t *testing.T) {
	for _, code := range []int{401, 429, 503} {
		l, g := newLab(t, 300)
		g.failUpload = code
		ctx := t.Context()
		if err := l.transfer(ctx, "R03", filename, false, false); err != errSession {
			t.Fatal(err)
		}
		g.failUpload = 0
		if code == 401 {
			g.queryCode = 410
		}
		err := l.transfer(ctx, "", "", false, true)
		if code == 401 {
			if err != errSession || g.creates != 0 {
				t.Fatal("expired session reused")
			}
		} else if err != nil || g.creates != 1 {
			t.Fatal("manual retry failed")
		}
	}
}

func TestChangedOrForeignSession(t *testing.T) {
	l, g := newLab(t, 300)
	ctx := t.Context()
	if err := l.transfer(ctx, "R04", filename, true, false); err != nil {
		t.Fatal(err)
	}
	var p checkpoint
	if l.load(pending, &p) != nil {
		t.Fatal("missing checkpoint")
	}
	p.Session = "https://elsewhere.invalid"
	if l.save(pending, p) != nil {
		t.Fatal("save")
	}
	if err := l.transfer(ctx, "", "", false, true); err != errSession {
		t.Fatal("foreign session")
	}
	if err := os.WriteFile(filepath.Join(l.dir, "fixtures", filename), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := l.transfer(ctx, "", "", false, true); err != errFile || g.queries != 0 {
		t.Fatal("changed fixture")
	}
}

func TestPerItemFailure(t *testing.T) {
	l, g := newLab(t, 300)
	g.creation = `{"newMediaItemResults":[{"status":{"code":3,"message":"private-error"}}]}`
	if err := l.transfer(t.Context(), "R05", filename, false, false); err == nil {
		t.Fatal("false success")
	}
	if _, err := os.Stat(filepath.Join(l.dir, "R05.json")); !os.IsNotExist(err) {
		t.Fatal("stored failed receipt")
	}
}

func TestRefreshAndRevocation(t *testing.T) {
	l := &lab{dir: t.TempDir()}
	if err := l.save("client.json", map[string]credentials{"installed": {"client", "secret"}}); err != nil {
		t.Fatal(err)
	}
	if err := l.save("login.json", login{"client", "subject", &oauth2.Token{AccessToken: "old", RefreshToken: "refresh"}}); err != nil {
		t.Fatal(err)
	}
	revoked := false
	rt := roundTrip(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Host {
		case "oauth2.googleapis.com":
			if err := req.ParseForm(); err != nil || req.Form.Get("grant_type") != "refresh_token" || req.Form.Get("refresh_token") != "refresh" {
				t.Fatal("unexpected token request")
			}
			if revoked {
				return response(400, `{"error":"invalid_grant","error_description":"sensitive"}`), nil
			}
			res := response(200, `{"access_token":"new","token_type":"Bearer","expires_in":3600}`)
			res.Header.Set("Content-Type", "application/json")
			return res, nil
		case "openidconnect.googleapis.com":
			if revoked || req.Header.Get("Authorization") != "Bearer new" {
				t.Fatal("unverified token")
			}
			return response(200, `{"sub":"subject","email":"test@example.invalid","email_verified":true}`), nil
		default:
			t.Fatal("unexpected network request")
		}
		return nil, errAuth
	})
	refresh := func() error {
		return l.authorise(t.Context(), "refresh", strings.NewReader("test@example.invalid\n"), rt)
	}
	if err := refresh(); err != nil {
		t.Fatal(err)
	}
	var saved login
	if l.load("login.json", &saved) != nil || saved.Token.AccessToken != "new" || saved.Token.RefreshToken != "refresh" {
		t.Fatal("refreshed tokens not preserved")
	}
	revoked = true
	if err := refresh(); err != errAuth {
		t.Fatal("revocation did not return a sanitised error")
	}
}
