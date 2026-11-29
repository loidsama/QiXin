package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"qixin/internal/ai"
	"qixin/internal/handler"
)

const (
	defaultPort = "8080"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	h := handler.NewHandler()

	// Optional startup configuration from environment variables (no hardcoded keys).
	// Users can freely configure, switch, or one-click delete API settings in the Web UI.
	if envKey := os.Getenv("AI_API_KEY"); envKey != "" {
		_, err := h.ConfigureAI(ai.ProviderConfig{
			Provider: os.Getenv("AI_PROVIDER"),
			Protocol: os.Getenv("AI_PROTOCOL"),
			BaseURL:  os.Getenv("AI_BASE_URL"),
			Model:    os.Getenv("AI_MODEL"),
			APIKey:   envKey,
		})
		if err != nil {
			log.Printf("⚠️ 环境变量 AI_API_KEY 配置无效，已回退为未配置状态: %v", err)
		}
	} else if legacyGeminiKey := os.Getenv("GEMINI_API_KEY"); legacyGeminiKey != "" {
		_, err := h.ConfigureAI(ai.ProviderConfig{
			Provider: "gemini",
			Protocol: ai.ProtocolGemini,
			Model:    os.Getenv("AI_MODEL"),
			APIKey:   legacyGeminiKey,
		})
		if err != nil {
			log.Printf("⚠️ 环境变量 GEMINI_API_KEY 配置无效，已回退为未配置状态: %v", err)
		}
	}

	mux := http.NewServeMux()

	// Register API routes
	h.RegisterRoutes(mux)

	// Serve static files from web directory
	webFS := http.FileServer(http.Dir("web"))
	mux.Handle("/", webFS)

	// CORS middleware wrapper
	corsHandler := corsMiddleware(mux)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("🎮 《棋心》服务器启动")
	log.Printf("📍 地址: http://localhost%s", addr)
	log.Printf("🤖 AI 引擎: 支持多厂商 API（可在前端页面随时配置或一键删除）")
	log.Printf("🏁 准备就绪，等待连接...")

	if err := http.ListenAndServe(addr, corsHandler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
