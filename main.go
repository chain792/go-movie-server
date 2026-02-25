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
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/", handler.ListHandler(*dir))
	mux.HandleFunc("/stream/", handler.StreamHandler(*dir))
	mux.HandleFunc("/thumb/", handler.ThumbHandler(*dir, *cache))
	mux.HandleFunc("/ui", uiHandler)

	addr := ":" + *port
	printLocalIPs(*port)
	fmt.Println("=== ブラウザで開く ===")
	fmt.Printf("  http://localhost%s/ui\n\n", addr)
	log.Fatal(http.ListenAndServe(addr, logMiddleware(handler.AuthMiddleware(*password, mux))))
}

func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		log.Printf("method=%s, path=%s, remote=%s, range=%s",
			r.Method, r.URL.Path, r.RemoteAddr, r.Header.Get("Range"))
		next.ServeHTTP(w, r)
	})
}

func uiHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "templates/index.html")
}

func printLocalIPs(port string) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return
	}
	fmt.Println("=== スマホからアクセス ===")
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
}
