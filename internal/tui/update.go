package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)


func (game ChessGame) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return game, tea.Quit
		}
	case tea.WindowSizeMsg:
		game.width = msg.Width
		game.height = msg.Height
	}
	return game, nil
}
