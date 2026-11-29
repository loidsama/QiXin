package game

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// GameMode represents the game mode
type GameMode string

const (
	ModeEducation GameMode = "education"
	ModeWanning   GameMode = "wanning"
)

// GameState represents the current state of the game
type GameState string

const (
	StatePlaying  GameState = "playing"
	StateFinished GameState = "finished"
	StateReview   GameState = "review"
)

// GameConfig holds game configuration
type GameConfig struct {
	Mode       GameMode `json:"mode"`
	BoardSize  int      `json:"boardSize"`
	Difficulty int      `json:"difficulty"`
	HintsOn    bool     `json:"hintsOn"`
}

// SkillState tracks a skill's runtime state
type SkillState struct {
	SkillID    string `json:"skillId"`
	Name       string `json:"name"`
	CostEnergy int    `json:"costEnergy"`
	Cooldown   int    `json:"cooldown"`
	MaxCD      int    `json:"maxCd"`
	UsesLeft   int    `json:"usesLeft"`
	MaxUses    int    `json:"maxUses"`
	VfxText    string `json:"vfxText"`
}

// Buff represents a temporary effect
type Buff struct {
	Type     string `json:"type"`
	Duration int    `json:"duration"`
	Value    int    `json:"value"`
}

// GameResult holds end-of-game results
type GameResult struct {
	Winner     int     `json:"winner"`
	BlackScore float64 `json:"blackScore"`
	WhiteScore float64 `json:"whiteScore"`
	Reason     string  `json:"reason"`
}

// MoveResult contains the result of a move
type MoveResult struct {
	Valid       bool        `json:"valid"`
	Captured    []Point     `json:"captured"`
	Events      []GameEvent `json:"events"`
	SkillEffect string      `json:"skillEffect,omitempty"`
}

// Game represents a complete game session
type Game struct {
	ID          string       `json:"id"`
	Config      GameConfig   `json:"config"`
	Board       *Board       `json:"board"`
	State       GameState    `json:"state"`
	CurrentTurn int          `json:"currentTurn"`
	PassCount   int          `json:"passCount"`
	StartTime   time.Time    `json:"startTime"`
	Result      *GameResult  `json:"result,omitempty"`

	// Wanning mode
	Energy     [3]int       `json:"energy"`
	Skills     []SkillState `json:"skills,omitempty"`
	Buffs      []Buff       `json:"buffs,omitempty"`
	DoubleMove bool         `json:"doubleMove"`
	IgnoreKo   bool         `json:"ignoreKo"`

	// Education mode
	HintsEnabled bool     `json:"hintsEnabled"`
	HintHistory  []string `json:"hintHistory,omitempty"`

	mu sync.Mutex
}

// NewGame creates a new game
func NewGame(config GameConfig) *Game {
	g := &Game{
		ID:          fmt.Sprintf("game_%d", time.Now().UnixNano()),
		Config:      config,
		Board:       NewBoard(config.BoardSize),
		State:       StatePlaying,
		CurrentTurn: Black,
		StartTime:   time.Now(),
		HintsEnabled: config.HintsOn,
	}

	if config.Mode == ModeWanning {
		g.Energy = [3]int{0, 3, 3}
		g.Skills = defaultSkills()
	}

	return g
}

func defaultSkills() []SkillState {
	return []SkillState{
		{
			SkillID:    "force_capture",
			Name:       "强制提子",
			CostEnergy: 5,
			Cooldown:   0,
			MaxCD:      4,
			UsesLeft:   99,
			MaxUses:    99,
			VfxText:    "⚡ 天罚降临！强制提子！",
		},
		{
			SkillID:    "double_move",
			Name:       "连击",
			CostEnergy: 8,
			Cooldown:   0,
			MaxCD:      6,
			UsesLeft:   99,
			MaxUses:    99,
			VfxText:    "🔥 连击！再来一手！",
		},
		{
			SkillID:    "ignore_ko",
			Name:       "无视打劫",
			CostEnergy: 3,
			Cooldown:   0,
			MaxCD:      8,
			UsesLeft:   1,
			MaxUses:    1,
			VfxText:    "💫 规则？我就是规则！",
		},
		{
			SkillID:    "qi_vision",
			Name:       "气数透视",
			CostEnergy: 2,
			Cooldown:   0,
			MaxCD:      3,
			UsesLeft:   99,
			MaxUses:    99,
			VfxText:    "👁️ 洞察万象！",
		},
		{
			SkillID:    "god_move",
			Name:       "神之一手",
			CostEnergy: 6,
			Cooldown:   0,
			MaxCD:      5,
			UsesLeft:   99,
			MaxUses:    99,
			VfxText:    "✨ 天降神手！",
		},
		{
			SkillID:    "undo_ticket",
			Name:       "悔棋券",
			CostEnergy: 1,
			Cooldown:   0,
			MaxCD:      0,
			UsesLeft:   3,
			MaxUses:    3,
			VfxText:    "⏪ 时光倒流！",
		},
	}
}

