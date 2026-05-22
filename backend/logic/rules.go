package logic

func (b *Board) IsLegalMove(m Move, side int) bool {
	p := b.GetPiece(m.FromX, m.FromY)
	if p.Side != side {
		return false
	}
	target := b.GetPiece(m.ToX, m.ToY)
	if target.Side == side {
		return false
	}

	dx := m.ToX - m.FromX
	dy := m.ToY - m.FromY
	absDx := abs(dx)
	absDy := abs(dy)

	switch p.Type {
	case King:
		if absDx+absDy != 1 {
			return false
		}
		// Must stay in palace
		if m.ToX < 3 || m.ToX > 5 {
			return false
		}
		if side == Black {
			if m.ToY < 0 || m.ToY > 2 {
				return false
			}
		} else {
			if m.ToY < 7 || m.ToY > 9 {
				return false
			}
		}
	case Advisor:
		if absDx != 1 || absDy != 1 {
			return false
		}
		if m.ToX < 3 || m.ToX > 5 {
			return false
		}
		if side == Black {
			if m.ToY < 0 || m.ToY > 2 {
				return false
			}
		} else {
			if m.ToY < 7 || m.ToY > 9 {
				return false
			}
		}
	case Elephant:
		if absDx != 2 || absDy != 2 {
			return false
		}
		// Cannot cross river
		if side == Black && m.ToY > 4 {
			return false
		}
		if side == Red && m.ToY < 5 {
			return false
		}
		// Elephant eye blocking
		if b.GetPiece(m.FromX+dx/2, m.FromY+dy/2).Type != Empty {
			return false
		}
	case Horse:
		if !((absDx == 1 && absDy == 2) || (absDx == 2 && absDy == 1)) {
			return false
		}
		// Horse leg blocking
		if absDx == 2 {
			if b.GetPiece(m.FromX+dx/2, m.FromY).Type != Empty {
				return false
			}
		} else {
			if b.GetPiece(m.FromX, m.FromY+dy/2).Type != Empty {
				return false
			}
		}
	case Chariot:
		if dx != 0 && dy != 0 {
			return false
		}
		if !b.isPathClear(m.FromX, m.FromY, m.ToX, m.ToY) {
			return false
		}
	case Cannon:
		if dx != 0 && dy != 0 {
			return false
		}
		count := b.countPathPieces(m.FromX, m.FromY, m.ToX, m.ToY)
		if target.Type == Empty {
			return count == 0
		} else {
			return count == 1
		}
	case Soldier:
		if side == Black {
			if dy < 0 {
				return false
			}
			if m.FromY <= 4 { // Before river
				return dx == 0 && dy == 1
			} else { // After river
				return (absDx == 1 && dy == 0) || (dx == 0 && dy == 1)
			}
		} else {
			if dy > 0 {
				return false
			}
			if m.FromY >= 5 { // Before river
				return dx == 0 && dy == -1
			} else { // After river
				return (absDx == 1 && dy == 0) || (dx == 0 && dy == -1)
			}
		}
	}

	// Flying General rule (Face-to-face King)
	// This usually checked after making move, but we can do a quick check here if it's a King move or Chariot move that might expose it?
	// Actually better to check IsInCheck(side) after move.

	return true
}

func (b *Board) isPathClear(x1, y1, x2, y2 int) bool {
	return b.countPathPieces(x1, y1, x2, y2) == 0
}

