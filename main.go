package main

import (
	"log"
	"net/http"

	"go-app/internal/api"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	app := api.NewApp()
	defer app.Close()

	addr := ":8080"
	log.Printf("API server is running on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, app.Handler()))
}
