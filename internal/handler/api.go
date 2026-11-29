package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"qixin/internal/ai"
	"qixin/internal/game"
	"strings"
	"sync"
)

// Handler manages all HTTP API endpoints.
type Handler struct {
	games    map[string]*game.Game
	aiClient *ai.Client
	simpleAI map[string]*game.SimpleAI
	mu       sync.RWMutex
}

// NewHandler creates a new API handler with an unconfigured AI client.
func NewHandler() *Handler {
	return &Handler{
		games:    make(map[string]*game.Game),
		aiClient: ai.NewClient(),
		simpleAI: make(map[string]*game.SimpleAI),
	}
}

// ConfigureAI configures the runtime AI client in memory.
func (h *Handler) ConfigureAI(cfg ai.ProviderConfig) (ai.ConfigStatus, error) {
	return h.aiClient.Configure(cfg)
}

// APIResponse is a standard API response.
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func setNoCacheHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
}

func writeJSON(w http.ResponseWriter, status int, resp APIResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(resp)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, APIResponse{Success: false, Error: msg})
}

func writeSuccess(w http.ResponseWriter, data interface{}) {
	writeJSON(w, http.StatusOK, APIResponse{Success: true, Data: data})
}

// RegisterRoutes registers all API routes on the given mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// Game routes
	mux.HandleFunc("POST /api/game/new", h.handleNewGame)
	mux.HandleFunc("POST /api/game/move", h.handleMove)
	mux.HandleFunc("POST /api/game/pass", h.handlePass)
	mux.HandleFunc("POST /api/game/resign", h.handleResign)
	mux.HandleFunc("POST /api/game/undo", h.handleUndo)
	mux.HandleFunc("GET /api/game/state", h.handleGetState)
	mux.HandleFunc("POST /api/game/score", h.handleScore)
	mux.HandleFunc("POST /api/game/end", h.handleEndGame)

	// AI routes
	mux.HandleFunc("POST /api/ai/hint", h.handleAIHint)
	mux.HandleFunc("POST /api/ai/review", h.handleAIReview)
	mux.HandleFunc("POST /api/ai/analyze", h.handleAIAnalyze)
	mux.HandleFunc("POST /api/ai/move", h.handleAIMove)

	// AI API configuration & zero-residual deletion routes
	mux.HandleFunc("GET /api/config/ai", h.handleGetAIConfig)
	mux.HandleFunc("POST /api/config/ai", h.handleSetAIConfig)
	mux.HandleFunc("DELETE /api/config/ai", h.handleDeleteAIConfig)
	mux.HandleFunc("POST /api/config/ai/test", h.handleTestAIConfig)

	// Skill routes
	mux.HandleFunc("POST /api/skill/cast", h.handleSkillCast)
	mux.HandleFunc("GET /api/skill/liberties", h.handleGetLiberties)

	// CORS preflight
	mux.HandleFunc("OPTIONS /api/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.WriteHeader(http.StatusOK)
	})
}

func (h *Handler) getGame(gameID string) *game.Game {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.games[gameID]
}

// ========== AI Config Endpoints ==========

func (h *Handler) handleGetAIConfig(w http.ResponseWriter, r *http.Request) {
	setNoCacheHeaders(w)
	writeSuccess(w, h.aiClient.Status())
}

func (h *Handler) handleSetAIConfig(w http.ResponseWriter, r *http.Request) {
	setNoCacheHeaders(w)
	var req ai.ProviderConfig
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求体格式无效")
		return
	}

	status, err := h.aiClient.Configure(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeSuccess(w, status)
}

func (h *Handler) handleDeleteAIConfig(w http.ResponseWriter, r *http.Request) {
	setNoCacheHeaders(w)

	// 1. Wipe in-memory credentials, reset transport & close idle connections
	status := h.aiClient.Clear()

	// 2. Purge any cached AI hints across all active games
	h.mu.RLock()
	for _, g := range h.games {
		g.ClearAICaches()
	}
	h.mu.RUnlock()

	writeSuccess(w, map[string]interface{}{
		"cleared": true,
		"status":  status,
	})
}

