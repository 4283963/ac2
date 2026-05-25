package sanitizer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type CleanedReading struct {
	PondID      string
	Sulfide     float64
	Temperature float64
	ReportedAt  time.Time
}

func Sanitize(raw []byte) (*CleanedReading, error) {
	cleaned := cleanBytes(raw)
	if len(cleaned) == 0 {
		return nil, fmt.Errorf("empty payload after sanitization")
	}

	var rawMap map[string]json.RawMessage
	dec := json.NewDecoder(bytes.NewReader(cleaned))
	dec.UseNumber()
	if err := dec.Decode(&rawMap); err != nil {
		return nil, fmt.Errorf("invalid JSON after sanitization: %w", err)
	}

	pondID, err := extractString(rawMap, "pond_id")
	if err != nil {
		return nil, err
	}
	pondID = cleanString(pondID)
	if pondID == "" {
		return nil, fmt.Errorf("pond_id is empty after sanitization")
	}

	sulfide, err := extractFloat(rawMap, "sulfide")
	if err != nil {
		return nil, err
	}

	temperature, err := extractFloat(rawMap, "temperature")
	if err != nil {
		return nil, err
	}

	reportedAt := time.Now().UTC()
	if rawVal, ok := rawMap["reported_at"]; ok {
		if s, err := extractStringFromRaw(rawVal); err == nil {
			s = cleanString(s)
			if s != "" {
				if t, err := time.Parse(time.RFC3339, s); err == nil {
					reportedAt = t
				}
			}
		}
	}

	return &CleanedReading{
		PondID:      pondID,
		Sulfide:     sulfide,
		Temperature: temperature,
		ReportedAt:  reportedAt,
	}, nil
}

func cleanBytes(b []byte) []byte {
	b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
	var buf bytes.Buffer
	for _, r := range string(b) {
		if r == 0 {
			continue
		}
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			continue
		}
		buf.WriteRune(r)
	}
	return buf.Bytes()
}

func cleanString(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == 0 {
			continue
		}
		if unicode.IsControl(r) && r != '\t' {
			continue
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

func extractString(m map[string]json.RawMessage, key string) (string, error) {
	raw, ok := m[key]
	if !ok {
		return "", fmt.Errorf("missing field: %s", key)
	}
	return extractStringFromRaw(raw)
}

func extractStringFromRaw(raw json.RawMessage) (string, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s, nil
	}
	var n json.Number
	if err := json.Unmarshal(raw, &n); err == nil {
		return n.String(), nil
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err == nil {
		return strconv.FormatBool(b), nil
	}
	return "", fmt.Errorf("cannot extract string from field")
}

func extractFloat(m map[string]json.RawMessage, key string) (float64, error) {
	raw, ok := m[key]
	if !ok {
		return 0, fmt.Errorf("missing field: %s", key)
	}

	var f float64
	if err := json.Unmarshal(raw, &f); err == nil {
		return f, nil
	}

	var n json.Number
	if err := json.Unmarshal(raw, &n); err == nil {
		if v, err := n.Float64(); err == nil {
			return v, nil
		}
	}

	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		s = cleanNumericString(s)
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			return v, nil
		}
		return 0, fmt.Errorf("cannot parse %s as float: %q", key, s)
	}

	return 0, fmt.Errorf("cannot extract float from field %s", key)
}

func cleanNumericString(s string) string {
	s = cleanString(s)
	if i := strings.IndexAny(s, " \t"); i != -1 {
		s = s[:i]
	}
	return s
}
