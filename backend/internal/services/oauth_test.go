package services

import "testing"

func TestSafeOAuthNext(t *testing.T) {
	for _, path := range []string{"https://evil.example", "//evil.example", "/\\evil.example", "/api/v1/auth/logout", "/login", "/register", "/dashboard\nLocation:evil", "/%2f%2fevil.example", "/dashboardish", ""} {
		if got := SafeOAuthNext(path); got != "/dashboard" {
			t.Errorf("accepted %q -> %q", path, got)
		}
	}
	for _, path := range []string{"/progress", "/roadmap?month=2", "/settings", "/whiteboards/123"} {
		if got := SafeOAuthNext(path); got != path {
			t.Errorf("lost return path %q -> %q", path, got)
		}
	}
}
