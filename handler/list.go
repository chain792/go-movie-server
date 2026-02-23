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

type VideoFile struct {
	Name string `json:"name"`
	Path string `json:"path"` // サブディレクトリ含む相対パス
	URL  string `json:"url"`
}

// ListHandler は動画ディレクトリを再帰探索してJSON一覧を返す
func ListHandler(dir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		var videos []VideoFile
		err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			ext := strings.ToLower(filepath.Ext(path))
			if videoExts[ext] {
				rel, _ := filepath.Rel(dir, path)
				videos = append(videos, VideoFile{
					Name: d.Name(),
					Path: rel,
					URL:  "/stream/" + rel,
				})
			}
			return nil
		})
		if err != nil {
			http.Error(w, "探索エラー: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(videos)
	}
}
