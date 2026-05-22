package logic

import (
	"math"
)

func (b *Board) Evaluate(side int) int {
	score := 0
	for y := 0; y < 10; y++ {
		for x := 0; x < 9; x++ {
			p := b.GetPiece(x, y)
			if p.Type != Empty {
				val := PieceValues[p.Type]
				if p.Side == side {
					score += val
				} else {
					score -= val
				}
			}
		}
	}
	return score
}

func (b *Board) Minimax(depth int, alpha, beta int, maximizingPlayer bool, side int) (int, Move) {
	if depth == 0 {
		return b.Evaluate(side), Move{}
	}

	otherSide := Red
	if side == Red {
		otherSide = Black
	}

	currentSide := side
	if !maximizingPlayer {
		currentSide = otherSide
	}

	moves := b.GenerateAllMoves(currentSide)
	if len(moves) == 0 {
		if maximizingPlayer {
			return -1000000, Move{} // Lose
		} else {
			return 1000000, Move{} // Win
		}
	}

	bestMove := Move{}
	if maximizingPlayer {
		maxEval := math.MinInt32
		for _, move := range moves {
			captured := b.MakeMove(move)
			eval, _ := b.Minimax(depth-1, alpha, beta, false, side)
			b.UndoMove(move, captured)
			if eval > maxEval {
				maxEval = eval
				bestMove = move
			}
			alpha = max(alpha, eval)
			if beta <= alpha {
				break
			}
		}
		return maxEval, bestMove
	} else {
		minEval := math.MaxInt32
		for _, move := range moves {
			captured := b.MakeMove(move)
			eval, _ := b.Minimax(depth-1, alpha, beta, true, side)
			b.UndoMove(move, captured)
			if eval < minEval {
				minEval = eval
				bestMove = move
			}
			beta = min(beta, eval)
			if beta <= alpha {
				break
			}
		}
		return minEval, bestMove
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
