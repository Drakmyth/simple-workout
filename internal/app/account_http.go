package app

import (
	"crypto/rand"
	"crypto/sha256"
	"net/http"
	"time"
)

const sessionCookie = "__Host-workout-session"
const sessionLifetime = 12 * time.Hour

// Bound concurrent password checks independently of database concurrency.
var passwordChecks = make(chan struct{}, 2)

func (a *App) caller(r *http.Request) (Caller, error) {
	var caller Caller
	token, err := r.Cookie(sessionCookie)
	if err != nil {
		return caller, err
	}
	hash := sha256.Sum256([]byte(token.Value))
	err = a.store.db.QueryRowContext(r.Context(), `SELECT user_id FROM sessions WHERE token_hash = ? AND expires_at > ?`, hash[:], time.Now().Unix()).Scan(&caller.UserID)
	return caller, err
}

func (a *App) accountPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	_, err := a.caller(r)
	a.render(w, "account.html", struct{ SignedIn, Invalid bool }{SignedIn: err == nil})
}

func (a *App) signIn(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid sign-in request", http.StatusBadRequest)
		return
	}
	select {
	case passwordChecks <- struct{}{}:
		defer func() { <-passwordChecks }()
	default:
		http.Error(w, "Try again shortly", http.StatusTooManyRequests)
		return
	}
	caller, err := a.store.authenticate(r.Context(), r.PostForm.Get("username"), r.PostForm.Get("password"))
	if err == errInvalidCredentials {
		a.render(w, "account.html", struct{ SignedIn, Invalid bool }{Invalid: true})
		return
	}
	if err != nil {
		a.serverError(w, "sign in", err)
		return
	}
	if err := a.revokeSession(r); err != nil {
		a.serverError(w, "revoke session", err)
		return
	}
	token := rand.Text()
	hash := sha256.Sum256([]byte(token))
	now := time.Now()
	if _, err := a.store.db.ExecContext(r.Context(), `DELETE FROM sessions WHERE expires_at <= ?`, now.Unix()); err != nil {
		a.serverError(w, "expire sessions", err)
		return
	}
	if _, err := a.store.db.ExecContext(r.Context(), `INSERT INTO sessions VALUES (?, ?, ?)`, hash[:], caller.UserID, now.Add(sessionLifetime).Unix()); err != nil {
		a.serverError(w, "create session", err)
		return
	}
	setSessionCookie(w, token, int(sessionLifetime.Seconds()))
	http.Redirect(w, r, "/account", http.StatusSeeOther)
}

func (a *App) revokeSession(r *http.Request) error {
	token, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil
	}
	hash := sha256.Sum256([]byte(token.Value))
	_, err = a.store.db.ExecContext(r.Context(), `DELETE FROM sessions WHERE token_hash = ?`, hash[:])
	return err
}

func (a *App) signOut(w http.ResponseWriter, r *http.Request) {
	if err := a.revokeSession(r); err != nil {
		a.serverError(w, "sign out", err)
		return
	}
	setSessionCookie(w, "", -1)
	http.Redirect(w, r, "/account", http.StatusSeeOther)
}

func setSessionCookie(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: token, Path: "/", MaxAge: maxAge,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}
