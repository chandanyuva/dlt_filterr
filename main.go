package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	host := flag.String("host", "127.0.0.1", "DLT daemon host")
	port := flag.String("port", "3490", "DLT daemon port")
	templatePath := flag.String("template", "events.json", "Event templates file")
	sessionDir := flag.String("session-dir", ".", "Output directory for log files")
	noSession := flag.Bool("no-session", false, "Skip writing session file (matches only)")
	flag.Parse()

	templates, err := LoadTemplates(*templatePath)
	if err != nil {
		log.Fatalf("Failed to load templates: %v", err)
	}

	if err := os.MkdirAll(*sessionDir, 0755); err != nil {
		log.Fatalf("Failed to create session dir: %v", err)
	}

	timeStr := time.Now().Format("20060102_150405")

	var sessionFile *os.File
	if !*noSession {
		sessionPath := filepath.Join(*sessionDir, fmt.Sprintf("session_%s.dlt", timeStr))
		sessionFile, err = os.Create(sessionPath)
		if err != nil {
			log.Fatalf("Failed to create session file: %v", err)
		}
		defer sessionFile.Close()
	}

	eventsPath := filepath.Join(*sessionDir, fmt.Sprintf("events_%s.dlt", timeStr))
	eventsFile, err := os.Create(eventsPath)
	if err != nil {
		log.Fatalf("Failed to create events file: %v", err)
	}
	defer eventsFile.Close()

	msgChan := make(chan LineMessage, 1000)

	conn, err := StartDLT(*host, *port, msgChan)
	if err != nil {
		log.Fatalf("Failed to connect to DLT daemon: %v", err)
	}

	model := InitialModel(sessionFile, eventsFile, templates, msgChan, *host, *port)
	p := tea.NewProgram(&model)

	if _, err := p.Run(); err != nil {
		log.Fatalf("TUI error: %v", err)
	}

	conn.Close()
}
