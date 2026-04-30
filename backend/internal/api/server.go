package api

import (
	"net/http"
	"strings"

	"brand-protection-monitor/internal/ct"
	"brand-protection-monitor/internal/db"
)

// NewServer builds and returns the application HTTP handler with CORS support.
func NewServer(store *db.Store, monitor *ct.Monitor) http.Handler {
	h := newHandler(store, monitor)
	mux := http.NewServeMux()

	// Keywords collection
	mux.HandleFunc("/api/keywords", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.listKeywords(w, r)
		case http.MethodPost:
			h.addKeyword(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	// Individual keyword (DELETE /api/keywords/{id})
	mux.HandleFunc("/api/keywords/", func(w http.ResponseWriter, r *http.Request) {
		// Reject bare /api/keywords/ (no ID)
		if strings.TrimSuffix(r.URL.Path, "/") == "/api/keywords" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Method == http.MethodDelete {
			h.deleteKeyword(w, r)
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/certificates", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.listCertificates(w, r)
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.getStatus(w, r)
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/monitor/trigger", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			h.triggerMonitor(w, r)
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/export/csv", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.exportCSV(w, r)
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	return corsMiddleware(mux)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
