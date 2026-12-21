package main

import (
	"log"
	"net/http"

	"github.com/return-err/kakeibo/internal/ledger/api"
	"github.com/return-err/kakeibo/internal/ledger/app"
	"github.com/return-err/kakeibo/internal/ledger/infra/postgres"
	"github.com/return-err/kakeibo/internal/router"
	"github.com/return-err/kakeibo/internal/store"
)

func main() {
	db, err := store.InitSQL()
	if err != nil {
		log.Fatalln(err)
	}
	defer db.Close()

	entryRepo := postgres.NewEntryRepository(db)
	entryReader := postgres.NewEntryReader(db)
	entryService := app.NewEntryService(entryRepo, entryReader)
	entryAPI := api.NewHandler(entryService)

	mux := router.InitRouter(entryAPI)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
