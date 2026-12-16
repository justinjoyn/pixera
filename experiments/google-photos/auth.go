package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"
)

type credentials struct {
	ClientID string `json:"client_id"`
	Secret   string `json:"client_secret"`
}
type login struct {
	Client, Subject string
	Token           *oauth2.Token
}

var errAuth = errors.New("authorisation failed or expired, check the test user, scopes and client, then run auth --live")
var errIdentity = errors.New("test identity or OAuth client mismatch, use a separate lab directory for each account and project")

func (l *lab) authorise(ctx context.Context, cmd string, input io.Reader, rt http.RoundTripper) error {
	var file struct{ Installed credentials }
	if l.load("client.json", &file) != nil || file.Installed.ClientID == "" || file.Installed.Secret == "" {
		return errors.New("supply the private Desktop app client.json with permissions 0600")
	}
	cfg := &oauth2.Config{
		ClientID: file.Installed.ClientID, ClientSecret: file.Installed.Secret,
		Endpoint: endpoints.Google,
		Scopes: []string{
			"openid", "email",
			"https://www.googleapis.com/auth/photoslibrary.appendonly",
			"https://www.googleapis.com/auth/photoslibrary.readonly.appcreateddata",
		},
	}
	var user login
	err := l.load("login.json", &user)
	if err != nil && !(cmd == "auth" && os.IsNotExist(err)) {
		return errors.New("no valid saved login, run auth --live first")
	}
	if err == nil && (user.Client != cfg.ClientID || user.Subject == "" || user.Token == nil) {
		return errIdentity
	}

	fmt.Fprint(os.Stderr, "Enter the dedicated test account email to confirm live access: ")
	email, _ := bufio.NewReader(input).ReadString('\n')
	email = strings.TrimSpace(email)
	if !strings.Contains(email, "@") {
		return errIdentity
	}
	// Never forward credentials or media across redirects.
	transport := &http.Client{Transport: rt, Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	ctx = context.WithValue(ctx, oauth2.HTTPClient, transport)
	if cmd == "auth" {
		user.Token, err = browserLogin(ctx, cfg)
		if err != nil {
			return err
		}
	} else if cmd == "refresh" {
		user.Token.Expiry = time.Unix(1, 0)
	}
	if user.Token == nil || user.Token.RefreshToken == "" {
		return errAuth
	}
	source := cfg.TokenSource(ctx, user.Token)
	token, err := source.Token()
	if err != nil {
		return errAuth
	}
	client := oauth2.NewClient(ctx, source)
	subject, err := identity(ctx, client, email, user.Subject)
	if err != nil {
		return err
	}
	user = login{cfg.ClientID, subject, token}
	if err = l.save("login.json", user); err != nil {
		return err
	}
	l.account = fingerprint(cfg.ClientID + "|" + subject)
	l.client = client
	return nil
}

func identity(ctx context.Context, c *http.Client, email, prior string) (string, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://openidconnect.googleapis.com/v1/userinfo", nil)
	res, err := c.Do(req)
	if err != nil {
		return "", errAuth
	}
	defer res.Body.Close()
	var info struct {
		Sub, Email string
		Verified   bool `json:"email_verified"`
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(&info) != nil {
		return "", errAuth
	}
	if !info.Verified || info.Sub == "" || !strings.EqualFold(info.Email, email) || (prior != "" && info.Sub != prior) {
		return "", errIdentity
	}
	return info.Sub, nil
}

func callback(host, state string, result chan<- string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		q := r.URL.Query()
		if r.Method != "GET" || r.Host != host || r.URL.Path != "/" || q.Get("state") != state {
			http.Error(w, "Unexpected callback", 400)
			return
		}
		select {
		case result <- q.Get("code"):
		default:
		}
		fmt.Fprintln(w, "Return to the test tool to check the result. You can close this tab.")
	}
}

func browserLogin(ctx context.Context, cfg *oauth2.Config) (*oauth2.Token, error) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, errors.New("could not start local OAuth callback")
	}
	host := ln.Addr().String()
	cfg.RedirectURL = "http://" + host + "/"
	var nonce [32]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		ln.Close()
		return nil, errAuth
	}
	state := hex.EncodeToString(nonce[:])
	verifier := oauth2.GenerateVerifier()
	code := make(chan string, 1)
	server := &http.Server{Handler: callback(host, state, code), ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = server.Serve(ln) }()
	defer server.Close()
	fmt.Fprintln(os.Stderr, "Open this temporary sign-in URL locally and select the dedicated account. Keep this URL private.")
	fmt.Fprintln(os.Stderr, cfg.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "select_account consent"), oauth2.S256ChallengeOption(verifier)))
	select {
	case <-ctx.Done():
		return nil, errAuth
	case <-time.After(5 * time.Minute):
		return nil, errors.New("login timed out")
	case s := <-code:
		if s == "" {
			return nil, errAuth
		}
		tok, err := cfg.Exchange(ctx, s, oauth2.VerifierOption(verifier))
		if err != nil {
			return nil, errAuth
		}
		return tok, nil
	}
}
