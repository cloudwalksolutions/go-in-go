package server

import (
	"encoding/json"
)

// Response struct to represent server responses
type Response struct {
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

func (r Response) Bytes() []byte {
	b, _ := json.Marshal(r)
	return b
}

// Message struct to represent actions taken by the client during the game
type Message struct {
	Action  string          `json:"action,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

func (m Message) Bytes() []byte {
	b, _ := json.Marshal(m)
	return b
}

// GameCode struct to represent game codes
type GameCode struct {
	Code int `json:"code"`
}

func (g GameCode) Bytes() []byte {
	b, _ := json.Marshal(g)
	return b
}