func (h *Handler) handleTestAIConfig(w http.ResponseWriter, r *http.Request) {
	setNoCacheHeaders(w)
	var req ai.ProviderConfig
	// Empty body means test the currently saved runtime config
	_ = json.NewDecoder(r.Body).Decode(&req)

	var override *ai.ProviderConfig
	if req.Provider != "" || req.Protocol != "" || req.BaseURL != "" || req.Model != "" || req.APIKey != "" {
		override = &req
	}

	reply, latencyMs, err := h.aiClient.TestConnection(override)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeSuccess(w, map[string]interface{}{
		"ok":        true,
		"reply":     reply,
		"latencyMs": latencyMs,
	})
}

// ========== Game Endpoints ==========

func (h *Handler) handleNewGame(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode       string `json:"mode"`
		BoardSize  int    `json:"boardSize"`
		Difficulty int    `json:"difficulty"`
		HintsOn    bool   `json:"hintsOn"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.BoardSize != 7 && req.BoardSize != 9 && req.BoardSize != 13 {
		req.BoardSize = 9
	}
	if req.Difficulty < 1 || req.Difficulty > 5 {
		req.Difficulty = 3
	}

	mode := game.ModeEducation
	if req.Mode == "wanning" {
		mode = game.ModeWanning
	}

	config := game.GameConfig{
		Mode:       mode,
		BoardSize:  req.BoardSize,
		Difficulty: req.Difficulty,
		HintsOn:    req.HintsOn,
	}

	g := game.NewGame(config)

	h.mu.Lock()
	h.games[g.ID] = g
	h.simpleAI[g.ID] = game.NewSimpleAI(req.Difficulty)
	h.mu.Unlock()

	writeSuccess(w, g.GetGameState())
}

func (h *Handler) handleMove(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GameID string `json:"gameId"`
		X      int    `json:"x"`
		Y      int    `json:"y"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	g := h.getGame(req.GameID)
	if g == nil {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	result, err := g.MakeMove(req.X, req.Y)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	response := map[string]interface{}{
		"moveResult": result,
		"gameState":  g.GetGameState(),
	}

	writeSuccess(w, response)
}

func (h *Handler) handlePass(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GameID string `json:"gameId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	g := h.getGame(req.GameID)
	if g == nil {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	g.Pass()
	writeSuccess(w, g.GetGameState())
}

func (h *Handler) handleResign(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GameID string `json:"gameId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	g := h.getGame(req.GameID)
	if g == nil {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	result := g.Resign()
	writeSuccess(w, map[string]interface{}{
		"result":    result,
		"gameState": g.GetGameState(),
	})
}

func (h *Handler) handleUndo(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GameID string `json:"gameId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	g := h.getGame(req.GameID)
	if g == nil {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	if err := g.Undo(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeSuccess(w, g.GetGameState())
}

func (h *Handler) handleGetState(w http.ResponseWriter, r *http.Request) {
	gameID := r.URL.Query().Get("gameId")
	g := h.getGame(gameID)
	if g == nil {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	writeSuccess(w, g.GetGameState())
}

func (h *Handler) handleScore(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GameID string `json:"gameId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	g := h.getGame(req.GameID)
	if g == nil {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	bs, ws := g.Board.Score()
	writeSuccess(w, map[string]interface{}{
		"blackScore": bs,
		"whiteScore": ws,
	})
}

func (h *Handler) handleEndGame(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GameID string `json:"gameId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	g := h.getGame(req.GameID)
	if g == nil {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	result := g.RequestScore()
	writeSuccess(w, map[string]interface{}{
		"result":    result,
		"gameState": g.GetGameState(),
	})
}

// ========== AI Endpoints ==========

func (h *Handler) handleAIMove(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GameID string `json:"gameId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	g := h.getGame(req.GameID)
	if g == nil {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	h.mu.RLock()
	simAI := h.simpleAI[req.GameID]
	h.mu.RUnlock()

	if simAI == nil {
		writeError(w, http.StatusInternalServerError, "AI not initialized")
		return
	}

	// Check if AI should resign (losing badly)
	if simAI.ShouldResign(g.Board, g.CurrentTurn) {
		gResult := g.Resign()
		writeSuccess(w, map[string]interface{}{
			"resign":    true,
			"result":    gResult,
			"gameState": g.GetGameState(),
		})
		return
	}

	move := simAI.GetMove(g.Board, g.CurrentTurn)
	if move == nil {
		g.Pass()
		writeSuccess(w, map[string]interface{}{
			"pass":      true,
			"gameState": g.GetGameState(),
		})
		return
	}

	result, err := g.MakeMove(move.X, move.Y)
	if err != nil {
		g.Pass()
		writeSuccess(w, map[string]interface{}{
			"pass":      true,
			"gameState": g.GetGameState(),
		})
		return
	}

	writeSuccess(w, map[string]interface{}{
		"move":       move,
		"moveResult": result,
		"gameState":  g.GetGameState(),
	})
}

func (h *Handler) handleAIHint(w http.ResponseWriter, r *http.Request) {
	setNoCacheHeaders(w)
	var req struct {
		GameID string `json:"gameId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	g := h.getGame(req.GameID)
	if g == nil {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	boardStr := ai.FormatBoardForAI(g.Board.Grid)

	// Format recent moves
	var moves []string
	startIdx := 0
	if len(g.Board.History) > 5 {
		startIdx = len(g.Board.History) - 5
	}
	for _, m := range g.Board.History[startIdx:] {
		if m.IsPass {
			moves = append(moves, "Pass")
		} else {
			color := "黑"
			if m.Color == game.White {
				color = "白"
			}
			moves = append(moves, fmt.Sprintf("%s(%d,%d)", color, m.Point.X, m.Point.Y))
		}
	}

	currentPlayer := "黑"
	if g.CurrentTurn == game.White {
		currentPlayer = "白"
	}

	source := "llm"
	hint, err := h.aiClient.GetHint(boardStr, strings.Join(moves, ", "), currentPlayer)
	if err != nil {
		source = "local"
		hint = generateSimpleHint(g)
	}

	writeSuccess(w, map[string]interface{}{
		"hint":          hint,
		"source":        source,
		"apiConfigured": h.aiClient.IsConfigured(),
	})
}

func (h *Handler) handleAIReview(w http.ResponseWriter, r *http.Request) {
	setNoCacheHeaders(w)
	var req struct {
		GameID string `json:"gameId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	g := h.getGame(req.GameID)
	if g == nil {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	// Format move history
	var moves []string
	for _, m := range g.Board.History {
		if m.IsPass {
			moves = append(moves, "Pass")
		} else {
			color := "黑"
			if m.Color == game.White {
				color = "白"
			}
			moves = append(moves, fmt.Sprintf("%s(%d,%d)", color, m.Point.X, m.Point.Y))
		}
	}

	// Format events
	var events []string
	for _, e := range g.Board.Events {
		if e.Type == game.EventCapture || e.Type == game.EventAtariWarning || e.Type == game.EventTurningPoint {
			events = append(events, fmt.Sprintf("[%s] %s", e.Type, e.Message))
		}
	}

	bs, ws := g.Board.Score()

	source := "llm"
	review, err := h.aiClient.GetReview(
		g.Config.BoardSize,
		strings.Join(moves, ", "),
		strings.Join(events, "; "),
		bs, ws,
	)
	if err != nil {
		source = "local"
		review = fmt.Sprintf("本局黑棋 %.1f 目，白棋 %.1f 目。共行棋 %d 手，黑方提子 %d 枚，白方提子 %d 枚。（配置 AI API 后可获取深度复盘点评）",
			bs, ws, g.Board.MoveNum, g.Board.BlackCap, g.Board.WhiteCap)
	}

	writeSuccess(w, map[string]interface{}{
		"review":        review,
		"blackScore":    bs,
		"whiteScore":    ws,
		"source":        source,
		"apiConfigured": h.aiClient.IsConfigured(),
	})
}

func (h *Handler) handleAIAnalyze(w http.ResponseWriter, r *http.Request) {
	setNoCacheHeaders(w)
	var req struct {
		GameID string `json:"gameId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	g := h.getGame(req.GameID)
	if g == nil {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	boardStr := ai.FormatBoardForAI(g.Board.Grid)
	currentPlayer := "黑"
	if g.CurrentTurn == game.White {
		currentPlayer = "白"
	}

	if h.aiClient.IsConfigured() {
		analysis, err := h.aiClient.GetMoveAnalysis(boardStr, g.Config.BoardSize, currentPlayer)
		if err == nil {
			cleaned := ai.CleanJSONResponse(analysis)
			var parsed interface{}
			if err := json.Unmarshal([]byte(cleaned), &parsed); err == nil {
				writeSuccess(w, map[string]interface{}{
					"analysis":      parsed,
					"source":        "llm",
					"apiConfigured": true,
				})
				return
			}
			writeSuccess(w, map[string]interface{}{
				"analysis":      analysis,
				"source":        "llm",
				"apiConfigured": true,
			})
			return
		}
	}

	// Local heuristic fallback when AI API is not configured or temporarily unavailable
	fallback := generateLocalAnalysis(g)
	writeSuccess(w, map[string]interface{}{
		"analysis":      fallback,
		"source":        "local",
		"apiConfigured": h.aiClient.IsConfigured(),
	})
}

// ========== Skill Endpoints ==========

func (h *Handler) handleSkillCast(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GameID  string `json:"gameId"`
		SkillID string `json:"skillId"`
		TargetX int    `json:"targetX"`
		TargetY int    `json:"targetY"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	g := h.getGame(req.GameID)
	if g == nil {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	result, err := g.CastSkill(req.SkillID, req.TargetX, req.TargetY)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeSuccess(w, map[string]interface{}{
		"skillResult": result,
		"gameState":   g.GetGameState(),
	})
}

func (h *Handler) handleGetLiberties(w http.ResponseWriter, r *http.Request) {
	gameID := r.URL.Query().Get("gameId")
	g := h.getGame(gameID)
	if g == nil {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	libMap := g.GetLibertyMap()
	writeSuccess(w, libMap)
}

// generateSimpleHint provides a fallback hint when AI API is not configured.
func generateSimpleHint(g *game.Game) string {
	board := g.Board

	// Check for immediate threats
	for y := 0; y < board.Size; y++ {
		for x := 0; x < board.Size; x++ {
			if board.Grid[y][x] == g.CurrentTurn {
				_, libs := board.GetGroup(game.Point{X: x, Y: y})
				if libs == 1 {
					return "注意！你有棋块只剩一气，请立即补气或逃跑。"
				}
			}
		}
	}

	// Check for capture opportunities
	opp := game.Opponent(g.CurrentTurn)
	for y := 0; y < board.Size; y++ {
		for x := 0; x < board.Size; x++ {
			if board.Grid[y][x] == opp {
				_, libs := board.GetGroup(game.Point{X: x, Y: y})
				if libs == 1 {
					return "对手有棋块只剩一气，可以考虑吃子！"
				}
			}
		}
	}

	if board.MoveNum < 5 {
		return "开局阶段，建议在星位或三三位附近落子，占据棋盘的关键位置。"
	}

	return "观察双方棋块的连接状态，寻找断点或补强自己的弱点。"
}

// generateLocalAnalysis builds a heuristic position analysis when LLM is unavailable.
func generateLocalAnalysis(g *game.Game) map[string]interface{} {
	bs, ws := g.Board.Score()
	assessment := fmt.Sprintf("本地引擎评估：当前黑 %.1f 目 vs 白 %.1f 目（配置 AI API 可获得自然语言深度点评）", bs, ws)

	sim := game.NewSimpleAI(5)
	topMoves := sim.GetTopMoves(g.Board, g.CurrentTurn, 2)
	suggestions := make([]map[string]interface{}, 0, len(topMoves))
	for i, pt := range topMoves {
		reason := "本地启发式首选要点"
		if i > 0 {
			reason = "本地启发式备选要点"
		}
		suggestions = append(suggestions, map[string]interface{}{
			"x":      pt.X,
			"y":      pt.Y,
			"reason": reason,
		})
	}

	return map[string]interface{}{
		"assessment":  assessment,
		"suggestions": suggestions,
		"risk":        generateSimpleHint(g),
	}
}
