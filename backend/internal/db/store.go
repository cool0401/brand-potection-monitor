package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"

	"brand-protection-monitor/internal/models"
)

func New(connStr string) (*sql.DB, error) {
	database, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("opening db: %w", err)
	}
	if err := database.Ping(); err != nil {
		return nil, fmt.Errorf("pinging db: %w", err)
	}
	return database, nil
}

func Migrate(database *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS keywords (
			id         SERIAL PRIMARY KEY,
			keyword    TEXT NOT NULL UNIQUE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS matched_certificates (
			id              SERIAL PRIMARY KEY,
			domain          TEXT NOT NULL,
			issuer          TEXT NOT NULL DEFAULT '',
			not_before      TIMESTAMPTZ NOT NULL,
			not_after       TIMESTAMPTZ NOT NULL,
			matched_keyword TEXT NOT NULL,
			san_domains     TEXT[] NOT NULL DEFAULT '{}',
			log_index       BIGINT NOT NULL UNIQUE,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS monitor_state (
			id                        INT PRIMARY KEY DEFAULT 1,
			last_tree_size            BIGINT NOT NULL DEFAULT 0,
			last_run_at               TIMESTAMPTZ,
			certs_processed_last_cycle INT NOT NULL DEFAULT 0
		)`,
		`INSERT INTO monitor_state (id) VALUES (1) ON CONFLICT DO NOTHING`,
	}
	for _, stmt := range stmts {
		if _, err := database.Exec(stmt); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}
	return nil
}

type Store struct {
	db *sql.DB
}

func NewStore(database *sql.DB) *Store {
	return &Store{db: database}
}

func (s *Store) GetKeywords() ([]models.Keyword, error) {
	rows, err := s.db.Query(`SELECT id, keyword, created_at FROM keywords ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keywords []models.Keyword
	for rows.Next() {
		var k models.Keyword
		if err := rows.Scan(&k.ID, &k.Keyword, &k.CreatedAt); err != nil {
			return nil, err
		}
		keywords = append(keywords, k)
	}
	return keywords, rows.Err()
}

func (s *Store) AddKeyword(keyword string) (*models.Keyword, error) {
	var k models.Keyword
	err := s.db.QueryRow(
		`INSERT INTO keywords (keyword) VALUES ($1) RETURNING id, keyword, created_at`,
		keyword,
	).Scan(&k.ID, &k.Keyword, &k.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &k, nil
}

func (s *Store) DeleteKeyword(id int) error {
	result, err := s.db.Exec(`DELETE FROM keywords WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return fmt.Errorf("keyword not found")
	}
	return nil
}

func (s *Store) GetMatchedCertificates() ([]models.MatchedCertificate, error) {
	rows, err := s.db.Query(`
		SELECT id, domain, issuer, not_before, not_after, matched_keyword, san_domains, log_index, created_at
		FROM matched_certificates
		ORDER BY created_at DESC
		LIMIT 500
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var certs []models.MatchedCertificate
	for rows.Next() {
		var c models.MatchedCertificate
		if err := rows.Scan(
			&c.ID, &c.Domain, &c.Issuer, &c.NotBefore, &c.NotAfter,
			&c.MatchedKeyword, scanStringArray(&c.SANDomains), &c.LogIndex, &c.CreatedAt,
		); err != nil {
			return nil, err
		}
		certs = append(certs, c)
	}
	return certs, rows.Err()
}

func (s *Store) SaveMatchedCertificate(c *models.MatchedCertificate) error {
	sans := c.SANDomains
	if sans == nil {
		sans = []string{}
	}
	_, err := s.db.Exec(`
		INSERT INTO matched_certificates
			(domain, issuer, not_before, not_after, matched_keyword, san_domains, log_index)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (log_index) DO NOTHING
	`, c.Domain, c.Issuer, c.NotBefore, c.NotAfter, c.MatchedKeyword, stringArrayParam(sans), c.LogIndex)
	return err
}

func (s *Store) GetAllMatchedForExport() ([]models.MatchedCertificate, error) {
	rows, err := s.db.Query(`
		SELECT id, domain, issuer, not_before, not_after, matched_keyword, san_domains, log_index, created_at
		FROM matched_certificates
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var certs []models.MatchedCertificate
	for rows.Next() {
		var c models.MatchedCertificate
		if err := rows.Scan(
			&c.ID, &c.Domain, &c.Issuer, &c.NotBefore, &c.NotAfter,
			&c.MatchedKeyword, scanStringArray(&c.SANDomains), &c.LogIndex, &c.CreatedAt,
		); err != nil {
			return nil, err
		}
		certs = append(certs, c)
	}
	return certs, rows.Err()
}

func (s *Store) GetMonitorState() (lastTreeSize int64, lastRunAt *time.Time, certsProcessed int, err error) {
	var nullRunAt sql.NullTime
	err = s.db.QueryRow(`
		SELECT last_tree_size, last_run_at, certs_processed_last_cycle
		FROM monitor_state WHERE id = 1
	`).Scan(&lastTreeSize, &nullRunAt, &certsProcessed)
	if nullRunAt.Valid {
		lastRunAt = &nullRunAt.Time
	}
	return
}

func (s *Store) UpdateMonitorState(lastTreeSize int64, certsProcessed int) error {
	_, err := s.db.Exec(`
		UPDATE monitor_state
		SET last_tree_size = $1, last_run_at = NOW(), certs_processed_last_cycle = $2
		WHERE id = 1
	`, lastTreeSize, certsProcessed)
	return err
}

func (s *Store) GetTotalMatched() (int, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM matched_certificates`).Scan(&count)
	return count, err
}
