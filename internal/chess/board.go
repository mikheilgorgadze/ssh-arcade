package chess

const (
	Col int = 8
	Row int = 8
)

type Board struct {
	Fen string
}

func NewBoard() *Board {
	return &Board{
		Fen: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
	}
}


