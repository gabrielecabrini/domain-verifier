package main

import (
	"context"
	"domain-verifier/db"
	"domain-verifier/handlers"
	"domain-verifier/middleware"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

func main() {
	ctx := context.Background()
	pool := db.NewDB(ctx)
	defer pool.Close()
	repo := db.NewRepository(pool)

	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(chimw.RealIP)
	r.Use(middleware.ResponseWrapper)
	h := handlers.NewDomainHandler(repo)

	r.Post("/domains", h.CreateDomain)
	r.Get("/domains", h.GetDomains)
	r.Post("/domains/check", h.CheckDomain)
	r.Delete("/domains", h.DeleteDomain)

	err := http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
