package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testHandlers(cfg Config) *Handlers {
	h := NewHandlers(cfg, NewOAuthClient())
	h.now = func() time.Time { return time.Unix(1_000_000, 0) }
	return h
}

func TestHandleMeGuest(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/me", nil)
	testHandlers(Config{SigningKey: []byte("k")}).handleMe(rec, req)

	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body["authenticated"] != false || body["is_owner"] != false {
		t.Fatalf("guest /me = %v", body)
	}
}

func TestHandleMeOwner(t *testing.T) {
	t.Parallel()
	cfg := Config{SigningKey: []byte("k"), OwnerUserID: 522224}
	tok, _ := SignIdentity(Identity{UserID: 522224, Login: "theding0x", IsOwner: true, Exp: time.Now().Add(time.Hour).Unix()}, cfg.SigningKey)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/me", nil)
	req.AddCookie(&http.Cookie{Name: SessionCookie, Value: tok})
	testHandlers(cfg).handleMe(rec, req)

	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body["is_owner"] != true || body["login"] != "theding0x" {
		t.Fatalf("owner /me = %v", body)
	}
}

func TestHandleLoginRedirectsWhenConfigured(t *testing.T) {
	t.Parallel()
	cfg := Config{ClientID: "cid", ClientSecret: "s", SigningKey: []byte("k"), OAuthConfigured: true, RedirectBaseURL: "https://app.daskap.io/api"}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/github/login", nil)
	testHandlers(cfg).handleLogin(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("login status = %d, want 302", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc == "" {
		t.Fatal("login: no Location header")
	}
}

func TestHandleLoginUnavailableWhenUnconfigured(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/github/login", nil)
	testHandlers(Config{}).handleLogin(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("login status = %d, want 503", rec.Code)
	}
}

func TestHandleLogoutClearsCookie(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/logout", nil)
	testHandlers(Config{}).handleLogout(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want 204", rec.Code)
	}
	if sc := rec.Result().Cookies(); len(sc) == 0 || sc[0].MaxAge >= 0 {
		t.Fatalf("logout did not expire cookie: %v", sc)
	}
}

func TestHandleCallbackSuccess(t *testing.T) {
	t.Parallel()

	// Stub GitHub token endpoint: returns access token JSON.
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"access_token":"gho_x"}`)
	}))
	defer tokenSrv.Close()

	// Stub GitHub user endpoint: returns owner user JSON.
	userSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":522224,"login":"theding0x"}`)
	}))
	defer userSrv.Close()

	cfg := Config{
		OAuthConfigured: true,
		ClientID:        "cid",
		ClientSecret:    "s",
		OwnerUserID:     522224,
		SigningKey:       []byte("k"),
		RedirectBaseURL: "https://app.daskap.io/api",
	}
	client := &OAuthClient{
		HTTP:        http.DefaultClient,
		AuthorizeEP: "https://github.com/login/oauth/authorize",
		TokenEP:     tokenSrv.URL,
		UserEP:      userSrv.URL,
	}
	h := &Handlers{cfg: cfg, client: client, now: func() time.Time { return time.Unix(1_000_000, 0) }}

	const state = "teststate123"
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/github/callback?state="+state+"&code=xcode", nil)
	req.AddCookie(&http.Cookie{Name: SessionCookie, Value: oauthStatePrefix + state})
	rec := httptest.NewRecorder()

	h.handleCallback(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("callback status = %d, want 302; body: %s", rec.Code, rec.Body.String())
	}
	if loc := rec.Header().Get("Location"); loc != "/" {
		t.Fatalf("callback Location = %q, want /", loc)
	}

	// Find the session cookie.
	var sessionVal string
	for _, c := range rec.Result().Cookies() {
		if c.Name == SessionCookie {
			sessionVal = c.Value
			break
		}
	}
	if sessionVal == "" {
		t.Fatal("callback: no __session cookie set")
	}

	// Verify the signed session contains the right identity.
	id, err := VerifyIdentity(sessionVal, cfg.SigningKey, time.Unix(999_999, 0))
	if err != nil {
		t.Fatalf("VerifyIdentity: %v", err)
	}
	if !id.IsOwner {
		t.Error("expected IsOwner = true")
	}
	if id.Login != "theding0x" {
		t.Errorf("Login = %q, want theding0x", id.Login)
	}
}

func TestHandleLoginStoresStateInSessionCookie(t *testing.T) {
	t.Parallel()
	cfg := Config{ClientID: "cid", ClientSecret: "s", SigningKey: []byte("k"), OAuthConfigured: true, RedirectBaseURL: "https://app.daskap.io/api"}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/github/login", nil)
	testHandlers(cfg).handleLogin(rec, req)

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != SessionCookie {
		t.Fatalf("login cookies = %v, want exactly one %s", cookies, SessionCookie)
	}
	if !strings.HasPrefix(cookies[0].Value, oauthStatePrefix) {
		t.Fatalf("login cookie = %q, want %q prefix", cookies[0].Value, oauthStatePrefix)
	}
	if !strings.Contains(rec.Header().Get("Location"), "state="+strings.TrimPrefix(cookies[0].Value, oauthStatePrefix)) {
		t.Fatalf("Location %q does not carry the cookie's state", rec.Header().Get("Location"))
	}
}

func TestHandleCallbackRejectsBadState(t *testing.T) {
	t.Parallel()
	cfg := Config{OAuthConfigured: true, SigningKey: []byte("k")}
	signed, _ := SignIdentity(Identity{UserID: 1, Exp: time.Now().Add(time.Hour).Unix()}, cfg.SigningKey)

	cases := map[string]*http.Cookie{
		"no cookie":           nil,
		"wrong state":         {Name: SessionCookie, Value: oauthStatePrefix + "other"},
		"empty pending state": {Name: SessionCookie, Value: oauthStatePrefix},
		"signed session":      {Name: SessionCookie, Value: signed},
		"legacy state cookie": {Name: "cs_oauth_state", Value: "teststate123"},
	}
	for name, cookie := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, "/v1/auth/github/callback?state=teststate123&code=x", nil)
			if cookie != nil {
				req.AddCookie(cookie)
			}
			rec := httptest.NewRecorder()
			testHandlers(cfg).handleCallback(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
		})
	}
}

func TestPendingStateIsGuest(t *testing.T) {
	t.Parallel()
	cfg := Config{SigningKey: []byte("k")}
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/me", nil)
	req.AddCookie(&http.Cookie{Name: SessionCookie, Value: oauthStatePrefix + "abc"})
	if id := cfg.IdentityFromRequest(req); id.UserID != 0 {
		t.Fatalf("pending state verified as identity %+v", id)
	}
}

func TestHandleLogoutExpiresLegacyCookies(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/logout", nil)
	testHandlers(Config{}).handleLogout(rec, req)

	expired := map[string]bool{}
	for _, c := range rec.Result().Cookies() {
		if c.MaxAge < 0 {
			expired[c.Name] = true
		}
	}
	for _, name := range append([]string{SessionCookie}, legacyCookies...) {
		if !expired[name] {
			t.Errorf("logout did not expire %s", name)
		}
	}
}
