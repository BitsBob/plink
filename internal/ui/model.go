package ui

import (
	"fmt"
	"strings"

	"plink/internal/config"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sahilm/fuzzy"
)

type state int

const (
	stateBrowsing state = iota
	stateAdding
	stateChosen
	stateQuit
)

var (
	styleTitle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("69"))
	styleSelected = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("84")).Background(lipgloss.Color("236"))
	styleDim      = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	styleFilter   = lipgloss.NewStyle().Foreground(lipgloss.Color("220"))
	styleAddress  = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleHint     = lipgloss.NewStyle().Foreground(lipgloss.Color("238"))
	styleCursor   = lipgloss.NewStyle().Foreground(lipgloss.Color("84"))
	styleErr      = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
)

type Model struct {
	all      []config.Host
	filtered []config.Host
	cursor   int
	filter   string
	state    state
	chosen   *config.Host
	loader   *config.Loader
	addInput string
	addErr   string
}

func New(hosts []config.Host, loader *config.Loader) Model {
	return Model{
		all:      hosts,
		filtered: hosts,
		state:    stateBrowsing,
		loader:   loader,
	}
}

func (m Model) Chosen() *config.Host {
	return m.chosen
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.state == stateAdding {
			return m.handleAddKey(msg)
		}
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "esc":
		m.state = stateQuit
		return m, tea.Quit

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}

	case "down", "j":
		if m.cursor < len(m.filtered)-1 {
			m.cursor++
		}

	case "enter":
		if len(m.filtered) > 0 {
			h := m.filtered[m.cursor]
			m.chosen = &h
			m.state = stateChosen
			return m, tea.Quit
		}

	case "backspace":
		if len(m.filter) > 0 {
			m.filter = m.filter[:len(m.filter)-1]
			m.applyFilter()
		}

	case "ctrl+a":
		m.state = stateAdding
		m.addInput = ""
		m.addErr = ""
		return m, nil

	default:
		if len(msg.String()) == 1 {
			m.filter += msg.String()
			m.applyFilter()
			m.cursor = 0
		}
	}

	return m, nil
}

func (m Model) handleAddKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.state = stateBrowsing
		m.addInput = ""
		m.addErr = ""
		return m, nil

	case "enter":
		host, err := config.ParseHostInput(m.addInput)
		if err != nil {
			m.addErr = err.Error()
			return m, nil
		}
		if m.aliasExists(host.Alias) {
			m.addErr = fmt.Sprintf("alias %q already exists", host.Alias)
			return m, nil
		}
		if err := m.loader.Append(host); err != nil {
			m.addErr = err.Error()
			return m, nil
		}

		m.all = append(m.all, host)
		m.state = stateBrowsing
		m.addInput = ""
		m.addErr = ""
		m.applyFilter()
		m.cursor = m.indexOfAlias(host.Alias)
		return m, nil

	case "backspace":
		if len(m.addInput) > 0 {
			m.addInput = m.addInput[:len(m.addInput)-1]
		}
		return m, nil

	default:
		if len(msg.String()) == 1 {
			m.addInput += msg.String()
		}
		return m, nil
	}
}

func (m Model) aliasExists(alias string) bool {
	for _, h := range m.all {
		if h.Alias == alias {
			return true
		}
	}
	return false
}

func (m Model) indexOfAlias(alias string) int {
	for i, h := range m.filtered {
		if h.Alias == alias {
			return i
		}
	}
	return 0
}

func (m *Model) applyFilter() {
	if m.filter == "" {
		m.filtered = m.all
		return
	}

	names := make([]string, len(m.all))
	for i, h := range m.all {
		names[i] = h.Alias
	}

	results := fuzzy.Find(m.filter, names)
	m.filtered = make([]config.Host, len(results))
	for i, r := range results {
		m.filtered[i] = m.all[r.Index]
	}
}

func (m Model) View() string {
	if m.state == stateAdding {
		return m.viewAdding()
	}
	if m.state != stateBrowsing {
		return ""
	}

	var b strings.Builder

	b.WriteString(styleTitle.Render("  ▸ plink") + "\n")
	b.WriteString(styleFilter.Render(fmt.Sprintf("  / %s", m.filter)) + styleDim.Render("█") + "\n\n")

	for i, h := range m.filtered {
		alias := fmt.Sprintf("%-24s", h.Alias)
		addr := styleAddress.Render(h.Address())

		if i == m.cursor {
			cursor := styleCursor.Render("▶ ")
			row := styleSelected.Render(alias) + "  " + addr
			b.WriteString(cursor + row + "\n")
		} else {
			b.WriteString(styleDim.Render("  "+alias) + "  " + addr + "\n")
		}
	}

	if len(m.filtered) == 0 {
		b.WriteString(styleDim.Render("  no hosts match") + "\n")
	}

	b.WriteString("\n" + styleHint.Render("  ↑↓/jk navigate · enter connect · ctrl+a add · esc quit"))

	return b.String()
}

func (m Model) viewAdding() string {
	var b strings.Builder

	b.WriteString(styleTitle.Render("  ▸ plink") + "\n")
	b.WriteString(styleFilter.Render(fmt.Sprintf("  + %s", m.addInput)) + styleDim.Render("█") + "\n\n")

	if m.addErr != "" {
		b.WriteString(styleErr.Render("  "+m.addErr) + "\n\n")
	}

	b.WriteString(styleHint.Render("  alias [user@]host[:port] · enter save · esc cancel"))

	return b.String()
}
