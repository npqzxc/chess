package models

import (
	"encoding/json"
	"xiangqi-backend/logic"

	"gorm.io/gorm"
)

type Game struct {
	gorm.Model
	Board  string `json:"board"`  // Current board in JSON format
	Status string `json:"status"` // "playing", "finished"
	Turn   int    `json:"turn"`   // Red (1) or Black (2)
	Winner int    `json:"winner"` // 0 if none
}

func (g *Game) GetBoard() (logic.Board, error) {
	var b logic.Board
	err := json.Unmarshal([]byte(g.Board), &b)
	return b, err
}

func (g *Game) SetBoard(b logic.Board) error {
	data, err := json.Marshal(b)
	if err == nil {
		g.Board = string(data)
	}
	return err
}
