package tui

import (
	"github.com/mikheilgorgadze/ssh-chess/internal/chess"
)


type ChessGame struct {
	Board *chess.Board
	width int
	height int
}

func Initialize() ChessGame {
	c := ChessGame {
		Board: chess.NewBoard(),
	}
	return c
}
