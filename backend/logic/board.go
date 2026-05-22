package logic

import (
	"fmt"
)

type Piece struct {
	Type int
	Side int
}

type Move struct {
	FromX, FromY int
	ToX, ToY     int
}

type Board [10][9]Piece

func NewBoard() Board {
	var b Board
	// Initialize Black (Top)
	b[0][0] = Piece{Chariot, Black}
	b[0][1] = Piece{Horse, Black}
	b[0][2] = Piece{Elephant, Black}
	b[0][3] = Piece{Advisor, Black}
	b[0][4] = Piece{King, Black}
	b[0][5] = Piece{Advisor, Black}
	b[0][6] = Piece{Elephant, Black}
	b[0][7] = Piece{Horse, Black}
	b[0][8] = Piece{Chariot, Black}
	b[2][1] = Piece{Cannon, Black}
	b[2][7] = Piece{Cannon, Black}
	b[3][0] = Piece{Soldier, Black}
	b[3][2] = Piece{Soldier, Black}
	b[3][4] = Piece{Soldier, Black}
	b[3][6] = Piece{Soldier, Black}
	b[3][8] = Piece{Soldier, Black}

	// Initialize Red (Bottom)
	b[9][0] = Piece{Chariot, Red}
	b[9][1] = Piece{Horse, Red}
	b[9][2] = Piece{Elephant, Red}
	b[9][3] = Piece{Advisor, Red}
	b[9][4] = Piece{King, Red}
	b[9][5] = Piece{Advisor, Red}
	b[9][6] = Piece{Elephant, Red}
	b[9][7] = Piece{Horse, Red}
	b[9][8] = Piece{Chariot, Red}
	b[7][1] = Piece{Cannon, Red}
	b[7][7] = Piece{Cannon, Red}
	b[6][0] = Piece{Soldier, Red}
	b[6][2] = Piece{Soldier, Red}
	b[6][4] = Piece{Soldier, Red}
	b[6][6] = Piece{Soldier, Red}
	b[6][8] = Piece{Soldier, Red}

	return b
}

func (b *Board) GetPiece(x, y int) Piece {
	if x < 0 || x >= 9 || y < 0 || y >= 10 {
		return Piece{Empty, 0}
	}
	return b[y][x]
}

func (b *Board) SetPiece(x, y int, p Piece) {
	if x >= 0 && x < 9 && y >= 0 && y < 10 {
		b[y][x] = p
	}
}

func (b *Board) MakeMove(m Move) Piece {
	captured := b.GetPiece(m.ToX, m.ToY)
	p := b.GetPiece(m.FromX, m.FromY)
	b.SetPiece(m.ToX, m.ToY, p)
	b.SetPiece(m.FromX, m.FromY, Piece{Empty, 0})
	return captured
}

func (b *Board) UndoMove(m Move, captured Piece) {
	p := b.GetPiece(m.ToX, m.ToY)
	b.SetPiece(m.FromX, m.FromY, p)
	b.SetPiece(m.ToX, m.ToY, captured)
}

func (b Board) String() string {
	res := ""
	for y := 0; y < 10; y++ {
		for x := 0; x < 9; x++ {
			p := b[y][x]
			if p.Type == Empty {
				res += ". "
			} else {
				char := " "
				switch p.Type {
				case King:
					char = "K"
				case Advisor:
					char = "A"
				case Elephant:
					char = "E"
				case Horse:
					char = "H"
				case Chariot:
					char = "R"
				case Cannon:
					char = "C"
				case Soldier:
					char = "P"
				}
				if p.Side == Black {
					res += fmt.Sprintf("%s ", char)
				} else {
					res += fmt.Sprintf("%s ", char) // Should distinguish case but keeping it simple for now
				}
			}
		}
		res += "\n"
	}
	return res
}
