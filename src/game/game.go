package game

type Game struct {
	Board         *Board
	currentPlayer Piece
}

func NewGame(size int) *Game {
	return &Game{
		currentPlayer: Black,
		Board:         NewBoard(size),
	}
}

func (g *Game) CurrentPlayerString() string {
	if g.currentPlayer == Black {
		return "Black"
	}

	return "White"
}

func (g *Game) PerformMove(input *Coordinate) {
	g.Board.PlacePiece(g.currentPlayer, input)
	g.SwapCurrentPlayer()
}

func (g *Game) SwapCurrentPlayer() {
	if g.currentPlayer == Black {
		g.currentPlayer = White
	} else {
		g.currentPlayer = Black
	}
}
