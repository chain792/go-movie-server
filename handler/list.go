package handler

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

var videoExts = map[string]bool{
	".mp4":  true,
	".webm": true,
	".ogg":  true,
	".mov":  true,
	".mkv":  true,
	".avi":  true,
}

// Entry は動画一覧APIのレスポンスエントリ
type Entry struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Type     string `json:"type"` // "video" or "dir"
	URL      string `json:"url,omitempty"`
	ThumbURL string `json:"thumb_url,omitempty"`
}

// ListHandler は指定パス直下のフォルダと動画を返す
func ListHandler(dir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		_, relPath := safePath(dir, r.URL.Query().Get("path"))
		targetDir := filepath.Join(dir, relPath)

		entries, err := os.ReadDir(targetDir)
		if err != nil {
			http.Error(w, "ディレクトリが読み込めません: "+err.Error(), http.StatusInternalServerError)
			return
		}

		var result []Entry
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			entryRel := filepath.Join(relPath, e.Name())
			if e.IsDir() {
				result = append(result, Entry{
					Name: e.Name(),
					Path: entryRel,
					Type: "dir",
				})
			} else if isVideoExt(e.Name()) {
				result = append(result, Entry{
					Name:     e.Name(),
					Path:     entryRel,
					Type:     "video",
					URL:      "/stream/" + entryRel,
					ThumbURL: "/thumb/" + entryRel,
				})
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}
