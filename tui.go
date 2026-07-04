package main

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	allViewport     viewport.Model
	matchedViewport viewport.Model
	allContent      string
	matchedContent  string
	sessionFile     *os.File
	eventsFile      *os.File
	templates       []*Template
	ready           bool
	lineCount       int
	matchCount      int
	msgChan         chan LineMessage
	host            string
	port            string
}

func InitialModel(
	sessionFile, eventsFile *os.File,
	templates []*Template,
	msgChan chan LineMessage,
	host, port string,
) Model {
	return Model{
		sessionFile: sessionFile,
		eventsFile:  eventsFile,
		templates:   templates,
		msgChan:     msgChan,
		host:        host,
		port:        port,
	}
}

func (m Model) Init() tea.Cmd {
	return waitForLine(m.msgChan)
}

func waitForLine(ch chan LineMessage) tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-ch
		if !ok {
			return tea.Quit()
		}
		return msg
	}
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		headerHeight := 2
		footerHeight := 1
		viewportHeight := msg.Height - headerHeight - footerHeight

		separatorWidth := lipgloss.Width(" │ ")
		halfWidth := (msg.Width - separatorWidth) / 2
		leftWidth := halfWidth
		rightWidth := msg.Width - separatorWidth - halfWidth

		if !m.ready {
			m.allViewport = viewport.New(leftWidth, viewportHeight)
			m.matchedViewport = viewport.New(rightWidth, viewportHeight)
			m.ready = true
		} else {
			m.allViewport.Width = leftWidth
			m.allViewport.Height = viewportHeight
			m.matchedViewport.Width = rightWidth
			m.matchedViewport.Height = viewportHeight
		}

	case LineMessage:
		m.lineCount++
		if m.sessionFile != nil {
			fmt.Fprintln(m.sessionFile, msg.Line)
		}

		m.allContent += msg.Line + "\n"
		m.allViewport.SetContent(m.allContent)
		m.allViewport.GotoBottom()

		if t := MatchLine(msg.Line, m.templates); t != nil {
			m.matchCount++
			fmt.Fprintf(m.eventsFile, "[%s]\n%s\n\n", t.Name, msg.Line)

			entry := fmt.Sprintf("[%s]\n%s\n\n", t.Name, msg.Line)
			m.matchedContent += entry
			m.matchedViewport.SetContent(m.matchedContent)
			m.matchedViewport.GotoBottom()
		}

		return m, waitForLine(m.msgChan)

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m Model) View() string {
	if !m.ready {
		return "Connecting..."
	}

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	header := headerStyle.Render(fmt.Sprintf(
		"dlt-filter — %s:%s  |  templates: %d  |  events: %d",
		m.host, m.port, len(m.templates), m.matchCount,
	))

	leftLabel := lipgloss.NewStyle().
		Bold(true).
		Background(lipgloss.Color("236")).
		Foreground(lipgloss.Color("15")).
		Width(m.allViewport.Width).
		Align(lipgloss.Center).
		Render(" ALL LOGS ")

	rightLabel := lipgloss.NewStyle().
		Bold(true).
		Background(lipgloss.Color("236")).
		Foreground(lipgloss.Color("15")).
		Width(m.matchedViewport.Width).
		Align(lipgloss.Center).
		Render(" MATCHED EVENTS ")

	leftPanel := lipgloss.JoinVertical(lipgloss.Top, leftLabel, m.allViewport.View())
	rightPanel := lipgloss.JoinVertical(lipgloss.Top, rightLabel, m.matchedViewport.View())

	separator := " │ "
	body := lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, separator, rightPanel)

	footer := lipgloss.NewStyle().
		Foreground(lipgloss.Color("242")).
		Render(fmt.Sprintf(
			"Lines: %d  |  Matched: %d  |  q/Ctrl+C to quit",
			m.lineCount, m.matchCount,
		))

	return lipgloss.JoinVertical(lipgloss.Top, header, body, footer)
}
