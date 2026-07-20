package config

import (
	"errors"
	"strings"
)

func ParseHostInput(raw string) (Host, error) {
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return Host{}, errors.New("alias required")
	}

	h := Host{Alias: fields[0]}
	rest := fields[1:]

	if len(rest) == 0 {
		h.Hostname = h.Alias
		return h, nil
	}

	parseHostToken(rest[0], &h)

	for _, tok := range rest[1:] {
		if isAllDigits(tok) {
			if h.Port == "" {
				h.Port = tok
			}
			continue
		}
		if h.User == "" {
			h.User = tok
		}
	}

	return h, nil
}

func parseHostToken(tok string, h *Host) {
	if at := strings.Index(tok, "@"); at >= 0 {
		h.User = tok[:at]
		tok = tok[at+1:]
	}
	if colon := strings.LastIndex(tok, ":"); colon >= 0 {
		h.Port = tok[colon+1:]
		tok = tok[:colon]
	}
	h.Hostname = tok
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
