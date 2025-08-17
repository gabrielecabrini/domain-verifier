package verifier

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

type Status string

const (
	StatusPending  Status = "pending"
	StatusVerified Status = "verified"
	StatusFailed   Status = "failed"
)

type DomainInfo struct {
	Domain        string     `json:"domain"`
	Token         string     `json:"token"`
	Status        Status     `json:"status"`
	CreatedAt     time.Time  `json:"createdAt"`
	LastCheckedAt *time.Time `json:"lastCheckedAt,omitempty"`
}

func NewDomainInfo(domain string) DomainInfo {
	return DomainInfo{
		Domain:        domain,
		Token:         generateToken(16),
		Status:        StatusPending,
		CreatedAt:     time.Now(),
		LastCheckedAt: nil,
	}
}

func generateToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return "domainverifier-" + hex.EncodeToString(b)
}
