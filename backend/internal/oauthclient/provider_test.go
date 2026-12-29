package oauthclient

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestProviderCodeExchangeAndVerifiedEmail(t *testing.T) {
	for _, name := range []string{"google", "github"} {
		t.Run(name, func(t *testing.T) {
			verified := true
			var verifier string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Path == "/token" {
					if err := r.ParseForm(); err != nil {
						t.Error(err)
					}
					verifier = r.Form.Get("code_verifier")
					if r.Form.Get("client_secret") != "test-secret" || r.Form.Get("code") != "test-code" {
						t.Error("missing exchange credentials")
					}
					w.Write([]byte(`{"access_token":"test-token","token_type":"Bearer"}`))
					return
				}
				if r.Header.Get("Authorization") != "Bearer test-token" {
					t.Error("profile token missing")
				}
				switch r.URL.Path {
				case "/profile":
					if name == "google" {
						if verified {
							w.Write([]byte(`{"sub":"google-123","email":"user@example.com","email_verified":true,"name":"Example"}`))
						} else {
							w.Write([]byte(`{"sub":"google-123","email":"user@example.com","email_verified":false}`))
						}
					} else {
						w.Write([]byte(`{"id":123,"login":"example","name":null,"email":null}`))
					}
				case "/emails":
					if verified {
						w.Write([]byte(`[{"email":"wrong@example.com","primary":false,"verified":true},{"email":"user@example.com","primary":true,"verified":true}]`))
					} else {
						w.Write([]byte(`[{"email":"user@example.com","primary":true,"verified":false}]`))
					}
				}
			}))
			defer server.Close()
			p := New(name, "test-client", "test-secret", "http://localhost/callback")
			authorization, _ := url.Parse(p.AuthorizationURL("test-state", "test-verifier"))
			if authorization.Query().Get("state") != "test-state" || authorization.Query().Get("code_challenge_method") != "S256" || authorization.Query().Get("code_challenge") == "" {
				t.Fatal("authorization protections missing")
			}
			if strings.Contains(authorization.String(), "test-secret") {
				t.Fatal("secret in authorization URL")
			}
			p.config.Endpoint.TokenURL = server.URL + "/token"
			p.profileURL = server.URL + "/profile"
			p.emailsURL = server.URL + "/emails"
			identity, err := p.Identity(t.Context(), "test-code", "test-verifier")
			if err != nil || identity.Email != "user@example.com" || verifier != "test-verifier" {
				t.Fatalf("identity=%+v verifier=%s err=%v", identity, verifier, err)
			}
			verified = false
			_, err = p.Identity(t.Context(), "test-code", "test-verifier")
			if !errors.Is(err, ErrVerifiedEmail) {
				t.Fatalf("unverified email accepted: %v", err)
			}
		})
	}
}
