package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

//go:embed all:web/dist
var ui embed.FS

func main() {
	port := flag.Int("port", 8080, "local HTTP port")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: recall [-port 8080] [vault-directory]")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}
	if _, err := ui.ReadFile("web/dist/app/index.html"); err != nil {
		log.Fatal("Build the UI first: npm --prefix web ci && npm --prefix web run build")
	}
	dir := flag.Arg(0)
	if dir == "" {
		dir = "vault"
	}
	root, err := openVault(dir, flag.NArg() == 0)
	if err != nil {
		log.Fatal(err)
	}
	defer root.Close()
	app := &server{root: root, ask: codex}
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		log.Fatal(err)
	}
	web, err := fs.Sub(ui, "web/dist/app")
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", app.routes())
	mux.Handle("/", http.FileServerFS(web))
	srv := &http.Server{
		Handler:           localOnly(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       time.Minute,
	}
	fmt.Printf("Recall · %s · http://%s\n", root.Name(), listener.Addr())
	log.Fatal(srv.Serve(listener))
}

func localOnly(next http.Handler) http.Handler {
	protected := http.NewCrossOriginProtection().Handler(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil || (host != "127.0.0.1" && host != "localhost") {
			http.Error(w, "Local access only", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; object-src 'none'; base-uri 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		protected.ServeHTTP(w, r)
	})
}
