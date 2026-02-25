package handler

import "net/http"

// UIHandler はフロントエンドHTMLを配信する
func UIHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "templates/index.html")
}
