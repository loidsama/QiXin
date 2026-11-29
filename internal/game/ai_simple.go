package game

import (
	"math"
	"math/rand"
	"sort"
)

// SimpleAI provides a basic Go AI opponent
type SimpleAI struct {
	Difficulty int // 1-5
}

// NewSimpleAI creates a new simple AI
func NewSimpleAI(difficulty int) *SimpleAI {
	if difficulty < 1 {
		difficulty = 1
	}
	if difficulty > 5 {
		difficulty = 5
	}
	return &SimpleAI{Difficulty: difficulty}
}

type scoredMove struct {
	Point Point
	Score float64
}

// ShouldResign checks if the AI is losing badly enough to resign
func (ai *SimpleAI) ShouldResign(board *Board, color int) bool {
	bs, ws := board.Score()
	var myScore, oppScore float64
	if color == Black {
		myScore, oppScore = bs, ws
	} else {
		myScore, oppScore = ws, bs
	}

	// Count stones to see if game has progressed enough
	totalStones := 0
	for y := 0; y < board.Size; y++ {
		for x := 0; x < board.Size; x++ {
			if board.Grid[y][x] != Empty {
				totalStones++
			}
		}
	}

	// Don't resign in early game
	minMoves := board.Size * 2
	if board.MoveNum < minMoves {
		return false
	}

	// Resign if losing by more than 20% of board area
	boardArea := float64(board.Size * board.Size)
	threshold := boardArea * 0.20
	diff := oppScore - myScore

	// Also resign if opponent has >70% of stones on the board
	myStones := 0
	for y := 0; y < board.Size; y++ {
		for x := 0; x < board.Size; x++ {
			if board.Grid[y][x] == color {
				myStones++
			}
		}
	}
	if totalStones > minMoves && myStones < totalStones/5 {
		return true
	}

	return diff > threshold
}

// ShouldPass checks if the AI should pass (no meaningful moves left)
func (ai *SimpleAI) ShouldPass(board *Board, color int) bool {
	// Count how many empty spaces are contested vs clearly territory
	emptyCount := 0
	myTerritory := 0
	oppTerritory := 0
	neutral := 0

	visited := make([][]bool, board.Size)
	for i := range visited {
		visited[i] = make([]bool, board.Size)
	}

	for y := 0; y < board.Size; y++ {
		for x := 0; x < board.Size; x++ {
			if board.Grid[y][x] != Empty || visited[y][x] {
				continue
			}
			emptyCount++

			// Flood fill to find connected empty region
			region := make([]Point, 0)
			borders := make(map[int]bool)
			var fill func(Point)
			visitedLocal := make(map[Point]bool)
			fill = func(p Point) {
				if visitedLocal[p] || !board.InBounds(p.X, p.Y) {
					return
				}
				c := board.Grid[p.Y][p.X]
				if c != Empty {
					borders[c] = true
					return
				}
				visitedLocal[p] = true
				visited[p.Y][p.X] = true
				region = append(region, p)
				for _, n := range board.Neighbors(p) {
					fill(n)
				}
			}
			fill(Point{x, y})

			if borders[Black] && !borders[White] {
				myBlack := color == Black
				if myBlack {
					myTerritory += len(region)
				} else {
					oppTerritory += len(region)
				}
			} else if borders[White] && !borders[Black] {
				myWhite := color == White
				if myWhite {
					myTerritory += len(region)
				} else {
					oppTerritory += len(region)
				}
			} else {
				neutral += len(region)
			}
		}
	}

	// Pass if there are very few neutral (contested) empty points left
	return neutral <= 2 && board.MoveNum > board.Size*3
}