func (b *Board) countPathPieces(x1, y1, x2, y2 int) int {
	count := 0
	if x1 == x2 {
		minY, maxY := y1, y2
		if minY > maxY {
			minY, maxY = y2, y1
		}
		for y := minY + 1; y < maxY; y++ {
			if b.GetPiece(x1, y).Type != Empty {
				count++
			}
		}
	} else if y1 == y2 {
		minX, maxX := x1, x2
		if minX > maxX {
			minX, maxX = x2, x1
		}
		for x := minX + 1; x < maxX; x++ {
			if b.GetPiece(x, y1).Type != Empty {
				count++
			}
		}
	}
	return count
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func (b *Board) GenerateAllMoves(side int) []Move {
	moves := make([]Move, 0)
	for y := 0; y < 10; y++ {
		for x := 0; x < 9; x++ {
			p := b.GetPiece(x, y)
			if p.Side != side {
				continue
			}

			// Piece-specific target searching to avoid O(N^2) for each piece
			targets := make([][2]int, 0)
			switch p.Type {
			case King:
				offsets := [][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}}
				for _, o := range offsets {
					targets = append(targets, [2]int{x + o[0], y + o[1]})
				}
			case Advisor:
				offsets := [][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
				for _, o := range offsets {
					targets = append(targets, [2]int{x + o[0], y + o[1]})
				}
			case Elephant:
				offsets := [][2]int{{2, 2}, {2, -2}, {-2, 2}, {-2, -2}}
				for _, o := range offsets {
					targets = append(targets, [2]int{x + o[0], y + o[1]})
				}
			case Horse:
				offsets := [][2]int{{1, 2}, {1, -2}, {-1, 2}, {-1, -2}, {2, 1}, {2, -1}, {-2, 1}, {-2, -1}}
				for _, o := range offsets {
					targets = append(targets, [2]int{x + o[0], y + o[1]})
				}
			case Soldier:
				if side == Black {
					targets = append(targets, [2]int{x, y + 1})
					if y > 4 { // Crossed river
						targets = append(targets, [2]int{x + 1, y}, [2]int{x - 1, y})
					}
				} else {
					targets = append(targets, [2]int{x, y - 1})
					if y < 5 { // Crossed river
						targets = append(targets, [2]int{x + 1, y}, [2]int{x - 1, y})
					}
				}
			case Chariot, Cannon:
				// These pieces move in lines, we can still use the 90-square sweep or better, specific line sweep
				for i := 0; i < 9; i++ {
					targets = append(targets, [2]int{i, y})
				}
				for i := 0; i < 10; i++ {
					targets = append(targets, [2]int{x, i})
				}
			}

			for _, t := range targets {
				tx, ty := t[0], t[1]
				if tx < 0 || tx >= 9 || ty < 0 || ty >= 10 {
					continue
				}
				m := Move{x, y, tx, ty}
				if b.IsLegalMove(m, side) {
					captured := b.MakeMove(m)
					if !b.IsInCheck(side) {
						moves = append(moves, m)
					}
					b.UndoMove(m, captured)
				}
			}
		}
	}
	return moves
}

func (b *Board) IsInCheck(side int) bool {
	// Find King
	kx, ky := -1, -1
	for y := 0; y < 10; y++ {
		for x := 0; x < 9; x++ {
			p := b.GetPiece(x, y)
			if p.Type == King && p.Side == side {
				kx, ky = x, y
				break
			}
		}
	}
	if kx == -1 {
		return true // King captured? Should not happen in legal move search
	}

	otherSide := Red
	if side == Red {
		otherSide = Black
	}

	// Check if any opponent piece can capture King
	// Optimization: we don't need full IsLegalMove, just check if they can reach kx, ky
	for y := 0; y < 10; y++ {
		for x := 0; x < 9; x++ {
			p := b.GetPiece(x, y)
			if p.Side == otherSide {
				if b.IsLegalMove(Move{x, y, kx, ky}, otherSide) {
					return true
				}
			}
		}
	}

	// Flying General rule: Kings facing each other with no blocks
	otherKingX, otherKingY := -1, -1
	for y := 0; y < 10; y++ {
		for x := 0; x < 9; x++ {
			p := b.GetPiece(x, y)
			if p.Type == King && p.Side == otherSide {
				otherKingX, otherKingY = x, y
				break
			}
		}
	}
	if kx == otherKingX && b.isPathClear(kx, ky, otherKingX, otherKingY) {
		return true
	}

	return false
}
