package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "modernc.org/sqlite"
)

func main() {
	// まずデータベースを作成してアクセスできるようにする
	db, err := sql.Open("sqlite", "kakeibo.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	s := NewStore(db)
	if err := s.Init(); err != nil {
		log.Fatal(err)
	}

	h := NewHandler(s)

	// ルーター作成
	mux := http.NewServeMux()
	mux.HandleFunc("POST /expenses", h.CreateExpense)
	mux.HandleFunc("GET /expenses", h.ListExpenses)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
