// Package oauthclient exchanges authorization codes and reads verified identities.
// Access tokens are used only for profile requests and are never persisted.
package oauthclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/oauth2"
)

var ErrVerifiedEmail = errors.New("provider did not supply a verified email")

type Identity struct{ Subject, Email, Name string }

type Provider struct {
	name                  string
	config                oauth2.Config
	client                *http.Client
	profileURL, emailsURL string
}

func New(name, clientID, secret, callback string) *Provider {
	p := &Provider{name: name, client: &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}}
	p.config = oauth2.Config{ClientID: clientID, ClientSecret: secret, RedirectURL: callback}
	switch name {
	case "google":
		p.config.Endpoint = oauth2.Endpoint{AuthURL: "https://accounts.google.com/o/oauth2/v2/auth", TokenURL: "https://oauth2.googleapis.com/token", AuthStyle: oauth2.AuthStyleInParams}
		p.config.Scopes = []string{"openid", "email", "profile"}
		p.profileURL = "https://openidconnect.googleapis.com/v1/userinfo"
	case "github":
		p.config.Endpoint = oauth2.Endpoint{AuthURL: "https://github.com/login/oauth/authorize", TokenURL: "https://github.com/login/oauth/access_token", AuthStyle: oauth2.AuthStyleInParams}
		p.config.Scopes = []string{"read:user", "user:email"}
		p.profileURL = "https://api.github.com/user"
		p.emailsURL = "https://api.github.com/user/emails?per_page=100"
	default:
		panic("oauthclient: unsupported provider")
	}
	return p
}

func (p *Provider) AuthorizationURL(state, verifier string) string {
	options := []oauth2.AuthCodeOption{oauth2.S256ChallengeOption(verifier)}
	if p.name == "google" {
		options = append(options, oauth2.SetAuthURLParam("prompt", "select_account"))
	}
	return p.config.AuthCodeURL(state, options...)
}

func (p *Provider) Identity(ctx context.Context, code, verifier string) (Identity, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	ctx = context.WithValue(ctx, oauth2.HTTPClient, p.client)
	token, err := p.config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	// Exchange errors can contain response bodies or credentials; never return them.
	if err != nil || token.AccessToken == "" {
		return Identity{}, errors.New("provider token exchange failed")
	}
	if p.name == "google" {
		var profile struct {
			Sub      string `json:"sub"`
			Email    string `json:"email"`
			Name     string `json:"name"`
			Verified bool   `json:"email_verified"`
		}
		if err := p.get(ctx, p.profileURL, token.AccessToken, &profile); err != nil {
			return Identity{}, err
		}
		if !profile.Verified || profile.Email == "" {
			return Identity{}, ErrVerifiedEmail
		}
		if profile.Sub == "" {
			return Identity{}, errors.New("missing provider subject")
		}
		return Identity{Subject: profile.Sub, Email: profile.Email, Name: profile.Name}, nil
	}
	var profile struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		Login string `json:"login"`
	}
	if err := p.get(ctx, p.profileURL, token.AccessToken, &profile); err != nil {
		return Identity{}, err
	}
	if profile.ID <= 0 {
		return Identity{}, errors.New("missing provider subject")
	}
	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := p.get(ctx, p.emailsURL, token.AccessToken, &emails); err != nil {
		return Identity{}, err
	}
	email := ""
	for _, entry := range emails {
		if entry.Verified && entry.Email != "" && (email == "" || entry.Primary) {
			email = entry.Email
			if entry.Primary {
				break
			}
		}
	}
	if email == "" {
		return Identity{}, ErrVerifiedEmail
	}
	name := profile.Name
	if name == "" {
		name = profile.Login
	}
	return Identity{Subject: strconv.FormatInt(profile.ID, 10), Email: email, Name: name}, nil
}

func (p *Provider) get(ctx context.Context, url, token string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return errors.New("invalid provider request")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "cs-grind-year")
	if p.name == "github" {
		req.Header.Set("X-GitHub-Api-Version", "2026-03-10")
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return errors.New("provider profile request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("provider profile status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(target); err != nil {
		return errors.New("invalid provider profile")
	}
	return nil
}
