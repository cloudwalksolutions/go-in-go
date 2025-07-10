package game

import (
	"errors"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"testing"
)

const startingBoard = `
  A   B   C   D
1 ▲───┬───┬───┐
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`

func TestModel_Init(t *testing.T) {
	fixture := NewModelTestFixture(t)
	if fixture.Model.Init() != nil {
		t.Errorf("Expected Init() to return nil")
	}
}

func TestModel_ViewHeaderInstructions(t *testing.T) {
	fixture := NewModelTestFixture(t)
	expectedHeader := `
Press n to create game code, j to join party

Turn: Black
`
	fixture.ExpectHeader(expectedHeader)
}

func TestModel_ViewHeaderChangeTurn(t *testing.T) {
	fixture := NewModelTestFixture(t)
	fixture.ExpectHeaderContains("\nTurn: Black\n")

	fixture.PressKeys(tea.KeyEnter)

	fixture.ExpectHeaderContains("\nTurn: White\n")
}

func TestModel_InitialBoard(t *testing.T) {
	fixture := NewModelTestFixture(t)
	fixture.ExpectBoard(startingBoard)
}

func TestModel_View(t *testing.T) {
	fixture := NewModelTestFixture(t)
	view := fixture.Model.View()
	expectedView := `
Press n to create game code, j to join party

Turn: Black

  A   B   C   D
1 ▲───┬───┬───┐
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`

	if view != expectedView {
		t.Errorf("Expected %s, got %s", expectedView, view)
	}
}

func TestModel_Quit(t *testing.T) {
	fixture := NewModelTestFixture(t)
	_, cmd := fixture.Model.Update(tea.KeyMsg{Type: tea.KeyCtrlC})

	if cmd == nil {
		t.Errorf("Expected quit command, got nil")
		return
	}

	cmdOutput := cmd()
	if _, ok := cmdOutput.(tea.QuitMsg); !ok {
		t.Errorf("Expected quit command, got %v", cmdOutput)
	}
}

func TestModel_CreateGame(t *testing.T) {
	fixture := NewModelTestFixture(t)

	fixture.PressKeys(tea.KeyCtrlN)

	if !fixture.MockServerClient.CalledConnect {
		t.Errorf("Expected Connect to be called")
	}
	fixture.ExpectHeaderContains("Game code: 12345")
	fixture.ExpectHeaderDoesNotContain("Press n to create new multiplayer game, j to join party")
}

func TestModel_JoinPartyBackspace(t *testing.T) {
	fixture := NewModelTestFixture(t)
	fixture.PressKeys(tea.KeyCtrlJ)

	code := "123"
	for _, char := range code {
		fixture.Model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{char}})
	}
	fixture.ExpectHeaderContains("Enter game code: 123")

	fixture.PressKeys(tea.KeyBackspace)
	fixture.ExpectHeaderContains("Enter game code: 12")
	fixture.ExpectHeaderDoesNotContain("backspace")
	fixture.ExpectHeaderDoesNotContain("3")
}

func TestModel_JoinPartyFailed(t *testing.T) {
	fixture := NewModelTestFixture(t)

	fixture.PressKeys(tea.KeyCtrlJ)
	code := "54321"
	for _, char := range code {
		fixture.Model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{char}})
	}
	fixture.PressKeys(tea.KeyEnter)

	fixture.ExpectHeaderContains("No game found with code")
}

func TestModel_JoinPartyRetryAfterFailure(t *testing.T) {
	t.Skip("implement me")
}

func TestModel_SuccessfullyJoinedOthersGame(t *testing.T) {
	fixture := NewModelTestFixture(t)

	fixture.PressKeys(tea.KeyCtrlJ)

	fixture.ExpectHeaderContains("Enter game code: ")
	fixture.ExpectHeaderDoesNotContain("Press n to create new multiplayer game, j to join party")

	code := "12345"
	for _, char := range code {
		fixture.Model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{char}})
	}
	fixture.ExpectHeaderContains("Enter game code: 12345")

	fixture.PressKeys(tea.KeyEnter)
	if !fixture.MockServerClient.CalledConnect {
		t.Errorf("Expected Connect to be called")
	}
	fixture.ExpectHeaderContains("Successfully joined game")
}

