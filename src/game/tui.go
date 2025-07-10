package game

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	serverclient "github.com/theboarderline/operators/src/golang/games/go-in-go/src/game/client"
)

type Model struct {
	game              *Game
	cursor            *Coordinate
	serverClient      serverclient.ServerClient
	createdGameCode   string
	enteredCode       string
	askingForGameCode bool
	submittedGameCode bool
	submissionError   error
}

func NewModel(size int, serverClient serverclient.ServerClient) *Model {
	return &Model{
		serverClient: serverClient,
		game:         NewGame(size),
		cursor:       NewCoordinate(0, 0),
	}
}

func (m *Model) Init() tea.Cmd {
	return nil
}

type tickMsg struct{}

// tick is a command that sends a tick message to the update function every second.
func tick() tea.Cmd {
	return func() tea.Msg {
		time.Sleep(time.Second)
		return tickMsg{}
	}
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msgType := msg.(type) {
	case tickMsg:
		if !m.serverClient.Matched() {
			return m, tick()
		}
		return m, nil
	case tea.KeyMsg:
		if m.askingForGameCode {
			m.updateWhileAskingForGameCode(msgType)
		} else {
			switch msgType.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "enter":
				m.game.PerformMove(m.cursor)
			case "up", "w":
				m.MoveCursorUp()
			case "down", "s":
				m.MoveCursorDown()
			case "left", "a":
				m.MoveCursorLeft()
			case "right", "d":
				m.MoveCursorRight()
			case "ctrl+n", "n":
				m.CreateGame()
				return m, tick()
			case "ctrl+j", "j":
				m.askingForGameCode = true
				return m, nil
			}
		}
	}

	return m, nil
}

func (m *Model) updateWhileAskingForGameCode(msg tea.KeyMsg) {
	switch msg.String() {
	case "enter":
		m.JoinGame()
		m.submittedGameCode = true
		m.askingForGameCode = false
	case "backspace":
		m.enteredCode = m.enteredCode[:len(m.enteredCode)-1]
	default:
		m.enteredCode += fmt.Sprint(msg)
	}
}

func (m *Model) View() string {
	s := m.ViewHeader()
	s += m.ViewBoard()
	return s
}

func (m *Model) ViewHeader() (s string) {
	if m.serverClient.Matched() {
		s = "Player joined game"
	} else if m.createdGameCode != "" {
		s = fmt.Sprintf("Game code: %s", m.createdGameCode)
		s += fmt.Sprint("\nWaiting for player to join...")
	} else if m.askingForGameCode {
		s = fmt.Sprintf("Enter game code: %s", m.enteredCode)
	} else if m.submissionError != nil {
		s = fmt.Sprintf("No game found with code: %s", m.submissionError.Error())
	} else if m.submittedGameCode {
		s = fmt.Sprint("Successfully joined game")
	} else {
		s = "Press n to create game code, j to join party"
	}
	s = fmt.Sprintf("\n%s\n", s)

	s += fmt.Sprintf("\nTurn: %s\n", m.game.CurrentPlayerString())
	return s
}

func (m *Model) ViewBoard() string {
	s := "\n "
	for i := 0; i < m.game.Board.Size(); i++ {
		s += fmt.Sprintf(" %c  ", 'A'+i)
	}
	s = strings.TrimRight(s, " ")
	s += "\n"

	for i, row := range m.game.Board.Squares() {
		s += m.viewRow(i, row)
		if i < m.game.Board.Size()-1 {
			s += m.viewRowJoin()
		}
	}

	s += "\n"
	return s
}

func (m *Model) viewRow(i int, row []Piece) string {
	s := fmt.Sprintf("%d", i+1)

	for j := range row {
		s += m.viewCoordinate(NewCoordinate(j, i))
	}

	return s
}

func (m *Model) viewCoordinate(coordinate *Coordinate) (s string) {
	if coordinate.File == 0 {
		if coordinate.Rank == 0 {
			s = " ┌──"
		} else if coordinate.Rank == m.game.Board.Size()-1 {
			s = " └──"
		} else {
			s = " ├──"
		}
	} else if coordinate.File == m.game.Board.Size()-1 {
		if coordinate.Rank == 0 {
			s = "─┐"
		} else if coordinate.Rank == m.game.Board.Size()-1 {
			s = "─┘"
		} else {
			s = "─┤"
		}
	} else {
		if coordinate.Rank == 0 {
			s = "─┬──"
		} else if coordinate.Rank == m.game.Board.Size()-1 {
			s = "─┴──"
		} else {
			s = "─┼──"
		}
	}

	r := []rune(s)
	piece := m.game.Board.ReadCoordinate(coordinate)

	if piece != Empty {
		r[1] = m.viewPiece(piece)
	} else if m.cursor.File == coordinate.File && m.cursor.Rank == coordinate.Rank {
		r[1] = '▲'
	}

	return string(r)
}

func (m *Model) viewPiece(piece Piece) (s rune) {
	if piece == Black {
		return '○'
		//} else if piece == White {
		//	return '●'
	}

	return '●'
	// return '✘'
}

func (m *Model) viewRowJoin() string {
	s := "\n  "
	for i := 0; i < m.game.Board.Size()-1; i++ {
		s += "│   "
	}
	s += "│\n"
	return s
}

func (m *Model) MoveCursorRight() {
	m.cursor = m.findNextOpenFile(1)
}

func (m *Model) MoveCursorLeft() {
	m.cursor = m.findNextOpenFile(-1)
}

func (m *Model) MoveCursorUp() {
	m.cursor = m.findNextOpenRank(-1)
}

func (m *Model) MoveCursorDown() {
	m.cursor = m.findNextOpenRank(1)
}

func (m *Model) findNextOpenFile(direction int) *Coordinate {
	nextCursor := m.cursor
	for i := 1; i <= m.game.Board.Size(); i++ {
		coordinate := NewCoordinate(m.cursor.File+direction*i, m.cursor.Rank)
		if direction < 0 && coordinate.File < 0 {
			break
		}
		if direction > 0 && coordinate.File >= m.game.Board.Size() {
			break
		}
		if m.game.Board.CoordinateIsEmpty(coordinate) {
			nextCursor = coordinate
			break
		}
	}

	return nextCursor
}

func (m *Model) findNextOpenRank(direction int) *Coordinate {
	nextCursor := m.cursor
	for i := 1; i <= m.game.Board.Size(); i++ {
		coordinate := NewCoordinate(m.cursor.File, m.cursor.Rank+direction*i)
		if direction < 0 && coordinate.Rank < 0 {
			break
		}
		if direction > 0 && coordinate.Rank >= m.game.Board.Size() {
			break
		}
		if m.game.Board.CoordinateIsEmpty(coordinate) {
			nextCursor = coordinate
			break
		}
	}

	return nextCursor
}

func (m *Model) CreateGame() {
	_ = m.serverClient.Connect()

	m.createdGameCode, m.submissionError = m.serverClient.CreateGame()
	m.serverClient.ListenForMessages()
}

func (m *Model) JoinGame() {
	_ = m.serverClient.Connect()
	m.submissionError = m.serverClient.JoinGame(m.enteredCode)
}
