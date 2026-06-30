package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

func main() {
	log.Print("Prepare database...")
	db, err := connect()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := waitForDB(db); err != nil {
		log.Fatal(err)
	}
	if err := prepareSchema(db); err != nil {
		log.Fatal(err)
	}
	if err := seedIfEmpty(db); err != nil {
		log.Fatal(err)
	}

	r := mux.NewRouter()
	r.HandleFunc("/api/health", healthHandler).Methods("GET")
	r.HandleFunc("/api/categories", categoriesHandler(db)).Methods("GET")
	r.HandleFunc("/api/guides", listGuidesHandler(db)).Methods("GET")
	r.HandleFunc("/api/guides/{slug}", getGuideHandler(db)).Methods("GET")

	log.Print("Listening on :8000")
	log.Fatal(http.ListenAndServe(":8000", handlers.LoggingHandler(os.Stdout, r)))
}
