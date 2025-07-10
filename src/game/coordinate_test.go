package game

import "testing"

func TestCoordinate_FromString(t *testing.T) {
	fixture := NewCoordinateTestFixture(t)

	coordinate := NewCoordinateFromString("A1")
	fixture.ExpectCoordinateToHave(coordinate, 0, 0)

	coordinate = NewCoordinateFromString("B2")
	fixture.ExpectCoordinateToHave(coordinate, 1, 1)

	coordinate = NewCoordinateFromString("C3")
	fixture.ExpectCoordinateToHave(coordinate, 2, 2)
}

func TestCoordinate_ToString(t *testing.T) {
	fixture := NewCoordinateTestFixture(t)

	coordinate := NewCoordinate(0, 0)
	fixture.ExpectCoordinateToBeString(coordinate, "A1")

	coordinate = NewCoordinate(1, 1)
	fixture.ExpectCoordinateToBeString(coordinate, "B2")

	coordinate = NewCoordinate(2, 2)
	fixture.ExpectCoordinateToBeString(coordinate, "C3")
}

type CoordinateTestFixture struct {
	*testing.T
}

func NewCoordinateTestFixture(t *testing.T) *CoordinateTestFixture {
	return &CoordinateTestFixture{T: t}
}

func (c *CoordinateTestFixture) ExpectCoordinateToHave(coordinate *Coordinate, expectedFile int, expectedRank int) {
	if coordinate == nil {
		c.Errorf("Expected coordinate to not be nil")
		return
	}
	if coordinate.File != expectedFile {
		c.Errorf("Expected file to be %d, but got %d", expectedFile, coordinate.File)
	}
	if coordinate.Rank != expectedRank {
		c.Errorf("Expected rank to be %d, but got %d", expectedRank, coordinate.Rank)
	}
}

func (c *CoordinateTestFixture) ExpectCoordinateToBeString(coordinate *Coordinate, expected string) {
	if coordinate == nil {
		c.Errorf("Expected coordinate to not be nil")
		return
	}
	if coordinate.String() != expected {
		c.Errorf("Expected coordinate to be %s, but got %s", expected, coordinate.String())
	}
}