func TestModel_PlayerJoinedMyGame(t *testing.T) {
	fixture := NewModelTestFixture(t)

	fixture.PressKeys(tea.KeyCtrlN)
	fixture.ExpectHeaderContains("Waiting for player to join...")
	if !fixture.MockServerClient.CalledListenForMessages {
		t.Errorf("Expected ListenForMessages to be called")
	}

	fixture.MockServerClient.PlayerJoined = true

	fixture.ExpectHeaderContains("Player joined game")
}

func TestModel_MoveAround(t *testing.T) {
	fixture := NewModelTestFixture(t)

	fixture.PressKeyAndExpectBoard(tea.KeyRight, `
  A   B   C   D
1 ┌───▲───┬───┐
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`)

	fixture.PressKeyAndExpectBoard(tea.KeyLeft, startingBoard)

	fixture.PressKeyAndExpectBoard(tea.KeyDown, `
  A   B   C   D
1 ┌───┬───┬───┐
  │   │   │   │
2 ▲───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`)

	fixture.PressKeyAndExpectBoard(tea.KeyUp, startingBoard)
}

func TestModel_MoveOffBoardUp(t *testing.T) {
	fixture := NewModelTestFixture(t)
	fixture.PressKeyAndExpectBoard(tea.KeyUp, startingBoard)
}

func TestModel_MoveOffBoardDown(t *testing.T) {
	fixture := NewModelTestFixture(t)
	fixture.PressKeys(tea.KeyDown, tea.KeyDown, tea.KeyDown, tea.KeyDown)
	fixture.ExpectBoard(`
  A   B   C   D
1 ┌───┬───┬───┐
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 ▲───┴───┴───┘
`)
}

func TestModel_MoveOffBoardRight(t *testing.T) {
	fixture := NewModelTestFixture(t)
	fixture.PressKeys(tea.KeyRight, tea.KeyRight, tea.KeyRight, tea.KeyRight)
	fixture.ExpectBoard(`
  A   B   C   D
1 ┌───┬───┬───▲
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`)
}

func TestModel_MoveOffBoardLeft(t *testing.T) {
	fixture := NewModelTestFixture(t)
	fixture.PressKeyAndExpectBoard(tea.KeyLeft, startingBoard)
}

func TestModel_IgnoreInvalidMoveLeft(t *testing.T) {
	fixture := NewModelTestFixture(t)
	fixture.PressKeys(tea.KeyEnter, tea.KeyRight, tea.KeyLeft)
	fixture.ExpectBoard(`
  A   B   C   D
1 ○───▲───┬───┐
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`)
}

func TestModel_IgnoreInvalidMoveRight(t *testing.T) {
	fixture := NewModelTestFixture(t)

	fixture.PressKeys(tea.KeyRight, tea.KeyRight, tea.KeyRight, tea.KeyEnter)
	fixture.PressKeys(tea.KeyLeft, tea.KeyRight)
	fixture.ExpectBoard(`
  A   B   C   D
1 ┌───┬───▲───○
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`)
}

func TestModel_IgnoreInvalidMoveUp(t *testing.T) {
	fixture := NewModelTestFixture(t)

	fixture.PressKeys(tea.KeyEnter, tea.KeyDown, tea.KeyUp)
	fixture.ExpectBoard(`
  A   B   C   D
1 ○───┬───┬───┐
  │   │   │   │
2 ▲───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`)
}

func TestModel_IgnoreInvalidMoveDown(t *testing.T) {
	fixture := NewModelTestFixture(t)

	fixture.PressKeys(tea.KeyDown, tea.KeyDown, tea.KeyDown, tea.KeyEnter)
	fixture.PressKeys(tea.KeyUp, tea.KeyDown)
	fixture.ExpectBoard(`
  A   B   C   D
1 ┌───┬───┬───┐
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ▲───┼───┼───┤
  │   │   │   │
4 ○───┴───┴───┘
`)
}

func TestModel_MoveOverPiece(t *testing.T) {
	fixture := NewModelTestFixture(t)

	fixture.PressKeys(tea.KeyRight, tea.KeyEnter)
	fixture.ExpectBoard(`
  A   B   C   D
1 ┌───○───┬───┐
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`)

	fixture.PressKeys(tea.KeyLeft, tea.KeyRight)
	fixture.ExpectBoard(`
  A   B   C   D
1 ┌───○───▲───┐
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`)

	fixture.PressKeys(tea.KeyLeft)
	fixture.ExpectBoard(`
  A   B   C   D
1 ▲───○───┬───┐
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`)

	fixture.PressKeys(tea.KeyRight, tea.KeyEnter, tea.KeyLeft, tea.KeyRight)
	fixture.ExpectBoard(`
  A   B   C   D
1 ┌───○───●───▲
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`)
	fixture.PressKeys(tea.KeyLeft)
	fixture.ExpectBoard(`
  A   B   C   D
1 ▲───○───●───┐
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`)
}