// GetMove returns the AI's chosen move
func (ai *SimpleAI) GetMove(board *Board, color int) *Point {
	// Check if AI should pass (endgame)
	if ai.ShouldPass(board, color) {
		return nil
	}

	validMoves := board.GetValidMoves(color)
	if len(validMoves) == 0 {
		return nil // pass
	}

	scored := make([]scoredMove, 0, len(validMoves))
	for _, move := range validMoves {
		score := ai.evaluateMove(board, move, color)
		scored = append(scored, scoredMove{move, score})
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	// If best move is terrible (all moves hurt us), pass instead
	if scored[0].Score < -8.0 {
		return nil
	}

	// Add randomness based on difficulty
	topN := ai.getTopN(len(scored))
	if topN > len(scored) {
		topN = len(scored)
	}

	chosen := scored[rand.Intn(topN)]
	return &chosen.Point
}

// GetTopMoves returns the top N heuristic candidate moves for local fallback analysis.
func (ai *SimpleAI) GetTopMoves(board *Board, color int, count int) []Point {
	validMoves := board.GetValidMoves(color)
	if len(validMoves) == 0 || count <= 0 {
		return nil
	}

	evalAI := &SimpleAI{Difficulty: 5}
	scored := make([]scoredMove, 0, len(validMoves))
	for _, move := range validMoves {
		score := evalAI.evaluateMove(board, move, color)
		scored = append(scored, scoredMove{move, score})
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	if count > len(scored) {
		count = len(scored)
	}
	result := make([]Point, 0, count)
	for i := 0; i < count; i++ {
		result = append(result, scored[i].Point)
	}
	return result
}

func (ai *SimpleAI) getTopN(total int) int {
	switch ai.Difficulty {
	case 1:
		return total // completely random from all moves
	case 2:
		return int(math.Max(float64(total)/2, 3))
	case 3:
		return int(math.Max(float64(total)/4, 2))
	case 4:
		return int(math.Max(float64(total)/8, 2))
	case 5:
		return 1 // always best move
	default:
		return 3
	}
}

func (ai *SimpleAI) evaluateMove(board *Board, move Point, color int) float64 {
	score := 0.0
	opp := Opponent(color)

	// Simulate the move
	clone := board.Clone()
	captured, err := clone.PlaceStone(move.X, move.Y, color)
	if err != nil {
		return -1000
	}

	// 1. Capture bonus (big reward)
	score += float64(len(captured)) * 10.0

	// 2. Check if this move puts opponent groups in atari
	for _, n := range clone.Neighbors(move) {
		if clone.Grid[n.Y][n.X] == opp {
			_, libs := clone.GetGroup(n)
			if libs == 1 {
				group, _ := clone.GetGroup(n)
				score += float64(len(group)) * 5.0 // threatening big groups is good
			} else if libs == 2 {
				score += 2.0
			}
		}
	}

	// 3. Avoid self-atari (placing a stone that immediately has 1 liberty)
	_, myLibs := clone.GetGroup(move)
	if myLibs == 1 {
		score -= 15.0
	} else if myLibs == 2 {
		score -= 2.0
	}
	score += float64(myLibs) * 0.5

	// 4. Connecting to friendly groups
	for _, n := range board.Neighbors(move) {
		if board.Grid[n.Y][n.X] == color {
			_, libs := board.GetGroup(n)
			if libs <= 2 {
				score += 6.0 // saving endangered groups
			} else {
				score += 1.0
			}
		}
	}

	// 5. Saving own groups from atari
	for _, n := range board.Neighbors(move) {
		if board.Grid[n.Y][n.X] == color {
			_, libsBefore := board.GetGroup(n)
			if libsBefore == 1 {
				// Check if move saves the group
				_, libsAfter := clone.GetGroup(n)
				if libsAfter > 1 {
					group, _ := board.GetGroup(n)
					score += float64(len(group)) * 8.0 // save big groups
				}
			}
		}
	}

	// 6. Center preference (slight)
	center := float64(board.Size-1) / 2.0
	dist := math.Abs(float64(move.X)-center) + math.Abs(float64(move.Y)-center)
	maxDist := center * 2
	score += (1.0 - dist/maxDist) * 2.0

	// 7. Edge avoidance in early game (first line is bad)
	if board.MoveNum < board.Size*2 {
		if move.X == 0 || move.X == board.Size-1 || move.Y == 0 || move.Y == board.Size-1 {
			score -= 3.0
		}
		// Second line also somewhat bad
		if move.X == 1 || move.X == board.Size-2 || move.Y == 1 || move.Y == board.Size-2 {
			score -= 1.0
		}
	}

	// 8. Star points are good opening moves
	if board.MoveNum < 6 {
		starPoints := getStarPoints(board.Size)
		for _, sp := range starPoints {
			if sp.X == move.X && sp.Y == move.Y {
				score += 3.0
				break
			}
		}
	}

	// 9. Penalize filling own eyes
	if ai.isEye(board, move, color) {
		score -= 20.0
	}

	// Apply difficulty scaling
	if ai.Difficulty <= 2 {
		score += rand.Float64() * 5.0
	}

	return score
}

func (ai *SimpleAI) isEye(board *Board, p Point, color int) bool {
	// A point is an eye if all neighbors are same color
	neighbors := board.Neighbors(p)
	for _, n := range neighbors {
		if board.Grid[n.Y][n.X] != color {
			return false
		}
	}

	// Also check diagonals for false eyes
	diags := []Point{{p.X - 1, p.Y - 1}, {p.X + 1, p.Y - 1}, {p.X - 1, p.Y + 1}, {p.X + 1, p.Y + 1}}
	oppCount := 0
	for _, d := range diags {
		if board.InBounds(d.X, d.Y) && board.Grid[d.Y][d.X] == Opponent(color) {
			oppCount++
		}
	}

	// Corner eyes need all diagonals, edge eyes can have 1 opponent
	onEdge := p.X == 0 || p.X == board.Size-1 || p.Y == 0 || p.Y == board.Size-1
	if onEdge {
		return oppCount == 0
	}
	return oppCount <= 1
}

func getStarPoints(size int) []Point {
	switch size {
	case 9:
		return []Point{
			{2, 2}, {6, 2}, {4, 4}, {2, 6}, {6, 6},
		}
	case 7:
		return []Point{
			{2, 2}, {4, 2}, {3, 3}, {2, 4}, {4, 4},
		}
	case 13:
		return []Point{
			{3, 3}, {9, 3}, {6, 6}, {3, 9}, {9, 9},
		}
	case 19:
		return []Point{
			{3, 3}, {9, 3}, {15, 3},
			{3, 9}, {9, 9}, {15, 9},
			{3, 15}, {9, 15}, {15, 15},
		}
	default:
		return []Point{{size / 2, size / 2}}
	}
}
