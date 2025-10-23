package main

import (
	"log"

	"github.com/ArturHoral/ecommerce-cart/db"
	"github.com/ArturHoral/ecommerce-cart/ecomm-api/handler"
	"github.com/ArturHoral/ecommerce-cart/ecomm-api/server"
	"github.com/ArturHoral/ecommerce-cart/ecomm-api/storer"
	"github.com/ianschenck/envflag"
)

const minSecretKeyLength = 32

func main() {
	var secretKey = envflag.String("SECRET_KEY", "01234567890123456789012345678901", "secret key for JWT signing")
	if len(*secretKey) < minSecretKeyLength {
		log.Fatalf("SECRET_KEY must be at least %d characters", minSecretKeyLength)
	}

	db, err := db.NewDatabase()
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	defer db.Close()
	log.Println("Connected to database")

	st := storer.NewMySqlStorer(db.Get())
	srv := server.NewServer(st)
	hdl := handler.NewHandler(srv, *secretKey)
	handler.RegisterRoutes(hdl)
	handler.Start(":8080")
}
