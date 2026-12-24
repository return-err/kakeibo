package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/return-err/kakeibo/internal/ledger/api"
	"github.com/return-err/kakeibo/internal/ledger/app"
	"github.com/return-err/kakeibo/internal/ledger/infra/postgres"
)

func main() {
	db, err := postgres.Open()
	if err != nil {
		log.Fatalln(err)
	}
	defer db.Close()

	if err := postgres.Migrate(context.Background(), db); err != nil {
		log.Fatalln(err)
	}

	entryRepo := postgres.NewEntryRepository(db)
	accountRepo := postgres.NewAccountRepository(db)

	preset := os.Getenv("ACCOUNT_PRESET")
	if preset == "" {
		preset = "simple"
	}
	if err := app.InitAccounts(context.Background(), accountRepo, preset); err != nil {
		log.Fatalln(err)
	}

	entryReader := postgres.NewEntryReader(db)
	entryService := app.NewEntryService(entryRepo, accountRepo, entryReader)
	entryAPI := api.NewHandler(entryService)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", entryAPI.Routes()))
}
