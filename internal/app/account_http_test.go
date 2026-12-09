package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAccountSession(t *testing.T) {
	app := newTestApp(t)
	if err := app.store.createLocalAccount(context.Background(), "Test-User", "example long password"); err != nil {
		t.Fatal(err)
	}
	request := func(method, path, body string, cookie *http.Cookie, crossSite bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if crossSite {
			r.Header.Set("Sec-Fetch-Site", "cross-site")
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		app.Handler().ServeHTTP(w, r)
		return w
	}
	w := request("POST", "/account/sign-in", "username=test-user&password=wrong", nil, false)
	if !strings.Contains(w.Body.String(), "Invalid username or password") || len(w.Result().Cookies()) != 0 {
		t.Fatal("invalid credentials received a session")
	}
	w = request("POST", "/account/sign-in", "username=TEST-USER&password=example+long+password", nil, false)
	cookies := w.Result().Cookies()
	if w.Code != 303 || len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly {
		t.Fatal("expected secure session")
	}
	cookie := cookies[0]
	signedIn := func() bool {
		return strings.Contains(request("GET", "/account", "", cookie, false).Body.String(), "You are signed in")
	}
	if !signedIn() {
		t.Fatal("session did not authenticate")
	}
	if w := request("POST", "/account/sign-out", "", cookie, true); w.Code != 403 || !signedIn() {
		t.Fatal("cross-site sign-out was not rejected")
	}
	if w := request("POST", "/account/sign-out", "", cookie, false); w.Code != 303 || signedIn() {
		t.Fatal("sign-out did not revoke session")
	}
}
