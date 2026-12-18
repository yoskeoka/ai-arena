// Command github-oauth-test-double starts a repo-owned mock GitHub OAuth server for local and CI verification.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/yoskeoka/ai-arena/internal/platform/authtest"
)

func main() {
	listenAddr := flag.String("listen-addr", "127.0.0.1:10001", "listen address")
	postgresDSN := flag.String("postgres-dsn", "", "optional PostgreSQL DSN for seeding canonical auth test users")
	callbackURL := flag.String("callback-url", "", "registered loopback GitHub callback URL")
	flag.Parse()

	logger := log.New(os.Stdout, "github-oauth-test-double: ", log.LstdFlags)
	callback, err := parseCallbackURL(*callbackURL)
	if err != nil {
		logger.Fatal(err)
	}
	if err := authtest.SeedGitHubOAuthTestUsersFromEnv(context.Background(), *postgresDSN, time.Now().UTC()); err != nil {
		logger.Fatal(err)
	}
	server := &http.Server{
		Addr:              strings.TrimSpace(*listenAddr),
		Handler:           newHandler(callback),
		ReadHeaderTimeout: 5 * time.Second,
	}
	logger.Printf("listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal(err)
	}
}

func newHandler(callback url.URL) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealthz)
	mux.HandleFunc("GET /authorize", handleAuthorizeForm)
	mux.HandleFunc("POST /authorize", func(w http.ResponseWriter, r *http.Request) {
		handleAuthorizeSubmit(w, r, callback)
	})
	mux.HandleFunc("POST /token", handleAccessToken)
	mux.HandleFunc("POST /access_token", handleAccessToken)
	mux.HandleFunc("GET /user", handleUser)
	return mux
}

func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func handleAuthorizeForm(w http.ResponseWriter, r *http.Request) {
	selectedUserID := strings.TrimSpace(r.URL.Query().Get("user_id"))
	if selectedUserID == "" {
		selectedUserID = authtest.DefaultGitHubOAuthTestUserID
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	state := html.EscapeString(r.URL.Query().Get("state"))
	redirectURI := html.EscapeString(r.URL.Query().Get("redirect_uri"))
	clientID := html.EscapeString(r.URL.Query().Get("client_id"))
	selectedValue := html.EscapeString(selectedUserID)

	var hints strings.Builder
	for _, user := range authtest.GitHubOAuthTestUsers() {
		_, _ = fmt.Fprintf(&hints, "<li><code>%s</code> - %s</li>", html.EscapeString(user.UserID), html.EscapeString(user.DisplayHintLine))
	}

	_, _ = fmt.Fprintf(w, `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>GitHub OAuth Test Double</title>
</head>
<body>
  <main>
    <h1>GitHub OAuth Test Double</h1>
    <p>Client ID: %s</p>
    <form method="post" action="/authorize">
      <input type="hidden" name="state" value="%s">
      <input type="hidden" name="redirect_uri" value="%s">
      <label for="user_id">User ID</label>
      <input id="user_id" name="user_id" type="text" value="%s" autocomplete="off">
      <button type="submit">Login</button>
    </form>
    <section>
      <h2>Available test users</h2>
      <ul>%s</ul>
    </section>
  </main>
</body>
</html>`, clientID, state, redirectURI, selectedValue, hints.String())
}

func handleAuthorizeSubmit(w http.ResponseWriter, r *http.Request, redirect url.URL) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	user, ok := authtest.LookupGitHubOAuthTestUser(r.FormValue("user_id"))
	if !ok {
		http.Error(w, "unknown user_id", http.StatusBadRequest)
		return
	}
	if r.FormValue("redirect_uri") != redirect.String() {
		http.Error(w, "redirect_uri does not match the registered callback", http.StatusBadRequest)
		return
	}
	query := redirect.Query()
	query.Set("code", codeForUser(user.UserID))
	query.Set("state", strings.TrimSpace(r.FormValue("state")))
	redirect.RawQuery = query.Encode()
	http.Redirect(w, r, redirect.String(), http.StatusFound)
}

func handleAccessToken(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	userID, ok := userIDFromCode(r.FormValue("code"))
	if !ok {
		http.Error(w, "invalid code", http.StatusBadRequest)
		return
	}
	if _, ok := authtest.LookupGitHubOAuthTestUser(userID); !ok {
		http.Error(w, "unknown user_id", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": tokenForUser(userID),
		"token_type":   "bearer",
		"scope":        "read:user",
	})
}

func handleUser(w http.ResponseWriter, r *http.Request) {
	authz := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(authz, "Bearer ") {
		http.Error(w, "missing bearer token", http.StatusUnauthorized)
		return
	}
	userID, ok := userIDFromToken(strings.TrimPrefix(authz, "Bearer "))
	if !ok {
		http.Error(w, "invalid bearer token", http.StatusUnauthorized)
		return
	}
	user, ok := authtest.LookupGitHubOAuthTestUser(userID)
	if !ok {
		http.Error(w, "unknown user_id", http.StatusUnauthorized)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":    user.NumericID,
		"login": user.Login,
		"email": user.Email,
	})
}

func parseCallbackURL(raw string) (url.URL, error) {
	const callbackPath = "/auth/github/callback"
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.User != nil || u.String() != "http://"+u.Host+callbackPath {
		return url.URL{}, fmt.Errorf("expected a loopback HTTP GitHub callback URL")
	}
	host := u.Hostname()
	ip, ipErr := netip.ParseAddr(host)
	if host != "localhost" && (ipErr != nil || !ip.IsLoopback()) {
		return url.URL{}, fmt.Errorf("expected a loopback callback host")
	}
	port, err := strconv.ParseUint(u.Port(), 10, 16)
	if err != nil || port == 0 {
		return url.URL{}, fmt.Errorf("expected an explicit callback port")
	}
	return *u, nil
}

func codeForUser(userID string) string {
	return "github-test-code:" + strings.TrimSpace(userID)
}

func userIDFromCode(code string) (string, bool) {
	return strings.CutPrefix(strings.TrimSpace(code), "github-test-code:")
}

func tokenForUser(userID string) string {
	return "github-test-token:" + strings.TrimSpace(userID)
}

func userIDFromToken(token string) (string, bool) {
	return strings.CutPrefix(strings.TrimSpace(token), "github-test-token:")
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
