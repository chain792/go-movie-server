package handler

import (
	"crypto/rand"
	"encoding/hex"
	"html/template"
	"log"
	"net/http"
	"sync"
)

var (
	sessionMu     sync.Mutex
	validSessions = map[string]bool{}
	loginTmpl     *template.Template
)

func init() {
	var err error
	loginTmpl, err = template.ParseFiles("templates/login.html")
	if err != nil {
		log.Printf("login.html テンプレート読み込みスキップ: %v", err)
	}
}

func newToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// AuthMiddleware はパスワードが設定されている場合のみ認証を要求する
func AuthMiddleware(password string, next http.Handler) http.Handler {
	if password == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" {
			loginHandler(password, w, r)
			return
		}

		cookie, err := r.Cookie("session")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		sessionMu.Lock()
		valid := validSessions[cookie.Value]
		sessionMu.Unlock()
		if !valid {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func loginHandler(password string, w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		if r.FormValue("password") == password {
			token := newToken()
			sessionMu.Lock()
			validSessions[token] = true
			sessionMu.Unlock()
			http.SetCookie(w, &http.Cookie{Name: "session", Value: token, Path: "/"})
			http.Redirect(w, r, "/ui", http.StatusSeeOther)
			return
		}
		loginPage(w, true)
		return
	}
	loginPage(w, false)
}

func loginPage(w http.ResponseWriter, failed bool) {
	if loginTmpl == nil {
		http.Error(w, "テンプレート未読み込み", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	loginTmpl.Execute(w, struct{ Failed bool }{Failed: failed})
}
