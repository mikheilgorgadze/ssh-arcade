package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)


func (game *ChessGame) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return game, tea.Quit
		}
	case tea.WindowSizeMsg:
		game.width = msg.Width
		game.height = msg.Height
		game.boardYOffset = lipgloss.Height(game.drawTitle())
		boardWidth := 8 * SQUARE_WIDTH 
		rightCoordsWidth := SQUARE_HEIGHT
		totalUiWidth := boardWidth + rightCoordsWidth
		game.boardXOffset = (game.width - totalUiWidth) / 2
	case tea.MouseMsg:
		switch msg.Action {
		case tea.MouseActionPress:
			if msg.Button == tea.MouseButtonLeft {
				localX := msg.X - game.boardXOffset
				localY := msg.Y - game.boardYOffset
				game.fromRow = localY / SQUARE_HEIGHT 
				game.fromCol = localX / SQUARE_WIDTH 
			}
		case tea.MouseActionRelease:
			if msg.Button == tea.MouseButtonLeft {
				localX := msg.X - game.boardXOffset
				localY := msg.Y - game.boardYOffset
				toRow := localY / SQUARE_HEIGHT
				toCol := localX / SQUARE_WIDTH
				game.Board.MakeMove(game.fromRow, game.fromCol, toRow, toCol)
			}
		}
	}
	return game, nil
}
