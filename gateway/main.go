package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func main() {
	backend, err := url.Parse("http://127.0.0.1:8080")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/api/", httputil.NewSingleHostReverseProxy(backend))
	mux.Handle("/", http.FileServer(http.Dir("./frontend")))

	log.Println("frontend on :5173")
	log.Fatal(http.ListenAndServe(":5173", mux))
}
