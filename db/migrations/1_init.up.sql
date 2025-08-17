CREATE TABLE domains
(
    domain          TEXT PRIMARY KEY,
    token           TEXT      NOT NULL,
    status          TEXT      NOT NULL,
    created_at      TIMESTAMP NOT NULL,
    last_checked_at TIMESTAMP
);