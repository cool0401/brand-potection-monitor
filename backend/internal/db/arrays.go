package db

import (
	"database/sql/driver"
	"fmt"
	"strings"
)

// stringArrayParam implements driver.Valuer to write a Go []string as a
// PostgreSQL TEXT[] literal, without requiring github.com/lib/pq's pq.Array.
type stringArrayParam []string

func (a stringArrayParam) Value() (driver.Value, error) {
	if a == nil {
		return "{}", nil
	}
	var sb strings.Builder
	sb.WriteByte('{')
	for i, s := range a {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteByte('"')
		sb.WriteString(strings.ReplaceAll(s, `"`, `\"`))
		sb.WriteByte('"')
	}
	sb.WriteByte('}')
	return sb.String(), nil
}

// stringArrayScanner implements sql.Scanner to read a PostgreSQL TEXT[] into
// a Go []string.
type stringArrayScanner struct {
	dest *[]string
}

func scanStringArray(dest *[]string) *stringArrayScanner {
	return &stringArrayScanner{dest: dest}
}

func (s *stringArrayScanner) Scan(src any) error {
	if src == nil {
		*s.dest = []string{}
		return nil
	}
	var raw string
	switch v := src.(type) {
	case string:
		raw = v
	case []byte:
		raw = string(v)
	default:
		return fmt.Errorf("unsupported type for TEXT[] scan: %T", src)
	}

	raw = strings.TrimSpace(raw)
	if raw == "{}" || raw == "" {
		*s.dest = []string{}
		return nil
	}
	// Strip surrounding braces
	if len(raw) < 2 || raw[0] != '{' || raw[len(raw)-1] != '}' {
		return fmt.Errorf("invalid array literal: %s", raw)
	}
	raw = raw[1 : len(raw)-1]
	*s.dest = parseArrayLiteral(raw)
	return nil
}

func parseArrayLiteral(s string) []string {
	var result []string
	var current strings.Builder
	inQuotes := false

	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case ch == '"' && !inQuotes:
			inQuotes = true
		case ch == '"' && inQuotes:
			inQuotes = false
		case ch == '\\' && inQuotes && i+1 < len(s):
			i++
			current.WriteByte(s[i])
		case ch == ',' && !inQuotes:
			result = append(result, current.String())
			current.Reset()
		default:
			current.WriteByte(ch)
		}
	}
	if current.Len() > 0 || len(result) > 0 {
		result = append(result, current.String())
	}
	return result
}
