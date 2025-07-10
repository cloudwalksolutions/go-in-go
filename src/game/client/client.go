package serverclient

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
	"github.com/theboarderline/operators/src/golang/games/go-in-go/src/server"
)

type ServerClient interface {
	Connect() error
	CreateGame() (string, error)
	JoinGame(code string) error
	ListenForMessages()
	Matched() bool
}

type serverClientImpl struct {
	addr    string
	conn    *websocket.Conn
	matched bool
}

func NewServerClient(addr string) ServerClient {
	if addr == "" {
		addr = "ws://localhost:8000"
	}

	log.Debug().Str("addr", addr).Msg("Server Client Address")
	return &serverClientImpl{addr: addr}
}

func (m *serverClientImpl) Connect() error {
	log.Debug().
		Str("addr", m.addr).
		Str("url", m.formatURL("game")).
		Msg("Connecting to server")

	conn, _, err := websocket.DefaultDialer.Dial(m.formatURL("game"), nil)
	if err != nil {
		log.Error().Err(err).Msg("Failed to connect to server")
		return err
	}

	m.conn = conn
	return nil
}

func (m *serverClientImpl) CreateGame() (string, error) {
	log.Debug().Msg("Creating game")

	createMsg := server.Message{Action: "createGame"}
	if err := m.conn.WriteMessage(websocket.TextMessage, createMsg.Bytes()); err != nil {
		log.Error().Err(err).
			Str("msg", string(createMsg.Bytes())).
			Msg("Failed to write create game message")
		return "", err
	}

	_, msg, err := m.conn.ReadMessage()
	if err != nil {
		log.Error().Err(err).
			Str("msg", string(msg)).
			Msg("Failed to read message after creating game")
		return "", err
	}

	var res server.GameCode
	if err := json.Unmarshal(msg, &res); err != nil {
		log.Error().Err(err).
			Str("msg", string(msg)).
			Msg("Failed to unmarshal")
		return "", err
	}

	log.Debug().Str("code", fmt.Sprint(res.Code)).Msg("Game created")
	return fmt.Sprint(res.Code), nil
}

func (m *serverClientImpl) JoinGame(code string) error {
	log.Debug().Str("code", code).Msg("Joining game")

	joinMsg := server.Message{
		Action:  "joinGame",
		Payload: json.RawMessage(fmt.Sprintf(`{"code": %s}`, code)),
	}

	if err := m.conn.WriteMessage(websocket.TextMessage, joinMsg.Bytes()); err != nil {
		log.Error().Err(err).
			Str("msg", string(joinMsg.Bytes())).
			Msg("Failed to write join game message")
		return err
	}

	_, msg, err := m.conn.ReadMessage()
	if err != nil {
		log.Error().Err(err).
			Str("msg", string(msg)).
			Msg("Failed to read message")
		return err
	}

	var res server.Response
	if err := json.Unmarshal(msg, &res); err != nil {
		log.Error().Err(err).
			Str("msg", string(msg)).
			Msg("Failed to unmarshal")
		return errors.New("failed to unmarshal")
	}

	log.Debug().Str("msg", res.Message).Msg("Joined game")
	return nil
}

func (m *serverClientImpl) ListenForMessages() {
	go func() {
		for {
			_, msg, err := m.conn.ReadMessage()
			if err != nil {
				log.Error().Err(err).
					Str("msg", string(msg)).
					Msg("Failed to read message")
				return
			}

			var res server.Response
			if err := json.Unmarshal(msg, &res); err != nil {
				log.Error().Err(err).
					Str("msg", string(msg)).
					Msg("Failed to unmarshal")
				return
			}

			log.Debug().Str("msg", res.Message).Msg("Received message")
			if res.Message == "game joined" {
				m.matched = true
			}
		}
	}()
}

func (m *serverClientImpl) Matched() bool {
	return m.matched
}

func (m *serverClientImpl) formatURL(path string) string {
	return fmt.Sprintf("%s/%s", m.addr, path)
}
