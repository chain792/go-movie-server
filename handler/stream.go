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
		relPath := strings.TrimPrefix(r.URL.Path, "/stream/")
		if relPath == "" {
			http.Error(w, "ファイル名が指定されていません", http.StatusBadRequest)
			return
		}

		fullPath, _ := safePath(dir, relPath)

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

		ext := strings.ToLower(filepath.Ext(stat.Name()))
		if mime, ok := mimeTypes[ext]; ok {
			w.Header().Set("Content-Type", mime)
		}

		http.ServeContent(w, r, stat.Name(), stat.ModTime(), f)
	}
}
