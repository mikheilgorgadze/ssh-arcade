package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mikheilgorgadze/ssh-chess/internal/tui"
)

func main() {
	p := tea.NewProgram(
		tui.Initialize(),
		tea.WithAltScreen(),
		tea.WithMouseAllMotion(),
	)

	if _, err := p.Run(); err!=nil {
		fmt.Printf("There has been an error: %v\n", err)
		return
	}
}
