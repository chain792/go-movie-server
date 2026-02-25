package handler

import (
	"log"
	"net/http"
)

// LogMiddleware は全リクエストをログ出力するミドルウェア
func LogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("method=%s, path=%s, remote=%s, range=%s",
			r.Method, r.URL.Path, r.RemoteAddr, r.Header.Get("Range"))
		next.ServeHTTP(w, r)
	})
}
