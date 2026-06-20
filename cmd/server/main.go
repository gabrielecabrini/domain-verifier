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
	"github.com/go-co-op/gocron/v2"
)

func main() {
	ctx := context.Background()
	pool := db.NewDB(ctx)
	defer pool.Close()
	repo := db.NewRepository(pool)

	s, _ := gocron.NewScheduler()
	s.NewJob(gocron.CronJob("0 * * * *", false), gocron.NewTask(func() {
		domains, err := repo.FindAll(ctx)
		if err != nil {
			log.Println(err)
		}
		for _, domain := range domains {
			domain.Check()
			err = repo.UpdateDomain(ctx, domain)
			if err != nil {
				log.Println(err)
			}
		}
		log.Printf("updated %d domains", len(domains))
	}))
	s.Start()

	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(chimw.RealIP)

	h := handlers.NewDomainHandler(repo)
	r.Get("/health", h.Health)

	r.Group(func(r chi.Router) {
		r.Use(middleware.ResponseWrapper)
		r.Post("/domains", h.CreateDomain)
		r.Get("/domains", h.GetDomains)
		r.Post("/domains/check", h.CheckDomain)
		r.Delete("/domains", h.DeleteDomain)
	})

	err := http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
