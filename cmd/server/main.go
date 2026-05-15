package main

import (
	"careZone-backend/internal/cores/user"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	// load env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("error loading env :", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// router
	mux := http.NewServeMux()

	// temporary service
	userService := &user.Service{}

	// handler
	userHandler := user.NewHandler(userService)

	// register routes
	userHandler.Routes(mux)

	log.Println("server is running on port :", port)

	err = http.ListenAndServe(":"+port, mux)

	if err != nil {
		log.Fatal("server start failed :", err)
	}
}
