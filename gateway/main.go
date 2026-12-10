package main

import (
	"flag"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
)

func main() {
	dir := flag.String("dir", "./frontend", "static files directory")
	backendURL := flag.String("backend", "http://127.0.0.1:8080", "backend base URL")
	flag.Parse()

	abs, err := filepath.Abs(*dir)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(abs, "index.html")); err != nil {
		log.Fatalf("index.html not found in %s", abs)
	}

	backend, err := url.Parse(*backendURL)
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/api/", httputil.NewSingleHostReverseProxy(backend))
	mux.Handle("/", http.FileServer(http.Dir(abs)))

	log.Printf("frontend on :5173, serving %s", abs)
	log.Fatal(http.ListenAndServe(":5173", mux))
}