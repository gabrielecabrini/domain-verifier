package db

import (
	"context"
	"database/sql"
	"domain-verifier/verifier"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Insert(ctx context.Context, d *verifier.DomainInfo) error {
	_, err := r.pool.Exec(ctx,
		"INSERT INTO domains (domain, token, status, created_at) VALUES ($1, $2, $3, $4)",
		d.Domain, d.Token, d.Status, d.CreatedAt,
	)
	return err
}

func (r *Repository) FindAll(ctx context.Context) ([]verifier.DomainInfo, error) {
	rows, _ := r.pool.Query(ctx, "SELECT * FROM domains")
	defer rows.Close()
	var domains []verifier.DomainInfo
	for rows.Next() {
		var domain verifier.DomainInfo
		rows.Scan(&domain.Domain, &domain.Token, &domain.Status, &domain.CreatedAt, &domain.LastCheckedAt)
		domains = append(domains, domain)
	}
	return domains, rows.Err()
}

func (r *Repository) FindByDomain(ctx context.Context, domain string) (*verifier.DomainInfo, error) {
	row := r.pool.QueryRow(ctx,
		"SELECT domain, token, status, created_at, last_checked_at FROM domains WHERE domain = $1", domain,
	)
	var d verifier.DomainInfo
	err := row.Scan(&d.Domain, &d.Token, &d.Status, &d.CreatedAt, &d.LastCheckedAt)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *Repository) UpdateDomain(ctx context.Context, d verifier.DomainInfo) error {
	cmdTag, err := r.pool.Exec(ctx,
		`UPDATE domains 
		 SET status = $1, last_checked_at = $2
		 WHERE domain = $3`,
		d.Status, d.LastCheckedAt, d.Domain,
	)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *Repository) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

func (r *Repository) DeleteDomain(ctx context.Context, d verifier.DomainInfo) error {
	cmdTag, err := r.pool.Exec(ctx,
		`DELETE FROM domains WHERE domain = $1`, d.Domain,
	)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return sql.ErrNoRows
	}
	return nil
}
