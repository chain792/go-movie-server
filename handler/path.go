package handler

import (
	"path/filepath"
	"strings"
)

// safePath はURLから取得した相対パスをサニタイズし、baseDir配下の絶対パスを返す。
// パストラバーサル攻撃を防ぐ。
func safePath(baseDir, relPath string) (fullPath string, clean string) {
	clean = filepath.Clean("/" + relPath)[1:] // 先頭"/"を付けてCleanし、先頭"/"を除去
	fullPath = filepath.Join(baseDir, clean)
	return fullPath, clean
}

// isVideoExt は拡張子が動画ファイルかを判定する
func isVideoExt(name string) bool {
	return videoExts[strings.ToLower(filepath.Ext(name))]
}
