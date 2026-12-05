package main

import (
	"log"
	"net/http"

	"github.com/return-err/kakeibo/internal/handler"
	"github.com/return-err/kakeibo/internal/store"
	_ "modernc.org/sqlite"
)

func main() {
	db, err := store.InitSQL()
	if err != nil {
		log.Fatalln(err)
	}
	defer db.Close()

	s := store.NewStore(db)
	h := handler.NewHandler(s)

	mux := handler.InitRouter(h)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
