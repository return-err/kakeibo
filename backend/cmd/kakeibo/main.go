package main

import (
	"log"
	"net/http"

	"github.com/return-err/kakeibo/internal/handler"
	"github.com/return-err/kakeibo/internal/service"
	"github.com/return-err/kakeibo/internal/store"
	_ "modernc.org/sqlite"
)

func main() {
	db, err := store.InitSQL()
	if err != nil {
		log.Fatalln(err)
	}
	defer db.Close()

	store := store.NewStore(db)
	expenseService := service.NewExpenseService(store)
	h := handler.NewHandler(expenseService)

	mux := handler.InitRouter(h)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
