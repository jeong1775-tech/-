package main

import (
	_ "embed"
	"net/url"
	"os"
	"path/filepath"

	"github.com/jchv/go-webview2"
)

//go:embed index.html
var page []byte

func main() {
	base, err := os.UserCacheDir() // %LOCALAPPDATA%
	if err != nil {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "NaesuCalc")
	_ = os.MkdirAll(dir, 0o755)
	file := filepath.Join(dir, "index.html")
	_ = os.WriteFile(file, page, 0o644)

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  filepath.Join(dir, "webview"),
		WindowOptions: webview2.WindowOptions{
			Title:  "내수율 계산기",
			Width:  480,
			Height: 900,
			Center: true,
		},
	})
	if w == nil {
		return
	}
	defer w.Destroy()
	w.SetSize(400, 600, webview2.HintMin)
	u := url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(file)}
	w.Navigate(u.String())
	w.Run()
}
