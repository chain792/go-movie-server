package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"

	"go_movie/handler"
)

func main() {
	port := flag.String("port", "8080", "サーバーのポート番号")
	dir := flag.String("dir", ".", "動画ファイルのあるディレクトリ")
	cache := flag.String("cache", ".thumbnails", "サムネイルキャッシュディレクトリ")
	password := flag.String("password", "", "アクセスパスワード（未指定なら認証なし）")
	verbose := flag.Bool("verbose", false, "リクエストログを出力する")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/", handler.ListHandler(*dir))
	mux.HandleFunc("/stream/", handler.StreamHandler(*dir))
	mux.HandleFunc("/thumb/", handler.ThumbHandler(*dir, *cache))
	mux.HandleFunc("/ui", handler.UIHandler)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	var h http.Handler = handler.AuthMiddleware(*password, mux)
	if *verbose {
		h = handler.LogMiddleware(h)
	}

	printStartupInfo(*port)
	log.Fatal(http.ListenAndServe(":"+*port, h))
}

func printStartupInfo(port string) {
	fmt.Println("=== スマホからアクセス ===")
	ifaces, _ := net.Interfaces()
	for _, iface := range ifaces {
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok {
				if ip4 := ipnet.IP.To4(); ip4 != nil && !ip4.IsLoopback() {
					fmt.Printf("  http://%s:%s/ui\n", ip4, port)
				}
			}
		}
	}
	fmt.Println("=== ブラウザで開く ===")
	fmt.Printf("  http://localhost:%s/ui\n", port)
	fmt.Println("=========================")
}
