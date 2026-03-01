package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Model represents the TUI state.
type Model struct {
	table    table.Model
	scanning bool
	stats    Stats
	logs     []string
}

// Stats holds scan statistics.
type Stats struct {
	URLsScanned  int
	Endpoints    int
	GoldAPIs     int
	SecretsFound int
}

// New creates a new TUI model.
func New() Model {
	columns := []table.Column{
		{Title: "URL", Width: 50},
		{Title: "Status", Width: 10},
		{Title: "Score", Width: 10},
		{Title: "Type", Width: 15},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(10),
	)

	style := table.DefaultStyles()
	style.Header = style.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	style.Selected = style.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(style)

	return Model{
		table:    t,
		scanning: true,
		logs:     make([]string, 0),
	}
}

// Init initializes the TUI.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "s":
			m.scanning = !m.scanning
		}
	case Stats:
		m.stats = msg
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

// View renders the TUI.
func (m Model) View() string {
	headerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("86")).
		Bold(true).
		MarginLeft(2)

	statsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		MarginLeft(2)

	header := headerStyle.Render("🐙 ApiKraken Scanner")

	stats := fmt.Sprintf(
		"URLs: %d | Endpoints: %d | Gold: %d | Secrets: %d",
		m.stats.URLsScanned, m.stats.Endpoints, m.stats.GoldAPIs, m.stats.SecretsFound,
	)

	status := "▶ Scanning..."
	if !m.scanning {
		status = "⏸ Paused"
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		statsStyle.Render(stats),
		statsStyle.Render(status),
		m.table.View(),
		statsStyle.Render("[q]uit [s]pause [↑↓]navigate"),
	)
}

// Run starts the TUI.
func Run() error {
	m := New()
	p := tea.NewProgram(m)
	_, err := p.Run()
	return err
}
