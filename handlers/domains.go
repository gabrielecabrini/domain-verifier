package handlers

import (
	"domain-verifier/db"
	"domain-verifier/verifier"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
)

type DomainHandler struct {
	Repo *db.Repository
}

func NewDomainHandler(repo *db.Repository) *DomainHandler {
	return &DomainHandler{Repo: repo}
}

func (h *DomainHandler) CreateDomain(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Domain string `json:"domain"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	domainInfo := verifier.NewDomainInfo(input.Domain)
	if err := h.Repo.Insert(r.Context(), &domainInfo); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				http.Error(w, "domain already exists", http.StatusConflict)
				return
			}
		}
		http.Error(w, "failed to insert", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(domainInfo); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

func (h *DomainHandler) GetDomains(w http.ResponseWriter, r *http.Request) {
	domains, _ := h.Repo.FindAll(r.Context())
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(domains); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

func (h *DomainHandler) CheckDomain(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Domain string `json:"domain"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	domainInfo, _ := h.Repo.FindByDomain(r.Context(), input.Domain)
	if domainInfo == nil {
		http.Error(w, "domain not found", http.StatusNotFound)
		return
	}

	domainInfo.Check()
	err := h.Repo.UpdateDomain(r.Context(), *domainInfo)
	if err != nil {
		http.Error(w, "failed to update domain: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if err := json.NewEncoder(w).Encode(domainInfo); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}

}

func (h *DomainHandler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := h.Repo.Ping(r.Context()); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{"status": "unavailable"})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *DomainHandler) DeleteDomain(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Domain string `json:"domain"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	domainInfo, err := h.Repo.FindByDomain(r.Context(), input.Domain)
	if err != nil {
		http.Error(w, "failed to query domain: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if domainInfo == nil {
		http.Error(w, "domain not found", http.StatusNotFound)
		return
	}

	if err := h.Repo.DeleteDomain(r.Context(), *domainInfo); err != nil {
		http.Error(w, "failed to delete domain: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
