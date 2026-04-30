package ct

import (
	"context"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"brand-protection-monitor/internal/db"
	"brand-protection-monitor/internal/models"
)

type Monitor struct {
	logURL    string
	store     *db.Store
	running   atomic.Bool
	client    *http.Client
}

func NewMonitor(logURL string, store *db.Store) *Monitor {
	return &Monitor{
		logURL: strings.TrimRight(logURL, "/"),
		store:  store,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (m *Monitor) Start(ctx context.Context, interval time.Duration) {
	log.Printf("CT monitor started, polling every %v", interval)
	m.run()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.run()
		}
	}
}

// TriggerNow fires a single monitoring cycle in the background.
func (m *Monitor) TriggerNow() {
	go m.run()
}

// IsRunning reports whether a cycle is currently active.
func (m *Monitor) IsRunning() bool {
	return m.running.Load()
}

func (m *Monitor) run() {
	if !m.running.CompareAndSwap(false, true) {
		log.Println("monitor: cycle already in progress, skipping")
		return
	}
	defer m.running.Store(false)

	log.Println("monitor: starting cycle")

	sth, err := m.getSTH()
	if err != nil {
		log.Printf("monitor: get-sth error: %v", err)
		return
	}
	if sth.TreeSize == 0 {
		log.Println("monitor: log is empty")
		return
	}

	const batchSize = 100
	end := sth.TreeSize - 1
	start := end - int64(batchSize) + 1
	if start < 0 {
		start = 0
	}

	entries, err := m.getEntries(start, end)
	if err != nil {
		log.Printf("monitor: get-entries error: %v", err)
		return
	}

	keywords, err := m.store.GetKeywords()
	if err != nil {
		log.Printf("monitor: loading keywords: %v", err)
		return
	}

	processed := 0
	for i, entry := range entries {
		logIndex := start + int64(i)
		cert, err := parseEntry(entry)
		if err != nil {
			// Parsing failures are expected for some entry types; log at debug level.
			log.Printf("monitor: parse entry %d: %v", logIndex, err)
			continue
		}
		processed++

		for _, kw := range keywords {
			if matchesCert(cert, kw.Keyword) {
				sans := cert.DNSNames
				if sans == nil {
					sans = []string{}
				}
				mc := &models.MatchedCertificate{
					Domain:         cert.Subject.CommonName,
					Issuer:         cert.Issuer.CommonName,
					NotBefore:      cert.NotBefore,
					NotAfter:       cert.NotAfter,
					MatchedKeyword: kw.Keyword,
					SANDomains:     sans,
					LogIndex:       logIndex,
				}
				if err := m.store.SaveMatchedCertificate(mc); err != nil {
					log.Printf("monitor: save match: %v", err)
				} else {
					log.Printf("monitor: match — domain=%q keyword=%q index=%d",
						cert.Subject.CommonName, kw.Keyword, logIndex)
				}
				break // record first matching keyword only
			}
		}
	}

	if err := m.store.UpdateMonitorState(sth.TreeSize, processed); err != nil {
		log.Printf("monitor: update state: %v", err)
	}
	log.Printf("monitor: cycle done — processed=%d entries=%d", processed, len(entries))
}

// ---- CT log HTTP helpers ----

type sthResponse struct {
	TreeSize int64 `json:"tree_size"`
}

