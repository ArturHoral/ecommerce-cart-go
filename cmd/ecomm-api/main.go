package main

import (
	"log"

	"github.com/ArturHoral/ecommerce-cart/db"
)

func main() {
	db, err := db.NewDatabase()
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	defer db.Close()
	log.Println("Connected to database")

	// st := store.NewMySQLStorer(db.Get())

}
