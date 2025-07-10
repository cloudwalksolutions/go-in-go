package server

import (
	"encoding/json"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

func (s *Server) readMessage(conn *websocket.Conn) (int, Message, error) {
	messageType, msg, err := conn.ReadMessage()
	if err != nil {
		if websocket.IsUnexpectedCloseError(err) {
			log.Warn().
				Str("error", err.Error()).
				Msg("Connection closed")
		} else {
			log.Error().Err(err).Msg("Failed to read message")
		}
		return 0, Message{}, err
	}

	var m Message
	if err := json.Unmarshal(msg, &m); err != nil {
		log.Error().Err(err).
			Str("msg", string(msg)).
			Msg("Failed to unmarshal message")
		return 0, Message{}, err
	}

	return messageType, m, nil
}

func (s *Server) writeMessage(conn *websocket.Conn, messageType int, msg []byte) error {
	if err := conn.WriteMessage(messageType, msg); err != nil {
		log.Error().Err(err).
			Str("msg", string(msg)).
			Msg("Failed to write message")
		return err
	}

	return nil
}
