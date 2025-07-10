package game

type Piece rune

type Board struct {
	boardSquares [][]Piece
}

func NewBoard(size int) *Board {
	board := &Board{
		boardSquares: make([][]Piece, size),
	}

	for i := 0; i < size; i++ {
		board.boardSquares[i] = make([]Piece, size)
	}

	return board
}

func (b *Board) Size() int {
	return len(b.boardSquares)
}

func (b *Board) Squares() [][]Piece {
	return b.boardSquares
}

func (b *Board) CoordinateIsEmpty(coordinate *Coordinate) bool {
	return b.boardSquares[coordinate.File][coordinate.Rank] == Empty
}

func (b *Board) ReadCoordinate(coordinate *Coordinate) Piece {
	return b.boardSquares[coordinate.File][coordinate.Rank]
}

func (b *Board) PlacePiece(piece Piece, coordinate *Coordinate) {
	b.boardSquares[coordinate.File][coordinate.Rank] = piece
}

//func (b *Board) PieceIsSurroundedBy(coordinate Coordinate, player Piece) bool {
//	return false
//}
