package config

import (
	"os"
	"path/filepath"

	gossh "github.com/kevinburke/ssh_config"
)

type Host struct {
	Alias    string
	Hostname string
	User     string
	Port     string
}

func (h Host) Address() string {
	port := h.Port
	if port == "" {
		port = "22"
	}
	return h.Hostname + ":" + port
}

func (h Host) ConnectTarget() string {
	if h.User != "" {
		return h.User + "@" + h.Alias
	}
	return h.Alias
}

type Loader struct {
	path string
}

func NewLoader() *Loader {
	return &Loader{
		path: filepath.Join(os.Getenv("HOME"), ".ssh", "config"),
	}
}

func (l *Loader) Load() ([]Host, error) {
	f, err := os.Open(l.path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	cfg, err := gossh.Decode(f)
	if err != nil {
		return nil, err
	}

	var hosts []Host
	for _, h := range cfg.Hosts {
		for _, pattern := range h.Patterns {
			alias := pattern.String()
			if alias == "*" {
				continue
			}
			hosts = append(hosts, Host{
				Alias:    alias,
				Hostname: gossh.Get(alias, "Hostname"),
				User:     gossh.Get(alias, "User"),
				Port:     gossh.Get(alias, "Port"),
			})
		}
	}

	return hosts, nil
}