func TestModel_MoveOverLeftEdgePiece(t *testing.T) {
	fixture := NewModelTestFixture(t)

	fixture.PressKeys(tea.KeyEnter)
	fixture.ExpectBoard(`
  A   B   C   D
1 ○───┬───┬───┐
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`)

	fixture.PressKeys(tea.KeyRight, tea.KeyLeft)
	fixture.ExpectBoard(`
  A   B   C   D
1 ○───▲───┬───┐
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`)
}

func TestModel_PlaySimpleGame(t *testing.T) {
	fixture := NewModelTestFixture(t)

	fixture.PressKeyAndExpectBoard(tea.KeyEnter, `
  A   B   C   D
1 ○───┬───┬───┐
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`)

	fixture.PressKeys(tea.KeyRight)
	fixture.PressKeyAndExpectBoard(tea.KeyEnter, `
  A   B   C   D
1 ○───●───┬───┐
  │   │   │   │
2 ├───┼───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`)

	fixture.PressKeys(tea.KeyDown, tea.KeyEnter)
	fixture.ExpectBoard(`
  A   B   C   D
1 ○───●───┬───┐
  │   │   │   │
2 ├───○───┼───┤
  │   │   │   │
3 ├───┼───┼───┤
  │   │   │   │
4 └───┴───┴───┘
`)

	//	fixture.PressKeys(tea.KeyLeft, tea.KeyEnter)
	//	fixture.ExpectBoard(`
	//  A   B   C   D
	//1 ✘───●───┬───┐
	//  │   │   │   │
	//2 ●───○───┼───┤
	//  │   │   │   │
	//3 ├───┼───┼───┤
	//  │   │   │   │
	//4 └───┴───┴───┘
	//`)
}

type ModelTestFixture struct {
	T                *testing.T
	Model            *Model
	MockServerClient *MockServerClient
}

func NewModelTestFixture(t *testing.T) *ModelTestFixture {
	mockServerClient := NewMockServer()
	return &ModelTestFixture{
		T:                t,
		Model:            NewModel(4, mockServerClient),
		MockServerClient: mockServerClient,
	}
}

func (m *ModelTestFixture) ExpectHeader(expected string) {
	actual := m.Model.ViewHeader()
	if actual != expected {
		m.T.Errorf("Header incorrect. Expected %s, got %s", expected, actual)
	}
}

func (m *ModelTestFixture) ExpectHeaderContains(expected string) {
	actual := m.Model.ViewHeader()
	if !strings.Contains(actual, expected) {
		m.T.Errorf("Header incorrect. Expected %s, got %s", expected, actual)
	}
}

func (m *ModelTestFixture) ExpectHeaderDoesNotContain(expected string) {
	actual := m.Model.ViewHeader()
	if strings.Contains(actual, expected) {
		m.T.Errorf("Header incorrect. Expected not to contain %s, got %s", expected, actual)
	}
}

func (m *ModelTestFixture) ExpectBoard(expected string) {
	actual := m.Model.ViewBoard()
	if actual != expected {
		m.T.Errorf("Board incorrect. Expected %s, got %s", expected, actual)
	}
}

func (m *ModelTestFixture) PressKeyAndExpectBoard(key tea.KeyType, expected string) {
	m.PressKeys(key)
	m.ExpectBoard(expected)
}

func (m *ModelTestFixture) PressKeys(keys ...tea.KeyType) {
	for _, key := range keys {
		m.Model.Update(tea.KeyMsg{Type: key})
	}
}

type MockServerClient struct {
	CalledConnect           bool
	CalledListenForMessages bool
	PlayerJoined            bool
}

func NewMockServer() *MockServerClient {
	return &MockServerClient{}
}

func (m *MockServerClient) Connect() error {
	m.CalledConnect = true
	return nil
}

func (m *MockServerClient) CreateGame() (string, error) {
	return "12345", nil
}

func (m *MockServerClient) JoinGame(code string) error {
	if code != "12345" {
		return errors.New("invalid code")
	}

	return nil
}

func (m *MockServerClient) ListenForMessages() {
	m.CalledListenForMessages = true
}

func (m *MockServerClient) Matched() bool {
	return m.PlayerJoined
}
