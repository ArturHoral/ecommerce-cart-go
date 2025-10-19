package main

import (
	"log"

	"github.com/ArturHoral/ecommerce-cart/db"
	"github.com/ArturHoral/ecommerce-cart/ecomm-api/handler"
	"github.com/ArturHoral/ecommerce-cart/ecomm-api/server"
	"github.com/ArturHoral/ecommerce-cart/ecomm-api/storer"
)

func main() {
	db, err := db.NewDatabase()
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	defer db.Close()
	log.Println("Connected to database")

	st := storer.NewMySqlStorer(db.Get())
	srv := server.NewServer(st)
	hdl := handler.NewHandler(srv)
	handler.RegisterRoutes(hdl)
	handler.Start(":8080")
}
