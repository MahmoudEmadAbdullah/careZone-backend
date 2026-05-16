package main

import (
	"careZone-backend/internal/cores/user"
	"careZone-backend/internal/infrastructure/database"
	"context"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {

	// load .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("error loading env :", err)
	}

	// app port
	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	// mongo uri
	mongoURI := os.Getenv("MONGODB_URI")

	if mongoURI == "" {
		log.Fatal("MONGODB_URI is required")
	}

	// root context
	ctx := context.Background()

	// connect mongodb
	db, client, err := database.Connect(ctx, mongoURI)

	if err != nil {
		log.Fatal("mongo connection failed :", err)
	}

	// close mongo on shutdown
	defer func() {
		if err := client.Disconnect(ctx); err != nil {
			log.Println("mongo disconnect error :", err)
		}
	}()

	// router
	mux := http.NewServeMux()

	// user service
	userService := user.NewService(db)

	// user handler
	userHandler := user.NewHandler(userService)

	// register routes
	userHandler.Routes(mux)

	log.Println("server is running on port :", port)

	// start server
	err = http.ListenAndServe(":"+port, mux)

	if err != nil {
		log.Fatal("server start failed :", err)
	}
}
