package handler

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

var mimeTypes = map[string]string{
	".mp4":  "video/mp4",
	".webm": "video/webm",
	".ogg":  "video/ogg",
	".mov":  "video/mp4",
	".mkv":  "video/x-matroska",
	".avi":  "video/x-msvideo",
}

// StreamHandler は動画ファイルをRange Request対応でストリーミングする
func StreamHandler(dir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// /stream/subdir/movie.mp4 -> subdir/movie.mp4
		relPath := strings.TrimPrefix(r.URL.Path, "/stream/")
		if relPath == "" {
			http.Error(w, "ファイル名が指定されていません", http.StatusBadRequest)
			return
		}

		// パストラバーサル攻撃を防ぐ
		fullPath := filepath.Join(dir, filepath.Clean("/"+relPath))
		if !strings.HasPrefix(fullPath, filepath.Clean(dir)) {
			http.Error(w, "不正なパスです", http.StatusForbidden)
			return
		}

		f, err := os.Open(fullPath)
		if err != nil {
			http.Error(w, "ファイルが開けません: "+err.Error(), http.StatusNotFound)
			return
		}
		defer f.Close()

		stat, err := f.Stat()
		if err != nil {
			http.Error(w, "ファイル情報取得失敗", http.StatusInternalServerError)
			return
		}

		// Content-Typeを拡張子から判定してヘッダーにセットする
		ext := strings.ToLower(filepath.Ext(stat.Name()))
		if mime, ok := mimeTypes[ext]; ok {
			w.Header().Set("Content-Type", mime)
		}

		// Range Requestを自動処理（シーク対応の核心）
		http.ServeContent(w, r, stat.Name(), stat.ModTime(), f)
	}
}
