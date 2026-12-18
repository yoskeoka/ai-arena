package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/yoskeoka/ai-arena/internal/platform/authtest"
)

func TestAuthorizeUsesRegisteredCallback(t *testing.T) {
	const registered = "http://localhost:10000/auth/github/callback"
	callback, err := parseCallbackURL(registered)
	if err != nil {
		t.Fatal(err)
	}
	handler := newHandler(callback)
	for _, candidate := range []string{
		registered,
		"https://localhost:10000/auth/github/callback",
		"http://127.0.0.1:10000/auth/github/callback",
		"http://localhost:10001/auth/github/callback",
		"http://localhost:10000/other",
		registered + "?unexpected=1",
	} {
		t.Run(candidate, func(t *testing.T) {
			values := url.Values{
				"user_id": {authtest.DefaultGitHubOAuthTestUserID}, "state": {"state + value"}, "redirect_uri": {candidate},
			}
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/authorize", strings.NewReader(values.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			resp := httptest.NewRecorder()
			handler.ServeHTTP(resp, req)
			if candidate != registered {
				if resp.Code != http.StatusBadRequest || resp.Header().Get("Location") != "" {
					t.Fatalf("unexpected response: %d %s", resp.Code, resp.Header().Get("Location"))
				}
				return
			}
			redirect, err := url.Parse(resp.Header().Get("Location"))
			if err != nil {
				t.Fatal(err)
			}
			query := redirect.Query()
			redirect.RawQuery = ""
			if resp.Code != http.StatusFound || redirect.String() != registered ||
				query.Get("state") != "state + value" || query.Get("code") != codeForUser(authtest.DefaultGitHubOAuthTestUserID) {
				t.Fatalf("unexpected callback: %d %s %v", resp.Code, redirect, query)
			}
		})
	}
}
