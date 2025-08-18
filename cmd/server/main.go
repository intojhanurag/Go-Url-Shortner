package main

import (
    "log"
    "net/http"
	"url-shortner/internal/db"
    "url-shortner/internal/handlers"

	"url-shortner/internal/repository"
    "url-shortner/internal/service"
    "url-shortner/internal/handlers"
)

func main() {
    database, err := db.Connect()
    if err != nil {
        log.Fatal("Failed to connect to DB:", err)
    }
    handlers.InitDB(database)

   	urlRepo := &repository.URLRepository{DB: database}
    urlService := &service.URLService{Repo: urlRepo}
    handlers.SetURLService(urlService) // You will add this function

    log.Println("Server running on :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}