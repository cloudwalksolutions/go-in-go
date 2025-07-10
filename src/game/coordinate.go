package game

type Coordinate struct {
	File int
	Rank int
}

func NewCoordinate(file int, rank int) *Coordinate {
	return &Coordinate{
		File: file,
		Rank: rank,
	}
}

func NewCoordinateFromString(coordinate string) *Coordinate {
	chars := []rune(coordinate)
	file := int(chars[0] - 'A')
	rank := int(chars[1] - '1')
	return NewCoordinate(file, rank)
}

func (c *Coordinate) String() string {
	return string('A'+rune(c.File)) + string('1'+rune(c.Rank))
}