func (m *Monitor) getSTH() (*sthResponse, error) {
	resp, err := m.client.Get(m.logURL + "/get-sth")
	if err != nil {
		return nil, fmt.Errorf("HTTP: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	var sth sthResponse
	if err := json.Unmarshal(body, &sth); err != nil {
		return nil, fmt.Errorf("parse STH: %w", err)
	}
	return &sth, nil
}

type logEntry struct {
	LeafInput string `json:"leaf_input"`
	ExtraData string `json:"extra_data"`
}

type entriesResponse struct {
	Entries []logEntry `json:"entries"`
}

func (m *Monitor) getEntries(start, end int64) ([]logEntry, error) {
	var all []logEntry
	cur := start
	for cur <= end {
		url := fmt.Sprintf("%s/get-entries?start=%d&end=%d", m.logURL, cur, end)
		resp, err := m.client.Get(url)
		if err != nil {
			return nil, fmt.Errorf("HTTP: %w", err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("read body: %w", err)
		}
		var result entriesResponse
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, fmt.Errorf("parse entries: %w", err)
		}
		if len(result.Entries) == 0 {
			break
		}
		all = append(all, result.Entries...)
		cur += int64(len(result.Entries))
	}
	return all, nil
}

// ---- Entry parsing (RFC 6962 §3.4) ----

func parseEntry(e logEntry) (*x509.Certificate, error) {
	leafBytes, err := base64.StdEncoding.DecodeString(e.LeafInput)
	if err != nil {
		return nil, fmt.Errorf("decode leaf_input: %w", err)
	}
	extraBytes, _ := base64.StdEncoding.DecodeString(e.ExtraData)
	return parseLeafAndExtra(leafBytes, extraBytes)
}

// parseLeafAndExtra decodes a MerkleTreeLeaf binary blob (RFC 6962 §3.4) and
// returns the embedded X.509 certificate.
//
// Binary layout of leaf_input:
//
//	byte 0      Version         (must be 0)
//	byte 1      MerkleLeafType  (0 = timestamped_entry)
//	bytes 2-9   timestamp       uint64 big-endian (ms since epoch)
//	bytes 10-11 entry_type      uint16 big-endian (0=x509, 1=precert)
//
// For x509_entry:
//
//	bytes 12-14 cert_len  uint24 big-endian
//	bytes 15+   DER certificate
//
// For precert_entry, the actual certificate is in extra_data:
//
//	bytes 0-2   precert_len  uint24 big-endian
//	bytes 3+    DER pre-certificate (includes poison extension)
func parseLeafAndExtra(leaf, extra []byte) (*x509.Certificate, error) {
	if len(leaf) < 12 {
		return nil, fmt.Errorf("leaf too short (%d bytes)", len(leaf))
	}

	entryType := binary.BigEndian.Uint16(leaf[10:12])

	var certDER []byte
	switch entryType {
	case 0: // x509_entry
		if len(leaf) < 15 {
			return nil, fmt.Errorf("x509 leaf too short")
		}
		certLen := int(leaf[12])<<16 | int(leaf[13])<<8 | int(leaf[14])
		if len(leaf) < 15+certLen {
			return nil, fmt.Errorf("x509 cert truncated (need %d, have %d)", 15+certLen, len(leaf))
		}
		certDER = leaf[15 : 15+certLen]

	case 1: // precert_entry — full certificate is the first item in extra_data
		if len(extra) < 3 {
			return nil, fmt.Errorf("precert extra_data too short")
		}
		certLen := int(extra[0])<<16 | int(extra[1])<<8 | int(extra[2])
		if len(extra) < 3+certLen {
			return nil, fmt.Errorf("precert cert truncated (need %d, have %d)", 3+certLen, len(extra))
		}
		certDER = extra[3 : 3+certLen]

	default:
		return nil, fmt.Errorf("unknown entry_type %d", entryType)
	}

	// crypto/x509 tolerates unknown critical extensions (e.g. the CT poison
	// extension in precerts) by populating UnhandledCriticalExtensions rather
	// than returning an error, so this works for both entry types.
	return x509.ParseCertificate(certDER)
}

func matchesCert(cert *x509.Certificate, keyword string) bool {
	kw := strings.ToLower(keyword)
	if strings.Contains(strings.ToLower(cert.Subject.CommonName), kw) {
		return true
	}
	for _, san := range cert.DNSNames {
		if strings.Contains(strings.ToLower(san), kw) {
			return true
		}
	}
	return false
}
