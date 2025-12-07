package chess

import (
	"errors"
	"strconv"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	Board *Board
	width int
	height int
	fromRow int
	fromCol int
	boardYOffset int
	boardXOffset int
}


const (
	LIGHT_SQUARE = lipgloss.Color("#DFD085") 
	DARK_SQUARE = lipgloss.Color("#615949")
	WHITE_PIECE = lipgloss.Color("#FFFFFF")
	BLACK_PIECE = lipgloss.Color("#000000")
	COORDINATE_BOARD_COLOR = lipgloss.Color("#000000")
	SQUARE_HEIGHT = 4
	SQUARE_WIDTH = 8
)

var fenToPiece map[rune]string = map[rune]string{
	// Black pieces
    'r': "♜",
    'n': "♞",
    'b': "♝",
    'q': "♛",
    'k': "♚",
    'p': "♟︎",

    // White pieces
    'R': "♖",
    'N': "♘",
    'B': "♗",
    'Q': "♕",
    'K': "♔",
    'P': "♙",
}

func NewGame() *Model {
	return &Model{
		Board: NewBoard(),
	}
}

func (game *Model) View() string {
	board := game.drawBoard()
	title := game.drawTitle()
	bottomCoordinates := game.drawCoordinates("bottom")
	rightCoordinates := game.drawCoordinates("right")

	boardWithSideCoords := lipgloss.JoinHorizontal(lipgloss.Left, board, rightCoordinates)

	ui := lipgloss.JoinVertical(lipgloss.Top, title, boardWithSideCoords, bottomCoordinates)

	mainContainerStyle := lipgloss.NewStyle().
		Width(game.width).
		Align(lipgloss.Center)

	return mainContainerStyle.Render(ui)
}

func (game *Model) drawCoordinates(orientation string) string {
	if orientation == "bottom" {
		bottomCoordinates := []string {"a", "b", "c", "d", "e", "f", "g", "h"} 
		var coordinateStyles []string
		for _, coordinate := range bottomCoordinates {
			style := lipgloss.NewStyle().
				Width(SQUARE_WIDTH).
				Height(1).
				Background(COORDINATE_BOARD_COLOR).
				AlignHorizontal(lipgloss.Center).
				AlignVertical(lipgloss.Center).
				Render(coordinate)
			coordinateStyles = append(coordinateStyles, style)
		}
		return lipgloss.JoinHorizontal(lipgloss.Top, coordinateStyles...)
	}

	if orientation == "right" {
		rightCoordinates := []string {"8", "7", "6", "5", "4", "3", "2", "1"}
		var coordinateStyles []string
		for _, coordinate := range rightCoordinates {
			style := lipgloss.NewStyle().
				Width(3).
				Height(SQUARE_HEIGHT).
				Background(COORDINATE_BOARD_COLOR).
				AlignHorizontal(lipgloss.Center).
				AlignVertical(lipgloss.Center).
				Render(coordinate)
			coordinateStyles = append(coordinateStyles, style)
		}
		return lipgloss.JoinVertical(lipgloss.Left, coordinateStyles...)
	}
	return ""
}

func (game *Model) drawTitle() string {
	title := "Chess Game"
	return lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).Padding(0, 1).Render(title)
}

func (game *Model) drawBoard() string {
	var rows []string

	parsedFen := parseFenSymbols(game.Board.Fen)
	index := 0
	for row := range Row {
		var rowSymbols []string
		for col := range Col {
			fenSymbol := parsedFen[index]
			piece := ""
			var pieceColor lipgloss.Color 
			if fenSymbol != "" {
				fenRune := []rune(fenSymbol)[0]
				piece, _ = getPiece(fenRune)
				if unicode.IsUpper(fenRune) {
					pieceColor = WHITE_PIECE
				} else {
					pieceColor = BLACK_PIECE
				}

			}
			clr := getSquareColor(row, col)
			style := lipgloss.NewStyle().
				Width(SQUARE_WIDTH).
				Height(SQUARE_HEIGHT).
				Background(clr).
				Foreground(pieceColor).
				Bold(true).
				AlignHorizontal(lipgloss.Center).
				AlignVertical(lipgloss.Center)
			rowSymbols = append(rowSymbols, style.Render(piece))
			index++
		}
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Center, rowSymbols...))
	}

	return lipgloss.JoinVertical(0, rows...)
}

func parseFenSymbols(fen string) []string {
	var symbols []string
	boardFen := strings.Split(fen, " ")[0]
	lines := strings.SplitSeq(boardFen, "/")
	for line := range lines {
		for _, symbol := range line {
			if unicode.IsDigit(symbol) {
				emptySquareLen, _ := strconv.Atoi(string(symbol))
				for range emptySquareLen {
					symbols = append(symbols, " ")
				}
			} else {
				symbols = append(symbols, string(symbol))
			}
		}
	}
	return symbols
}

func getPiece(fenSymbol rune) (string, error) {
	value, found := fenToPiece[fenSymbol]
	if !found {
		return "", errors.New("No valid piece found for this symbol")
	}
	return value, nil
}

func getSquareColor(row, col int) lipgloss.Color {
	if (row + col) % 2 == 0 {
		return LIGHT_SQUARE
	}
	return DARK_SQUARE
}

func (game *Model) Init() tea.Cmd {
	return nil
}

func (game *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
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
