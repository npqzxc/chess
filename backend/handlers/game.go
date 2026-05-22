package handlers

import (
	"encoding/json"
	"net/http"
	"xiangqi-backend/db"
	"xiangqi-backend/logic"
	"xiangqi-backend/models"

	"github.com/gin-gonic/gin"
)

func NewGame(c *gin.Context) {
	board := logic.NewBoard()
	boardData, _ := json.Marshal(board)

	game := models.Game{
		Board:  string(boardData),
		Status: "playing",
		Turn:   logic.Red, // Human starts
	}
	db.DB.Create(&game)
	c.JSON(http.StatusOK, game)
}

func GetGame(c *gin.Context) {
	id := c.Param("id")
	var game models.Game
	if err := db.DB.First(&game, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Game not found"})
		return
	}
	c.JSON(http.StatusOK, game)
}

func MakeMove(c *gin.Context) {
	id := c.Param("id")
	var move logic.Move
	if err := c.ShouldBindJSON(&move); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid move format"})
		return
	}

	var game models.Game
	if err := db.DB.First(&game, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Game not found"})
		return
	}

	board, _ := game.GetBoard()

	// 1. Human Move (Red)
	if !board.IsLegalMove(move, logic.Red) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "此步不符合象棋规则，请重新走棋"})
		return
	}
	board.MakeMove(move)

	// Check if human move won
	if len(board.GenerateAllMoves(logic.Black)) == 0 {
		game.Status = "finished"
		game.Winner = logic.Red
		game.SetBoard(board)
		db.DB.Save(&game)
		c.JSON(http.StatusOK, game)
		return
	}

	// 2. AI Move (Black)
	aiMoves := board.GenerateAllMoves(logic.Black)
	if len(aiMoves) == 0 {
		game.Status = "finished"
		game.Winner = logic.Red
		game.SetBoard(board)
		db.DB.Save(&game)
		c.JSON(http.StatusOK, game)
		return
	}

	// depth=3 for a reasonable response time
	_, aiMove := board.Minimax(3, -1000000, 1000000, true, logic.Black)
	board.MakeMove(aiMove)

	// Check if AI move won
	if len(board.GenerateAllMoves(logic.Red)) == 0 {
		game.Status = "finished"
		game.Winner = logic.Black
	}

	game.SetBoard(board)
	db.DB.Save(&game)
	c.JSON(http.StatusOK, game)
}
