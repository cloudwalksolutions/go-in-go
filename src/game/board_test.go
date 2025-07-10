package game

import (
	"bytes"
	"testing"
)

func TestBoard_Size(t *testing.T) {
	board := NewBoard(4)
	size := board.Size()
	if size != 4 {
		t.Errorf("Expected Board size to be 3, got %d", size)
	}
}

func TestBoard_Empty(t *testing.T) {
	board := NewBoard(3)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			coord := NewCoordinate(i, j)
			if !board.CoordinateIsEmpty(coord) {
				t.Errorf("Expected coordinate %s to be empty, got %c", coord.String(), board.Squares()[i][j])
				return
			}
		}
	}
}

func TestBoard_PlacePieces(t *testing.T) {
	fixture := NewBoardTestFixture(t, 3)

	fixture.PlacePieces(map[string]Piece{
		"A1": 'B',
		"B1": 'W',
		"A2": 'W',
	})

	fixture.ExpectCoordinateToHave("A1", 'B')
	fixture.ExpectCoordinateToHave("B1", 'W')
	fixture.ExpectCoordinateToHave("A2", 'W')
}

//func TestBoard_CornerPieceSurrounded(t *testing.T) {
//	t.Skip("for bret")
//	fixture := NewBoardTestFixture(t, 3)
//
//	fixture.PlacePieces(map[string]Piece{
//		"A1": 'B',
//		"B1": 'W',
//		"A2": 'W',
//	})
//
//	/*
//		Board State:
//		  A B C
//		1 B W _
//		2 W _ _
//		3 _ _ _
//	*/
//
//	coordinate := Coordinate{File: 0, Rank: 0}
//	if !fixture.Board.PieceIsSurroundedBy(coordinate, 'W') {
//		t.Errorf("Expected piece at A1 to be surrounded by white")
//	}
//}

//func TestBoard_CheckForCaptures(t *testing.T) {
//	t.Skip("for bret")
//	fixture := NewBoardTestFixture(t, 3)
//
//	fixture.PlacePieces(map[string]rune{
//		"A1": 'B',
//		"B1": 'W',
//		"A2": 'W',
//	})
//
//	captures := fixture.Board.CheckForCaptures()
//
//	if len(captures) != 1 {
//		t.Errorf("Expected 1 capture, got %d", len(captures))
//	}
//
//	if captures[0].File != 1 || captures[0].Rank != 1 {
//		t.Errorf("Expected capture at B1, got %s", captures[0].String())
//	}
//}

type BoardTestFixture struct {
	Board  *Board
	Writer *bytes.Buffer
	T      *testing.T
}

func NewBoardTestFixture(t *testing.T, size int) *BoardTestFixture {
	return &BoardTestFixture{
		Board:  NewBoard(size),
		Writer: bytes.NewBufferString(""),
		T:      t,
	}
}

func (b *BoardTestFixture) ExpectCoordinateToHave(coordinateString string, expected Piece) {
	actual := b.Board.ReadCoordinate(NewCoordinateFromString(coordinateString))
	if actual != expected {
		b.T.Errorf("Expected coordinate %s to have %c, got %c", coordinateString, expected, actual)
	}
}

func (b *BoardTestFixture) PlacePieces(pieces map[string]Piece) {
	for coordinateString, piece := range pieces {
		b.Board.PlacePiece(piece, NewCoordinateFromString(coordinateString))
	}
}
