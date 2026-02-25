package handler

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ThumbHandler はサムネイル画像を返す（なければffmpegで生成する）
// cacheDir にサムネイルを保存する（動画ディレクトリとは独立）
func ThumbHandler(dir, cacheDir string) http.HandlerFunc {
	os.MkdirAll(cacheDir, 0755)

	return func(w http.ResponseWriter, r *http.Request) {
		relPath := strings.TrimPrefix(r.URL.Path, "/thumb/")
		if relPath == "" {
			http.Error(w, "ファイル名が指定されていません", http.StatusBadRequest)
			return
		}

		videoPath, clean := safePath(dir, relPath)
		thumbPath := filepath.Join(cacheDir, clean+".jpg")
		os.MkdirAll(filepath.Dir(thumbPath), 0755)

		if _, err := os.Stat(thumbPath); os.IsNotExist(err) {
			if err := generateThumb(videoPath, thumbPath); err != nil {
				http.Error(w, "サムネイル生成失敗: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}

		w.Header().Set("Content-Type", "image/jpeg")
		http.ServeFile(w, r, thumbPath)
	}
}

func generateThumb(videoPath, thumbPath string) error {
	cmd := exec.Command("ffmpeg", "-ss", "5", "-i", videoPath, "-vframes", "1", thumbPath)
	return cmd.Run()
}
