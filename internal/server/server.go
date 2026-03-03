package server

import (
	"fmt"
	"net/http"
)

func NewRouter(authHandler *AuthHandler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("/auth/register", authHandler.Register)
	mux.HandleFunc("/auth/login", authHandler.Login)

	// Применяем AuthMiddleware к защищённым маршрутам
	protected := http.NewServeMux()
	protected.HandleFunc("/protected", func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value("user_id")
		email := r.Context().Value("email")

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(fmt.Sprintf("User ID: %v, Email: %v", userID, email)))
	})

	// Применяем middleware для защиты маршрутов
	mux.Handle("/protected", AuthMiddleware(protected))

	return mux
}