// MakeMove places a stone and handles game logic
func (g *Game) MakeMove(x, y int) (*MoveResult, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.State != StatePlaying {
		return nil, errors.New("game is not in playing state")
	}

	// Handle ignoreKo buff
	if g.IgnoreKo && g.Board.Ko != nil && g.Board.Ko.X == x && g.Board.Ko.Y == y {
		g.Board.Ko = nil
		g.IgnoreKo = false
	}

	prevEventCount := len(g.Board.Events)
	captured, err := g.Board.PlaceStone(x, y, g.CurrentTurn)
	if err != nil {
		return nil, err
	}

	newEvents := g.Board.Events[prevEventCount:]

	result := &MoveResult{
		Valid:    true,
		Captured: captured,
		Events:   newEvents,
	}

	// Wanning mode energy
	if g.Config.Mode == ModeWanning {
		g.Energy[g.CurrentTurn] += 1
		g.Energy[g.CurrentTurn] += len(captured)

		// Reduce cooldowns
		for i := range g.Skills {
			if g.Skills[i].Cooldown > 0 {
				g.Skills[i].Cooldown--
			}
		}

		// Update buffs
		newBuffs := make([]Buff, 0)
		for _, buff := range g.Buffs {
			buff.Duration--
			if buff.Duration > 0 {
				newBuffs = append(newBuffs, buff)
			}
		}
		g.Buffs = newBuffs
	}

	// Handle double move
	if g.DoubleMove {
		g.DoubleMove = false
		// Don't switch turn
	} else {
		g.CurrentTurn = Opponent(g.CurrentTurn)
	}
	g.PassCount = 0

	return result, nil
}

// Pass handles a pass move
func (g *Game) Pass() {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.PassCount++
	g.Board.MoveNum++
	g.Board.History = append(g.Board.History, Move{
		IsPass:  true,
		Color:   g.CurrentTurn,
		MoveNum: g.Board.MoveNum,
	})
	g.Board.Events = append(g.Board.Events, GameEvent{
		Type:    EventPass,
		MoveNum: g.Board.MoveNum,
		Player:  g.CurrentTurn,
	})

	g.CurrentTurn = Opponent(g.CurrentTurn)

	if g.PassCount >= 2 {
		g.endGame("double pass")
	}
}

// Resign handles a resignation
func (g *Game) Resign() *GameResult {
	g.mu.Lock()
	defer g.mu.Unlock()

	return g.resignInternal()
}

// resignInternal does the actual resign (must be called with lock held)
func (g *Game) resignInternal() *GameResult {
	winner := Opponent(g.CurrentTurn)
	bs, ws := g.Board.Score()
	g.State = StateFinished
	g.Result = &GameResult{
		Winner:     winner,
		BlackScore: bs,
		WhiteScore: ws,
		Reason:     "resignation",
	}

	g.Board.Events = append(g.Board.Events, GameEvent{
		Type:    EventGameEnd,
		MoveNum: g.Board.MoveNum,
		Player:  g.CurrentTurn,
		Message: fmt.Sprintf("game ended by resignation, Black: %.1f, White: %.1f", bs, ws),
	})

	return g.Result
}

// RequestScore allows the player to end the game and request scoring
// This is equivalent to both sides agreeing the game is over (like in tournaments)
func (g *Game) RequestScore() *GameResult {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.State != StatePlaying {
		return g.Result
	}

	g.endGame("score requested")
	return g.Result
}

// Undo undoes the last move
func (g *Game) Undo() error {
	g.mu.Lock()
	defer g.mu.Unlock()

	err := g.Board.Undo()
	if err != nil {
		return err
	}

	g.CurrentTurn = Opponent(g.CurrentTurn)
	g.PassCount = 0
	return nil
}

func (g *Game) endGame(reason string) {
	g.State = StateFinished
	bs, ws := g.Board.Score()
	winner := Black
	if ws > bs {
		winner = White
	}
	g.Result = &GameResult{
		Winner:     winner,
		BlackScore: bs,
		WhiteScore: ws,
		Reason:     reason,
	}
	g.Board.Events = append(g.Board.Events, GameEvent{
		Type:    EventGameEnd,
		MoveNum: g.Board.MoveNum,
		Message: fmt.Sprintf("game ended: %s, Black: %.1f, White: %.1f", reason, bs, ws),
	})
}

