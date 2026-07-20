package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"plink/internal/config"
	"plink/internal/ssh"
	"plink/internal/ui"
)

func run() error {
	loader := config.NewLoader()
	hosts, err := loader.Load()
	if err != nil {
		return fmt.Errorf("loading ssh config: %w", err)
	}

	final, err := tea.NewProgram(ui.New(hosts, loader), tea.WithAltScreen()).Run()
	if err != nil {
		return fmt.Errorf("running tui: %w", err)
	}

	fm, ok := final.(ui.Model)
	if !ok {
		return fmt.Errorf("unexpected model type")
	}

	if chosen := fm.Chosen(); chosen != nil {
		return ssh.NewConnector().Connect(*chosen)
	}

	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
