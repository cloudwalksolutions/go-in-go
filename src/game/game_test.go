package game

import (
	"bytes"
	"testing"
)

func TestGame_SwapCurrentPlayer(t *testing.T) {
	fixture := NewGameTestFixture(t, 4)
	fixture.ExpectCurrentPlayerToBe(Black)

	fixture.Game.SwapCurrentPlayer()
	fixture.ExpectCurrentPlayerToBe(White)

	fixture.Game.SwapCurrentPlayer()
	fixture.ExpectCurrentPlayerToBe(Black)
}

type GameTestFixtures struct {
	t      *testing.T
	Game   *Game
	Writer *bytes.Buffer
}

func NewGameTestFixture(t *testing.T, size int) *GameTestFixtures {
	writer := bytes.NewBufferString("")
	return &GameTestFixtures{
		t:      t,
		Game:   NewGame(size),
		Writer: writer,
	}
}

func (f *GameTestFixtures) ExpectCurrentPlayerToBe(expectedPlayer Piece) {
	if f.Game.currentPlayer != expectedPlayer {
		f.t.Errorf("Expected player to be %c, got %c", expectedPlayer, f.Game.currentPlayer)
	}
}
