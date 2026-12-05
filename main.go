package main

import (
	"log"
	"net/http"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := initSQL()
	if err != nil {
		log.Fatalln(err)
	}
	defer db.Close()

	s := NewStore(db)
	h := NewHandler(s)

	mux := initRouter(h)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
