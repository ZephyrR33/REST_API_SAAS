package main

import (
	"log"
	"net/http"

	"github.com/ZephyrR33/REST_API_SAAS/internal/database"
	"github.com/ZephyrR33/REST_API_SAAS/internal/server"
)

func main() {
	db := database.NewPostgres()
	defer db.Close()
	userRepo := database.NewUserRepository(db)
	authHandler := &server.AuthHandler{
		UserRepo: userRepo,
	}

	router := server.NewRouter(authHandler)

	log.Println("server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
