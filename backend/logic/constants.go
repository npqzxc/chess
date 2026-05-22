package logic

const (
	Empty = 0
)

// Piece types
const (
	King = iota + 1
	Advisor
	Elephant
	Horse
	Chariot
	Cannon
	Soldier
)

// Sides
const (
	Red   = 1 // Usually bottom
	Black = 2 // Usually top
)

// Piece values for evaluation
var PieceValues = map[int]int{
	King:     10000,
	Advisor:  200,
	Elephant: 200,
	Horse:    400,
	Chariot:  900,
	Cannon:   450,
	Soldier:  100,
}
