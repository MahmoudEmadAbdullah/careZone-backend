package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	// load env
	err := godotenv.Load()

	fmt.Println(err)

	if err != nil {
		log.Fatal("error loading env :", err)
	}

	port := os.Getenv("PORT")

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "server is running")
	})

	log.Println("server is running on port :", port)

	err = http.ListenAndServe(":"+port, nil)

	if err != nil {
		log.Fatal("server start failed :", err)
	}
}
