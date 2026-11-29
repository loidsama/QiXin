package game

import (
	"errors"
	"fmt"
)

// Stone colors
const (
	Empty = 0
	Black = 1
	White = 2
)

// Point represents a position on the board
type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Move represents a single move in the game
type Move struct {
	Point    Point   `json:"point"`
	Color    int     `json:"color"`
	IsPass   bool    `json:"isPass"`
	Captures []Point `json:"captures,omitempty"`
	MoveNum  int     `json:"moveNum"`
}

// EventType for structured event logging
type EventType string

const (
	EventMovePlayed   EventType = "MOVE_PLAYED"
	EventCapture      EventType = "CAPTURE"
	EventAtariWarning EventType = "ATARI_WARNING"
	EventKoStart      EventType = "KO_START"
	EventSkillCast    EventType = "SKILL_CAST"
	EventTurningPoint EventType = "TURNING_POINT"
	EventGameEnd      EventType = "GAME_END"
	EventPass         EventType = "PASS"
)

// GameEvent is a structured event for logging
type GameEvent struct {
	Type    EventType   `json:"type"`
	MoveNum int         `json:"moveNum"`
	Player  int         `json:"player"`
	Point   *Point      `json:"point,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}

// Board represents the Go board state
type Board struct {
	Size     int         `json:"size"`
	Grid     [][]int     `json:"grid"`
	Ko       *Point      `json:"ko,omitempty"`
	BlackCap int         `json:"blackCaptures"`
	WhiteCap int         `json:"whiteCaptures"`
	MoveNum  int         `json:"moveNum"`
	History  []Move      `json:"history"`
	LastMove *Point      `json:"lastMove,omitempty"`
	Events   []GameEvent `json:"events"`
}

// NewBoard creates a new empty board
func NewBoard(size int) *Board {
	grid := make([][]int, size)
	for i := range grid {
		grid[i] = make([]int, size)
	}
	return &Board{
		Size:    size,
		Grid:    grid,
		History: make([]Move, 0),
		Events:  make([]GameEvent, 0),
	}
}

// Clone creates a deep copy of the board
func (b *Board) Clone() *Board {
	nb := &Board{
		Size:     b.Size,
		Grid:     make([][]int, b.Size),
		BlackCap: b.BlackCap,
		WhiteCap: b.WhiteCap,
		MoveNum:  b.MoveNum,
		History:  make([]Move, len(b.History)),
		Events:   make([]GameEvent, len(b.Events)),
	}
	for i := range b.Grid {
		nb.Grid[i] = make([]int, b.Size)
		copy(nb.Grid[i], b.Grid[i])
	}
	copy(nb.History, b.History)
	copy(nb.Events, b.Events)
	if b.Ko != nil {
		ko := *b.Ko
		nb.Ko = &ko
	}
	if b.LastMove != nil {
		lm := *b.LastMove
		nb.LastMove = &lm
	}
	return nb
}

// InBounds checks if a position is within the board
func (b *Board) InBounds(x, y int) bool {
	return x >= 0 && x < b.Size && y >= 0 && y < b.Size
}

// GetAt returns the stone color at a position
func (b *Board) GetAt(x, y int) int {
	if !b.InBounds(x, y) {
		return -1
	}
	return b.Grid[y][x]
}

// Neighbors returns adjacent points within bounds
func (b *Board) Neighbors(p Point) []Point {
	dirs := [4]Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
	result := make([]Point, 0, 4)
	for _, d := range dirs {
		np := Point{p.X + d.X, p.Y + d.Y}
		if b.InBounds(np.X, np.Y) {
			result = append(result, np)
		}
	}
	return result
}

// GetGroup returns the group of connected stones and their liberty count
func (b *Board) GetGroup(p Point) (group []Point, liberties int) {
	color := b.Grid[p.Y][p.X]
	if color == Empty {
		return nil, 0
	}

	visited := make(map[Point]bool)
	libSet := make(map[Point]bool)

	var flood func(Point)
	flood = func(pt Point) {
		if visited[pt] {
			return
		}
		visited[pt] = true
		group = append(group, pt)

		for _, n := range b.Neighbors(pt) {
			c := b.Grid[n.Y][n.X]
			if c == color && !visited[n] {
				flood(n)
			} else if c == Empty {
				libSet[n] = true
			}
		}
	}
	flood(p)

	return group, len(libSet)
}

// Opponent returns the opposite color
func Opponent(color int) int {
	if color == Black {
		return White
	}
	return Black
}

// IsValidMove checks if placing a stone is legal
func (b *Board) IsValidMove(x, y, color int) bool {
	if !b.InBounds(x, y) || b.Grid[y][x] != Empty {
		return false
	}
	if b.Ko != nil && b.Ko.X == x && b.Ko.Y == y {
		return false
	}

	clone := b.Clone()
	clone.Grid[y][x] = color

	opp := Opponent(color)
	hasCapture := false
	for _, n := range clone.Neighbors(Point{x, y}) {
		if clone.Grid[n.Y][n.X] == opp {
			_, libs := clone.GetGroup(n)
			if libs == 0 {
				hasCapture = true
				break
			}
		}
	}

	if !hasCapture {
		_, libs := clone.GetGroup(Point{x, y})
		if libs == 0 {
			return false
		}
	}

	return true
}

// PlaceStone places a stone on the board and handles captures
func (b *Board) PlaceStone(x, y, color int) (captured []Point, err error) {
	if !b.InBounds(x, y) {
		return nil, errors.New("out of bounds")
	}
	if b.Grid[y][x] != Empty {
		return nil, errors.New("position already occupied")
	}
	if b.Ko != nil && b.Ko.X == x && b.Ko.Y == y {
		return nil, errors.New("ko violation")
	}

	b.Grid[y][x] = color

	opp := Opponent(color)
	captured = make([]Point, 0)
	capturedGroups := make(map[Point]bool)

	for _, n := range b.Neighbors(Point{x, y}) {
		if b.Grid[n.Y][n.X] == opp && !capturedGroups[n] {
			group, libs := b.GetGroup(n)
			if libs == 0 {
				for _, p := range group {
					captured = append(captured, p)
					capturedGroups[p] = true
					b.Grid[p.Y][p.X] = Empty
				}
			}
		}
	}

	// Check self-capture (suicide)
	if len(captured) == 0 {
		_, libs := b.GetGroup(Point{x, y})
		if libs == 0 {
			b.Grid[y][x] = Empty
			return nil, errors.New("suicide move is not allowed")
		}
	}

	// Update capture counts
	if color == Black {
		b.BlackCap += len(captured)
	} else {
		b.WhiteCap += len(captured)
	}

	// Ko detection
	b.Ko = nil
	if len(captured) == 1 {
		_, libs := b.GetGroup(Point{x, y})
		if libs == 1 {
			b.Ko = &captured[0]
		}
	}

	// Record move
	b.MoveNum++
	lm := Point{x, y}
	b.LastMove = &lm

	move := Move{
		Point:    Point{x, y},
		Color:    color,
		Captures: captured,
		MoveNum:  b.MoveNum,
	}
	b.History = append(b.History, move)

	// Generate events
	b.Events = append(b.Events, GameEvent{
		Type:    EventMovePlayed,
		MoveNum: b.MoveNum,
		Player:  color,
		Point:   &lm,
	})

	if len(captured) > 0 {
		b.Events = append(b.Events, GameEvent{
			Type:    EventCapture,
			MoveNum: b.MoveNum,
			Player:  color,
			Data:    map[string]int{"count": len(captured)},
			Message: fmt.Sprintf("captured %d stones", len(captured)),
		})
	}

	// Check atari warnings
	for _, n := range b.Neighbors(Point{x, y}) {
		c := b.Grid[n.Y][n.X]
		if c == Empty {
			continue
		}
		_, libs := b.GetGroup(n)
		if libs == 1 {
			msg := "your group is in atari!"
			if c != color {
				msg = "opponent group in atari!"
			}
			b.Events = append(b.Events, GameEvent{
				Type:    EventAtariWarning,
				MoveNum: b.MoveNum,
				Player:  c,
				Point:   &n,
				Message: msg,
			})
		}
	}

	if b.Ko != nil {
		b.Events = append(b.Events, GameEvent{
			Type:    EventKoStart,
			MoveNum: b.MoveNum,
			Player:  color,
			Point:   b.Ko,
			Message: "ko started",
		})
	}

	return captured, nil
}

// GetValidMoves returns all valid moves for the given color
func (b *Board) GetValidMoves(color int) []Point {
	var moves []Point
	for y := 0; y < b.Size; y++ {
		for x := 0; x < b.Size; x++ {
			if b.IsValidMove(x, y, color) {
				moves = append(moves, Point{x, y})
			}
		}
	}
	return moves
}

// Score calculates scores using Chinese rules (area scoring)
func (b *Board) Score() (blackScore, whiteScore float64) {
	counted := make([][]bool, b.Size)
	for i := range counted {
		counted[i] = make([]bool, b.Size)
	}

	var blackStones, whiteStones int
	var blackTerritory, whiteTerritory int

	for y := 0; y < b.Size; y++ {
		for x := 0; x < b.Size; x++ {
			if b.Grid[y][x] == Black {
				blackStones++
			} else if b.Grid[y][x] == White {
				whiteStones++
			}
		}
	}

	// Flood fill empty regions
	for y := 0; y < b.Size; y++ {
		for x := 0; x < b.Size; x++ {
			if b.Grid[y][x] != Empty || counted[y][x] {
				continue
			}
			region := make([]Point, 0)
			borders := make(map[int]bool)
			visited := make(map[Point]bool)

			var fill func(Point)
			fill = func(p Point) {
				if visited[p] || !b.InBounds(p.X, p.Y) {
					return
				}
				c := b.Grid[p.Y][p.X]
				if c != Empty {
					borders[c] = true
					return
				}
				visited[p] = true
				region = append(region, p)
				for _, n := range b.Neighbors(p) {
					fill(n)
				}
			}
			fill(Point{x, y})

			owner := 0
			if borders[Black] && !borders[White] {
				owner = Black
			} else if borders[White] && !borders[Black] {
				owner = White
			}
			for _, p := range region {
				counted[p.Y][p.X] = true
				if owner == Black {
					blackTerritory++
				} else if owner == White {
					whiteTerritory++
				}
			}
		}
	}

	blackScore = float64(blackStones + blackTerritory)
	whiteScore = float64(whiteStones+whiteTerritory) + 6.5 // komi
	return
}

// Undo removes the last move
func (b *Board) Undo() error {
	if len(b.History) == 0 {
		return errors.New("no moves to undo")
	}

	lastMove := b.History[len(b.History)-1]
	b.History = b.History[:len(b.History)-1]

	if lastMove.IsPass {
		b.MoveNum--
		return nil
	}

	b.Grid[lastMove.Point.Y][lastMove.Point.X] = Empty

	opp := Opponent(lastMove.Color)
	for _, p := range lastMove.Captures {
		b.Grid[p.Y][p.X] = opp
	}

	if lastMove.Color == Black {
		b.BlackCap -= len(lastMove.Captures)
	} else {
		b.WhiteCap -= len(lastMove.Captures)
	}

	b.MoveNum--
	b.Ko = nil
	b.LastMove = nil
	if len(b.History) > 0 {
		prev := b.History[len(b.History)-1]
		if !prev.IsPass {
			lm := prev.Point
			b.LastMove = &lm
		}
	}

	return nil
}

// GetBoardHash returns a hash string for board state comparison
func (b *Board) GetBoardHash() string {
	hash := ""
	for y := 0; y < b.Size; y++ {
		for x := 0; x < b.Size; x++ {
			hash += fmt.Sprintf("%d", b.Grid[y][x])
		}
	}
	return hash
}

// CountLiberties returns the number of liberties for a group at position
func (b *Board) CountLiberties(x, y int) int {
	if !b.InBounds(x, y) || b.Grid[y][x] == Empty {
		return 0
	}
	_, libs := b.GetGroup(Point{x, y})
	return libs
}
