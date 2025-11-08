package chess

import (
	"strconv"
	"strings"
	"unicode"
)

const (
	Col int = 8
	Row int = 8
)

type Board struct {
	Fen string
	Grid [8][8]rune
}

func NewBoard() *Board {
	b := &Board{Fen: "rnbqkbnr/pppppppp/8/8/8/2P5/PP1PPPPP/RNBQKBNR b KQkq - 0 1"}
	b.parseFenToGrid()
	return b
}

//piece should be fen notation character of chess piece
func (b *Board) MakeMove(fromRow, fromCol, toRow, toCol int) {
	if (fromRow < 0 || fromRow >= 8) ||
	   (fromCol < 0 || fromCol >= 8) ||
	   (toCol < 0 || toCol >= 8) ||
	   (toRow < 0 || toRow >= 8) {
		return
	}
	piece := b.Grid[fromRow][fromCol]
	b.Grid[fromRow][fromCol] = ' '
	b.Grid[toRow][toCol] = piece
	b.updateFenFromGrid()
}

func (b *Board) updateFenFromGrid() {
	b.Fen = b.GetFenFromGrid()
}

func (b *Board) GetFenFromGrid() string {
	var fen strings.Builder
	fenSuffix := strings.Split(b.Fen, " ")[1:]
	for _, gridLine := range b.Grid {
		var line strings.Builder
		emptySquareCount := 0
		for _, symbol := range gridLine {
			if symbol == ' ' {
				emptySquareCount++
			} else {
				if emptySquareCount > 0 {
					line.WriteString(strconv.Itoa(emptySquareCount))
					emptySquareCount = 0
				}
				line.WriteString(string(symbol))
			}
		}
		if emptySquareCount > 0 {
			line.WriteString(strconv.Itoa(emptySquareCount))
		}
		line.WriteString("/")
		fen.WriteString(line.String())
	}
	return strings.TrimSuffix(fen.String(), "/") + " " + strings.Join(fenSuffix, " ")
}

func (b *Board) parseFenToGrid() {
	boardFen := strings.Split(b.Fen, " ")[0]
	lines := strings.Split(boardFen, "/")
	for row, line := range lines {
		col := 0
		for _, symbol := range line {
			if unicode.IsDigit(symbol) {
				emptySquareLen, _ := strconv.Atoi(string(symbol))
				for range emptySquareLen {
					b.Grid[row][col] = ' '
					col++
				}
			} else {
				b.Grid[row][col] = symbol
				col++
			}
		}
	}
}
