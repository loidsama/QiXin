package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAIConfigLifecycleAndZeroResidualDelete(t *testing.T) {
	h := NewHandler()
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	// 1. Initially unconfigured
	req := httptest.NewRequest("GET", "/api/config/ai", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/config/ai status=%d", rec.Code)
	}
	if !strings.Contains(rec.Header().Get("Cache-Control"), "no-store") {
		t.Fatalf("missing no-store Cache-Control header: %q", rec.Header().Get("Cache-Control"))
	}

	// 2. Configure an API provider
	cfgBody := `{"provider":"openai","protocol":"openai","baseUrl":"https://api.openai.com/v1","model":"gpt-4o-mini","apiKey":"sk-proj-testkey-987654321"}`
	req = httptest.NewRequest("POST", "/api/config/ai", bytes.NewBufferString(cfgBody))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/config/ai status=%d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "sk-proj-testkey-987654321") {
		t.Fatalf("response must never echo raw API key")
	}

	// 3. Create a game and populate hint history to verify cache cleanup
	gameReq := httptest.NewRequest("POST", "/api/game/new", bytes.NewBufferString(`{"mode":"education","boardSize":9,"difficulty":3,"hintsOn":true}`))
	gameRec := httptest.NewRecorder()
	mux.ServeHTTP(gameRec, gameReq)
	var gameResp struct {
		Success bool `json:"success"`
		Data    struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(gameRec.Body.Bytes(), &gameResp); err != nil || !gameResp.Success {
		t.Fatalf("failed to create game: %s", gameRec.Body.String())
	}
	g := h.getGame(gameResp.Data.ID)
	g.HintHistory = append(g.HintHistory, "cached hint")

	// 4. One-click DELETE /api/config/ai
	delReq := httptest.NewRequest("DELETE", "/api/config/ai", nil)
	delRec := httptest.NewRecorder()
	mux.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("DELETE /api/config/ai status=%d body=%s", delRec.Code, delRec.Body.String())
	}
	if !strings.Contains(delRec.Header().Get("Cache-Control"), "no-store") {
		t.Fatalf("DELETE missing no-store header")
	}

	// 5. Verify backend has zero residual config and zero cached hints
	if h.aiClient.IsConfigured() {
		t.Fatalf("expected AI client to be unconfigured after DELETE")
	}
	if len(g.HintHistory) != 0 {
		t.Fatalf("expected game HintHistory cache to be cleared after DELETE")
	}

	getReq := httptest.NewRequest("GET", "/api/config/ai", nil)
	getRec := httptest.NewRecorder()
	mux.ServeHTTP(getRec, getReq)
	var statusResp struct {
		Success bool `json:"success"`
		Data    struct {
			Configured bool   `json:"configured"`
			MaskedKey  string `json:"maskedKey"`
		} `json:"data"`
	}
	if err := json.Unmarshal(getRec.Body.Bytes(), &statusResp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if statusResp.Data.Configured || statusResp.Data.MaskedKey != "" {
		t.Fatalf("residual config found after DELETE: %+v", statusResp.Data)
	}
}
