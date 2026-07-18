package http

import (
	"net/http"

	"backend-challenge/internal/middleware"
)

func NewRouter(userHandler *UserHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("POST /api/v1/users/register", userHandler.RegisterUser)
	mux.HandleFunc("POST /api/v1/users/login", userHandler.LoginUser)

	mux.Handle("GET /api/v1/users", middleware.JWTAuthMiddleware(http.HandlerFunc(userHandler.ListUsers)))
	mux.Handle("GET /api/v1/users/{id}", middleware.JWTAuthMiddleware(http.HandlerFunc(userHandler.GetUser)))

	mux.Handle("PATCH /api/v1/users/{id}", middleware.JWTAuthMiddleware(http.HandlerFunc(userHandler.UpdateUser)))
	mux.Handle("DELETE /api/v1/users/{id}", middleware.JWTAuthMiddleware(http.HandlerFunc(userHandler.DeleteUser)))

	return mux
}