// GetGameState returns the full game state for the client
func (g *Game) GetGameState() map[string]interface{} {
	g.mu.Lock()
	defer g.mu.Unlock()

	state := map[string]interface{}{
		"id":          g.ID,
		"mode":        g.Config.Mode,
		"boardSize":   g.Config.BoardSize,
		"board":       g.Board.Grid,
		"currentTurn": g.CurrentTurn,
		"moveNumber":  g.Board.MoveNum,
		"blackCap":    g.Board.BlackCap,
		"whiteCap":    g.Board.WhiteCap,
		"lastMove":    g.Board.LastMove,
		"ko":          g.Board.Ko,
		"state":       g.State,
		"events":      g.Board.Events,
		"history":     g.Board.History,
	}

	if g.Config.Mode == ModeWanning {
		state["energy"] = g.Energy[Black]
		state["skills"] = g.Skills
		state["buffs"] = g.Buffs
	}

	if g.Result != nil {
		state["result"] = g.Result
	}

	return state
}

// CastSkill executes a skill in wanning mode
func (g *Game) CastSkill(skillID string, targetX, targetY int) (*MoveResult, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.Config.Mode != ModeWanning {
		return nil, errors.New("skills only available in wanning mode")
	}

	var skill *SkillState
	var skillIdx int
	for i, s := range g.Skills {
		if s.SkillID == skillID {
			skill = &g.Skills[i]
			skillIdx = i
			break
		}
	}
	if skill == nil {
		return nil, errors.New("skill not found")
	}

	if skill.Cooldown > 0 {
		return nil, fmt.Errorf("skill on cooldown: %d turns remaining", skill.Cooldown)
	}
	if skill.UsesLeft <= 0 {
		return nil, errors.New("no uses remaining")
	}
	if g.Energy[Black] < skill.CostEnergy {
		return nil, fmt.Errorf("not enough energy: need %d, have %d", skill.CostEnergy, g.Energy[Black])
	}

	// Deduct energy
	g.Energy[Black] -= skill.CostEnergy
	g.Skills[skillIdx].Cooldown = skill.MaxCD
	g.Skills[skillIdx].UsesLeft--

	result := &MoveResult{
		Valid:       true,
		SkillEffect: skill.VfxText,
	}

	// Execute skill effect
	switch skillID {
	case "force_capture":
		result.Captured = g.executeForceCapture(targetX, targetY)
	case "double_move":
		g.DoubleMove = true
	case "ignore_ko":
		g.IgnoreKo = true
	case "qi_vision":
		g.Buffs = append(g.Buffs, Buff{Type: "qi_vision", Duration: 3})
	case "god_move":
		// Handled by AI endpoint
	case "undo_ticket":
		if err := g.Board.Undo(); err == nil {
			g.CurrentTurn = Opponent(g.CurrentTurn)
		}
	}

	// Record skill event
	g.Board.Events = append(g.Board.Events, GameEvent{
		Type:    EventSkillCast,
		MoveNum: g.Board.MoveNum,
		Player:  Black,
		Message: skill.VfxText,
		Data:    map[string]string{"skillId": skillID},
	})

	return result, nil
}

func (g *Game) executeForceCapture(x, y int) []Point {
	if !g.Board.InBounds(x, y) || g.Board.Grid[y][x] != White {
		return nil
	}

	group, libs := g.Board.GetGroup(Point{x, y})
	if libs > 2 || len(group) > 6 {
		return nil
	}

	// Remove the group
	for _, p := range group {
		g.Board.Grid[p.Y][p.X] = Empty
	}
	g.Board.BlackCap += len(group)

	return group
}

// HasBuff checks if a specific buff is active
func (g *Game) HasBuff(buffType string) bool {
	for _, b := range g.Buffs {
		if b.Type == buffType {
			return true
		}
	}
	return false
}

// GetLibertyMap returns liberty counts for all groups (for qi_vision)
func (g *Game) GetLibertyMap() map[string]int {
	libMap := make(map[string]int)
	visited := make(map[Point]bool)

	for y := 0; y < g.Board.Size; y++ {
		for x := 0; x < g.Board.Size; x++ {
			p := Point{x, y}
			if g.Board.Grid[y][x] == Empty || visited[p] {
				continue
			}
			group, libs := g.Board.GetGroup(p)
			for _, gp := range group {
				visited[gp] = true
				key := fmt.Sprintf("%d,%d", gp.X, gp.Y)
				libMap[key] = libs
			}
		}
	}
	return libMap
}

// ClearAICaches clears any cached LLM hint history stored on the game session.
func (g *Game) ClearAICaches() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.HintHistory = nil
}
