package main

import (
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"go.uber.org/zap"
)

func TestContentSecurityPolicy(t *testing.T) {
	h := router(zap.NewNop().Sugar(), nil)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://hello.natwelch.com/", nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	got := rec.Header().Get("Content-Security-Policy")
	m := regexp.MustCompile(`'nonce-([^']+)'`).FindStringSubmatch(got)
	if m == nil {
		t.Fatalf("CSP has no nonce: %q", got)
	}
	if want := strings.ReplaceAll(csp, "$NONCE", m[0]); got != want {
		t.Errorf("CSP = %q, want %q", got, want)
	}
	attr := regexp.MustCompile(`<script type="module" nonce="([^"]+)">`).FindStringSubmatch(rec.Body.String())
	if attr == nil || html.UnescapeString(attr[1]) != m[1] {
		t.Errorf("inline script nonce = %v, want %q", attr, m[1])
	}
	if hsts := rec.Header().Get("Strict-Transport-Security"); hsts != "" {
		t.Errorf("Strict-Transport-Security = %q, want none", hsts)
	}
}
