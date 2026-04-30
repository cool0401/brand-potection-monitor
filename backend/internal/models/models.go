package models

import "time"

type Keyword struct {
	ID        int       `json:"id"`
	Keyword   string    `json:"keyword"`
	CreatedAt time.Time `json:"created_at"`
}

type MatchedCertificate struct {
	ID             int       `json:"id"`
	Domain         string    `json:"domain"`
	Issuer         string    `json:"issuer"`
	NotBefore      time.Time `json:"not_before"`
	NotAfter       time.Time `json:"not_after"`
	MatchedKeyword string    `json:"matched_keyword"`
	SANDomains     []string  `json:"san_domains"`
	LogIndex       int64     `json:"log_index"`
	CreatedAt      time.Time `json:"created_at"`
}

type MonitorStatus struct {
	IsRunning          bool       `json:"is_running"`
	LastRunAt          *time.Time `json:"last_run_at"`
	CertsProcessedLast int        `json:"certs_processed_last_cycle"`
	TotalMatched       int        `json:"total_matched"`
}
