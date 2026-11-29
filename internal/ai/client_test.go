package ai

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMultiProviderAndZeroResidualClear(t *testing.T) {
	// 1. OpenAI-compatible mock server
	var receivedAuth string
	openaiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"choices": []map[string]interface{}{
				{"message": map[string]string{"content": "OpenAI reply"}},
			},
		})
	}))
	defer openaiSrv.Close()

	client := NewClient()
	if client.IsConfigured() {
		t.Fatalf("new client should start unconfigured")
	}

	status, err := client.Configure(ProviderConfig{
		Provider: "deepseek",
		Protocol: ProtocolOpenAI,
		BaseURL:  openaiSrv.URL,
		Model:    "deepseek-chat",
		APIKey:   "sk-test-secret-12345678",
	})
	if err != nil {
		t.Fatalf("configure failed: %v", err)
	}
	if !status.Configured || status.MaskedKey != "sk-t****5678" {
		t.Fatalf("unexpected status: %+v", status)
	}

	reply, err := client.Generate("hello", 0.2, 32)
	if err != nil || reply != "OpenAI reply" {
		t.Fatalf("openai generate failed: reply=%q err=%v", reply, err)
	}
	if receivedAuth != "Bearer sk-test-secret-12345678" {
		t.Fatalf("unexpected auth header: %q", receivedAuth)
	}

	// 2. Gemini native mock server (must use x-goog-api-key header, NOT query param)
	var receivedGeminiHeader, receivedQuery string
	geminiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedGeminiHeader = r.Header.Get("x-goog-api-key")
		receivedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"candidates": []map[string]interface{}{
				{"content": map[string]interface{}{"parts": []map[string]string{{"text": "Gemini reply"}}}},
			},
		})
	}))
	defer geminiSrv.Close()

	_, err = client.Configure(ProviderConfig{
		Provider: "gemini",
		Protocol: ProtocolGemini,
		BaseURL:  geminiSrv.URL,
		Model:    "gemini-2.5-flash",
		APIKey:   "gem-secret-99887766",
	})
	if err != nil {
		t.Fatalf("configure gemini failed: %v", err)
	}
	reply, err = client.Generate("hello", 0.2, 32)
	if err != nil || reply != "Gemini reply" {
		t.Fatalf("gemini generate failed: reply=%q err=%v", reply, err)
	}
	if receivedGeminiHeader != "gem-secret-99887766" || strings.Contains(receivedQuery, "key=") {
		t.Fatalf("gemini key should be passed in header only: header=%q query=%q", receivedGeminiHeader, receivedQuery)
	}

	// 3. Anthropic native mock server
	var receivedAnthropicKey string
	anthropicSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedAnthropicKey = r.Header.Get("x-api-key")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"content": []map[string]string{{"type": "text", "text": "Claude reply"}},
		})
	}))
	defer anthropicSrv.Close()

	_, err = client.Configure(ProviderConfig{
		Provider: "anthropic",
		Protocol: ProtocolAnthropic,
		BaseURL:  anthropicSrv.URL,
		Model:    "claude-3-5-haiku-latest",
		APIKey:   "ant-secret-55443322",
	})
	if err != nil {
		t.Fatalf("configure anthropic failed: %v", err)
	}
	reply, err = client.Generate("hello", 0.2, 32)
	if err != nil || reply != "Claude reply" {
		t.Fatalf("anthropic generate failed: reply=%q err=%v", reply, err)
	}
	if receivedAnthropicKey != "ant-secret-55443322" {
		t.Fatalf("unexpected anthropic header: %q", receivedAnthropicKey)
	}

	// 4. Zero-residual Clear() verification
	oldBuf := client.apiKeyBuf
	clearedStatus := client.Clear()
	if clearedStatus.Configured || clearedStatus.MaskedKey != "" || clearedStatus.Provider != "" || clearedStatus.BaseURL != "" || clearedStatus.Model != "" {
		t.Fatalf("expected completely empty status after Clear, got %+v", clearedStatus)
	}
	if client.apiKeyBuf != nil {
		t.Fatalf("expected apiKeyBuf to be nil after Clear")
	}
	for i, b := range oldBuf {
		if b != 0 {
			t.Fatalf("expected old key buffer byte %d to be zeroed, got %d", i, b)
		}
	}
	if _, err := client.Generate("after clear", 0.1, 16); err != ErrNotConfigured {
		t.Fatalf("expected ErrNotConfigured after Clear, got %v", err)
	}
}
