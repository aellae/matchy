// Package oauth asks 42 and Google who somebody is, with the authorization code
// flow. Their tokens are used once and never stored.
package oauth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

// Credentials belong to our app at a provider.
type Credentials struct{ ID, Secret string }

func (c Credentials) complete() bool { return c.ID != "" && c.Secret != "" }

// Options is what the package needs from outside.
type Options struct {
	BaseURL string
	// FortyTwoURL is https://api.intra.42.fr, except in tests.
	FortyTwoURL      string
	FortyTwo, Google Credentials
}

type provider struct {
	port.Provider
	Credentials
	authorize, token, user, scope string
	// pkce proves that the same browser starts and ends the flow. 42 doesn't
	// know it, and there `state` and the secret have to do.
	pkce bool
	read func([]byte) (domain.Identity, error)
}

// Client implements port.OAuth.
type Client struct {
	baseURL   string
	providers []provider
	http      *http.Client
}

var _ port.OAuth = (*Client)(nil)

// New returns a client that knows the providers with credentials.
func New(o Options) *Client {
	c := &Client{baseURL: o.BaseURL, http: &http.Client{Timeout: 10 * time.Second}}
	for _, p := range []provider{
		{Provider: port.Provider{ID: "42", Name: "42"}, Credentials: o.FortyTwo, scope: "public",
			authorize: o.FortyTwoURL + "/oauth/authorize", token: o.FortyTwoURL + "/oauth/token", user: o.FortyTwoURL + "/v2/me", read: readFortyTwo},
		{Provider: port.Provider{ID: "google", Name: "Google"}, Credentials: o.Google, scope: "openid email profile", pkce: true,
			authorize: "https://accounts.google.com/o/oauth2/v2/auth", token: "https://oauth2.googleapis.com/token",
			user: "https://openidconnect.googleapis.com/v1/userinfo", read: readGoogle},
	} {
		if p.complete() {
			c.providers = append(c.providers, p)
		}
	}
	return c
}

// Providers implements port.OAuth.
func (c *Client) Providers() []port.Provider {
	list := []port.Provider{}
	for _, p := range c.providers {
		list = append(list, p.Provider)
	}
	return list
}

func (c *Client) find(id string) (provider, bool) {
	for _, p := range c.providers {
		if p.Provider.ID == id {
			return p, true
		}
	}
	return provider{}, false
}

func (c *Client) callback(p provider) string {
	return c.baseURL + "/api/oauth/" + p.Provider.ID + "/callback"
}

// Address implements port.OAuth.
func (c *Client) Address(id, state, verifier string) (string, bool) {
	p, ok := c.find(id)
	if !ok {
		return "", false
	}
	q := url.Values{"client_id": {p.Credentials.ID}, "redirect_uri": {c.callback(p)}, "response_type": {"code"},
		"scope": {p.scope}, "state": {state}}
	if p.pkce {
		sum := sha256.Sum256([]byte(verifier))
		q.Set("code_challenge", base64.RawURLEncoding.EncodeToString(sum[:]))
		q.Set("code_challenge_method", "S256")
	}
	return p.authorize + "?" + q.Encode(), true
}

// Identify implements port.OAuth. Its errors never contain the code or a token.
func (c *Client) Identify(ctx context.Context, id, code, verifier string) (domain.Identity, error) {
	p, ok := c.find(id)
	if !ok {
		return domain.Identity{}, errors.New("unknown provider")
	}
	form := url.Values{"grant_type": {"authorization_code"}, "client_id": {p.Credentials.ID}, "client_secret": {p.Secret},
		"code": {code}, "redirect_uri": {c.callback(p)}}
	if p.pkce {
		form.Set("code_verifier", verifier)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.token, strings.NewReader(form.Encode()))
	if err != nil {
		return domain.Identity{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	data, err := c.ask(req)
	if err != nil {
		return domain.Identity{}, fmt.Errorf("%s token: %w", p.Name, err)
	}
	var token struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(data, &token); err != nil || token.AccessToken == "" {
		return domain.Identity{}, fmt.Errorf("%s sent no token", p.Name)
	}

	if req, err = http.NewRequestWithContext(ctx, http.MethodGet, p.user, nil); err != nil {
		return domain.Identity{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	if data, err = c.ask(req); err != nil {
		return domain.Identity{}, fmt.Errorf("%s user: %w", p.Name, err)
	}
	who, err := p.read(data)
	if err != nil || who.Subject == "" {
		return domain.Identity{}, fmt.Errorf("%s sent an unexpected user", p.Name)
	}
	who.Provider = p.Provider.ID
	return who, nil
}

func (c *Client) ask(req *http.Request) ([]byte, error) {
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, errors.New("answered " + res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, 4<<20))
}

func readFortyTwo(data []byte) (domain.Identity, error) {
	var u struct {
		ID        json.Number
		Email     string
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}
	err := json.Unmarshal(data, &u)
	// The school gives out these addresses, so they belong to their owner.
	return domain.Identity{Subject: u.ID.String(), Email: u.Email, EmailVerified: true, FirstName: u.FirstName, LastName: u.LastName}, err
}

func readGoogle(data []byte) (domain.Identity, error) {
	var u struct {
		Sub, Email    string
		EmailVerified bool   `json:"email_verified"`
		FirstName     string `json:"given_name"`
		LastName      string `json:"family_name"`
	}
	err := json.Unmarshal(data, &u)
	return domain.Identity{Subject: u.Sub, Email: u.Email, EmailVerified: u.EmailVerified, FirstName: u.FirstName, LastName: u.LastName}, err
}
