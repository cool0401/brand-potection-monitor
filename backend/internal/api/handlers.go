package api

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"brand-protection-monitor/internal/ct"
	"brand-protection-monitor/internal/db"
	"brand-protection-monitor/internal/models"
)

type handler struct {
	store   *db.Store
	monitor *ct.Monitor
}

func newHandler(store *db.Store, monitor *ct.Monitor) *handler {
	return &handler{store: store, monitor: monitor}
}

func (h *handler) writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (h *handler) writeError(w http.ResponseWriter, status int, msg string) {
	h.writeJSON(w, status, map[string]string{"error": msg})
}

// GET /api/keywords
func (h *handler) listKeywords(w http.ResponseWriter, r *http.Request) {
	keywords, err := h.store.GetKeywords()
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "failed to list keywords")
		return
	}
	if keywords == nil {
		keywords = []models.Keyword{}
	}
	h.writeJSON(w, http.StatusOK, keywords)
}

// POST /api/keywords
func (h *handler) addKeyword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Keyword string `json:"keyword"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	keyword := strings.TrimSpace(body.Keyword)
	if keyword == "" {
		h.writeError(w, http.StatusBadRequest, "keyword cannot be empty")
		return
	}

	k, err := h.store.AddKeyword(keyword)
	if err != nil {
		if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "duplicate") {
			h.writeError(w, http.StatusConflict, "keyword already exists")
			return
		}
		h.writeError(w, http.StatusInternalServerError, "failed to add keyword")
		return
	}
	h.writeJSON(w, http.StatusCreated, k)
}

// DELETE /api/keywords/{id}
func (h *handler) deleteKeyword(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/keywords/")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		h.writeError(w, http.StatusBadRequest, "invalid keyword ID")
		return
	}
	if err := h.store.DeleteKeyword(id); err != nil {
		if err.Error() == "keyword not found" {
			h.writeError(w, http.StatusNotFound, "keyword not found")
			return
		}
		h.writeError(w, http.StatusInternalServerError, "failed to delete keyword")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/certificates
func (h *handler) listCertificates(w http.ResponseWriter, r *http.Request) {
	certs, err := h.store.GetMatchedCertificates()
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "failed to list certificates")
		return
	}
	if certs == nil {
		certs = []models.MatchedCertificate{}
	}
	h.writeJSON(w, http.StatusOK, certs)
}

// GET /api/status
func (h *handler) getStatus(w http.ResponseWriter, r *http.Request) {
	_, lastRunAt, certsProcessed, err := h.store.GetMonitorState()
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "failed to read monitor state")
		return
	}
	totalMatched, err := h.store.GetTotalMatched()
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "failed to count matches")
		return
	}
	h.writeJSON(w, http.StatusOK, models.MonitorStatus{
		IsRunning:          h.monitor.IsRunning(),
		LastRunAt:          lastRunAt,
		CertsProcessedLast: certsProcessed,
		TotalMatched:       totalMatched,
	})
}

// POST /api/monitor/trigger
func (h *handler) triggerMonitor(w http.ResponseWriter, r *http.Request) {
	h.monitor.TriggerNow()
	h.writeJSON(w, http.StatusOK, map[string]string{"message": "scan triggered"})
}

// GET /api/export/csv
func (h *handler) exportCSV(w http.ResponseWriter, r *http.Request) {
	certs, err := h.store.GetAllMatchedForExport()
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "failed to export data")
		return
	}

	filename := fmt.Sprintf("matched-certs-%s.csv", time.Now().Format("2006-01-02"))
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"ID", "Domain", "Issuer", "Not Before", "Not After", "Matched Keyword", "SAN Domains", "Log Index", "Detected At"})
	for _, c := range certs {
		_ = cw.Write([]string{
			strconv.Itoa(c.ID),
			c.Domain,
			c.Issuer,
			c.NotBefore.Format(time.RFC3339),
			c.NotAfter.Format(time.RFC3339),
			c.MatchedKeyword,
			strings.Join(c.SANDomains, "; "),
			strconv.FormatInt(c.LogIndex, 10),
			c.CreatedAt.Format(time.RFC3339),
		})
	}
	cw.Flush()
}
