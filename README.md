# Brand Protection Monitor

A full-stack PoC web application that monitors the Let's Encrypt Sycamore
Certificate Transparency log, detects certificates whose domains contain
user-defined brand keywords, and displays results on a live dashboard.

![Dashboard Screenshot](screenshot.png)

## Technology Stack

| Layer | Technology |
|---|---|
| Backend | Go 1.21 |
| Database | PostgreSQL 16 |
| Frontend | React 18 + TypeScript + Vite |
| Styling | Tailwind CSS 3 |
| API | REST (JSON over HTTP) |

---

## Setup & Running Instructions

### Prerequisites

- [Go 1.21+](https://go.dev/dl/)
- [Node.js 18+](https://nodejs.org/) (for the frontend)
- [Docker + Docker Compose](https://docs.docker.com/get-docker/) (for PostgreSQL)

### 1 — Start PostgreSQL

```bash
docker-compose up -d
```

This starts a PostgreSQL 16 container on port `5432`.  
Credentials: `brand_monitor / brand_monitor_pass`, database `brand_monitor`.

### 2 — Run the Go backend

```bash
cd backend
go mod tidy          # downloads github.com/lib/pq
go run .
```

The server starts on **http://localhost:8080**.  
Database schema is applied automatically on first run.  
The CT monitor fires immediately and then every 60 seconds.

Optional environment variables:

| Variable | Default |
|---|---|
| `DATABASE_URL` | `postgres://brand_monitor:brand_monitor_pass@localhost:5432/brand_monitor?sslmode=disable` |
| `PORT` | `8080` |
| `CT_LOG_URL` | `https://log.sycamore.ct.letsencrypt.org/2026h1/ct/v1` |

### 3 — Run the React frontend

```bash
cd frontend
npm install
npm run dev
```

Open **http://localhost:5173** in your browser.

---

## Implemented Features

- **CT Log Monitoring** — fetches the latest 100 entries from the Let's Encrypt
  Sycamore log (`get-sth` + `get-entries`) every 60 seconds.
- **Certificate Parsing** — decodes both `x509_entry` and `precert_entry` log
  entries following RFC 6962 binary format; extracts CN, SANs, issuer, and
  validity dates using the standard `crypto/x509` package.
- **Keyword Management** — add / remove keywords via the UI; persisted in
  PostgreSQL; immediately effective on the next monitoring cycle.
- **Certificate Matching** — case-insensitive substring match against CN and all
  SAN DNS names.
- **Monitoring Dashboard** — live table of matched certificates (domain, keyword,
  issuer, expiry, detection time) with red highlight; auto-refreshes every 10 s.
- **Status Bar** — shows monitor state (active / processing), certs processed in
  the last cycle, total matches, last run timestamp, and a manual scan trigger.
- **CSV Export** — backend endpoint `GET /api/export/csv` streams all stored
  matches as a downloadable CSV; frontend "Export CSV" button opens it directly.

---

## REST API

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/keywords` | List all keywords |
| `POST` | `/api/keywords` | Add keyword `{"keyword":"..."}` |
| `DELETE` | `/api/keywords/{id}` | Remove keyword |
| `GET` | `/api/certificates` | List matched certificates (latest 500) |
| `GET` | `/api/status` | Monitor status & metrics |
| `POST` | `/api/monitor/trigger` | Trigger an immediate scan |
| `GET` | `/api/export/csv` | Download all matches as CSV |

---

## Database Schema

```sql
-- Keywords to monitor
keywords (
  id SERIAL PRIMARY KEY,
  keyword TEXT NOT NULL UNIQUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
)

-- Certificates whose CN or SAN matched a keyword
matched_certificates (
  id SERIAL PRIMARY KEY,
  domain TEXT NOT NULL,          -- certificate CN
  issuer TEXT NOT NULL,          -- issuer CN
  not_before TIMESTAMPTZ NOT NULL,
  not_after  TIMESTAMPTZ NOT NULL,
  matched_keyword TEXT NOT NULL,
  san_domains TEXT[] NOT NULL,   -- all DNS SANs
  log_index BIGINT NOT NULL UNIQUE, -- deduplicated by log position
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
)

-- Singleton row tracking monitor state
monitor_state (
  id INT PRIMARY KEY DEFAULT 1,
  last_tree_size BIGINT NOT NULL DEFAULT 0,
  last_run_at TIMESTAMPTZ,
  certs_processed_last_cycle INT NOT NULL DEFAULT 0
)
```

---

## Design Decisions & Ambiguities

**CT Log batching strategy** — The spec says "retrieve a fixed, recent batch
(e.g., last 100 entries) periodically." I always fetch `[tree_size - 100,
tree_size - 1]`, so each cycle targets the most recent entries regardless of
what was processed before. `ON CONFLICT (log_index) DO NOTHING` prevents
duplicate rows if the same entry appears in two consecutive cycles.

**Precertificate handling** — Modern CAs often submit a *precertificate* to the
CT log before issuing the final cert. For `precert_entry` log entries the leaf
binary contains a TBSCertificate (no full cert), but the `extra_data` field
contains the full pre-certificate DER. Go's `crypto/x509.ParseCertificate`
tolerates the CT poison critical extension (OID 1.3.6.1.4.1.11129.2.4.3) by
placing it in `UnhandledCriticalExtensions` rather than returning an error, so
the same parser works for both entry types.

**First keyword match per cert** — When multiple keywords match the same
certificate in one cycle, only the first is stored. The unique index is on
`log_index`, so the same cert cannot be re-stored in a later cycle with a
different keyword. For production, the schema could use `UNIQUE(log_index,
matched_keyword)` to capture all matches.

**No external CT library** — Parsing is done with standard library
(`encoding/binary`, `crypto/x509`) to keep the dependency tree minimal
(`github.com/lib/pq` is the only runtime dependency). The RFC 6962 binary
format is simple enough to handle directly.

**No authentication** — The PoC exposes the API without auth; a production
version would require at least API-key or session-based auth.

---

## Limitations & Known Bugs

- **Single keyword match per cert** — only the first matching keyword is
  recorded (see design decisions above).
- **No pagination** — `/api/certificates` caps at 500 rows; the frontend shows
  all of them in a single table.
- **60-second polling interval** — hard-coded in `main.go`; should be an env
  var for production use.
- **No persistent monitor-state recovery after restart** — the `last_tree_size`
  is preserved in the DB but the current code always fetches the last 100
  entries regardless, so "catch-up" on missed entries during downtime is not
  implemented.
- **Rate limiting** — no retry/back-off logic if the CT log returns 429 or
  transient errors.
