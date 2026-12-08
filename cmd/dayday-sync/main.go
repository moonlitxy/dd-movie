package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/moonlitxy/dd-movie/internal/syncserver"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8787", "listen address")
	data := flag.String("data", "dayday-sync.json", "progress store file")
	dbPath := flag.String("db", "", "SQLite database instead of the JSON file")
	token := flag.String("token", "", "optional X-Sync-Token")
	usersPath := flag.String("users", "", "JSON map of sync tokens to user IDs")
	flag.Parse()

	var store syncserver.ProgressStore
	if *dbPath != "" {
		db, err := syncserver.OpenSQLite(context.Background(), *dbPath)
		if err != nil {
			log.Fatal(err)
		}
		defer db.Close()
		store = db
	} else {
		fileStore, err := syncserver.Open(*data)
		if err != nil {
			log.Fatal(err)
		}
		store = fileStore
	}
	var handler http.Handler
	if *usersPath != "" {
		raw, err := os.ReadFile(*usersPath)
		if err != nil {
			log.Fatal(err)
		}
		users := make(map[string]string)
		if err := json.Unmarshal(raw, &users); err != nil {
			log.Fatal(err)
		}
		handler = syncserver.HandlerWithAuth(store, users)
	} else {
		handler = syncserver.Handler(store, *token)
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("DayDay sync listening on %s", *addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
