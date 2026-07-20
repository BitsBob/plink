package config

import (
	"bytes"
	"fmt"
	"os"
	"strings"
)

func (l *Loader) Append(h Host) error {
	existing, err := os.ReadFile(l.path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	var prefix string
	if len(existing) > 0 {
		switch {
		case bytes.HasSuffix(existing, []byte("\n\n")):
			prefix = ""
		case bytes.HasSuffix(existing, []byte("\n")):
			prefix = "\n"
		default:
			prefix = "\n\n"
		}
	}

	var b strings.Builder
	b.WriteString(prefix)
	b.WriteString(fmt.Sprintf("Host %s\n", h.Alias))
	b.WriteString(fmt.Sprintf("    HostName %s\n", h.Hostname))
	if h.User != "" {
		b.WriteString(fmt.Sprintf("    User %s\n", h.User))
	}
	if h.Port != "" {
		b.WriteString(fmt.Sprintf("    Port %s\n", h.Port))
	}

	f, err := os.OpenFile(l.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString(b.String())
	return err
}
