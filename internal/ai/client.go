package ai

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Supported wire protocols.
const (
	ProtocolOpenAI    = "openai"
	ProtocolGemini    = "gemini"
	ProtocolAnthropic = "anthropic"
)

// ErrNotConfigured is returned when no AI API key/config is active.
var ErrNotConfigured = errors.New("AI API 未配置")

// ProviderConfig is the input payload for configuring or testing an AI provider.
type ProviderConfig struct {
	Provider string `json:"provider"`
	Protocol string `json:"protocol"`
	BaseURL  string `json:"baseUrl"`
	Model    string `json:"model"`
	APIKey   string `json:"apiKey"`
}

// ConfigStatus is the safe, non-sensitive status returned to clients.
// It never contains the raw API key.
type ConfigStatus struct {
	Configured bool   `json:"configured"`
	Provider   string `json:"provider,omitempty"`
	Protocol   string `json:"protocol,omitempty"`
	BaseURL    string `json:"baseUrl,omitempty"`
	Model      string `json:"model,omitempty"`
	MaskedKey  string `json:"maskedKey,omitempty"`
	UpdatedAt  string `json:"updatedAt,omitempty"`
}

// Client manages multi-provider LLM requests with zero-residual cleanup.
type Client struct {
	mu         sync.RWMutex
	configured bool
	provider   string
	protocol   string
	baseURL    string
	model      string
	apiKeyBuf  []byte
	updatedAt  string
	transport  *http.Transport
	httpClient *http.Client
}

// NewClient creates a clean, unconfigured AI client (no hardcoded keys).
func NewClient() *Client {
	tr := newFreshTransport()
	return &Client{
		transport: tr,
		httpClient: &http.Client{
			Transport: tr,
			Timeout:   45 * time.Second,
		},
	}
}

func newFreshTransport() *http.Transport {
	return &http.Transport{
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
}

// zeroBytes overwrites a byte slice in place to minimize secret retention in memory.
func zeroBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// MaskKey returns a safe preview of an API key.
func MaskKey(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return ""
	}
	runes := []rune(key)
	n := len(runes)
	if n <= 8 {
		return "****"
	}
	return string(runes[:4]) + "****" + string(runes[n-4:])
}

// NormalizeConfig validates and fills defaults for a ProviderConfig.
func NormalizeConfig(cfg ProviderConfig) (ProviderConfig, error) {
	cfg.Provider = strings.TrimSpace(strings.ToLower(cfg.Provider))
	cfg.Protocol = strings.TrimSpace(strings.ToLower(cfg.Protocol))
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	cfg.Model = strings.TrimSpace(cfg.Model)
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)

	if cfg.Provider == "" {
		cfg.Provider = "custom"
	}

	// Infer protocol from provider if omitted
	if cfg.Protocol == "" {
		switch cfg.Provider {
		case "gemini", "google":
			cfg.Protocol = ProtocolGemini
		case "anthropic", "claude":
			cfg.Protocol = ProtocolAnthropic
		default:
			cfg.Protocol = ProtocolOpenAI
		}
	}

	switch cfg.Protocol {
	case ProtocolOpenAI, ProtocolGemini, ProtocolAnthropic:
	default:
		return cfg, fmt.Errorf("不支持的接口协议: %s（仅支持 openai / gemini / anthropic）", cfg.Protocol)
	}

	// Default BaseURL per provider/protocol
	if cfg.BaseURL == "" {
		switch cfg.Provider {
		case "gemini", "google":
			cfg.BaseURL = "https://generativelanguage.googleapis.com/v1beta"
		case "anthropic", "claude":
			cfg.BaseURL = "https://api.anthropic.com/v1"
		case "deepseek":
			cfg.BaseURL = "https://api.deepseek.com/v1"
		case "qwen", "dashscope":
			cfg.BaseURL = "https://dashscope.aliyuncs.com/compatible-mode/v1"
		case "zhipu", "glm":
			cfg.BaseURL = "https://open.bigmodel.cn/api/paas/v4"
		case "moonshot", "kimi":
			cfg.BaseURL = "https://api.moonshot.cn/v1"
		case "siliconflow":
			cfg.BaseURL = "https://api.siliconflow.cn/v1"
		case "openrouter":
			cfg.BaseURL = "https://openrouter.ai/api/v1"
		case "ollama":
			cfg.BaseURL = "http://localhost:11434/v1"
		default:
			if cfg.Protocol == ProtocolGemini {
				cfg.BaseURL = "https://generativelanguage.googleapis.com/v1beta"
			} else if cfg.Protocol == ProtocolAnthropic {
				cfg.BaseURL = "https://api.anthropic.com/v1"
			} else {
				cfg.BaseURL = "https://api.openai.com/v1"
			}
		}
	}

	parsedURL, err := url.Parse(cfg.BaseURL)
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
		return cfg, errors.New("API Base URL 格式无效，必须以 http:// 或 https:// 开头")
	}

	// Default Model per provider/protocol
	if cfg.Model == "" {
		switch cfg.Provider {
		case "gemini", "google":
			cfg.Model = "gemini-2.5-flash"
		case "anthropic", "claude":
			cfg.Model = "claude-3-5-haiku-latest"
		case "deepseek":
			cfg.Model = "deepseek-chat"
		case "qwen", "dashscope":
			cfg.Model = "qwen-plus"
		case "zhipu", "glm":
			cfg.Model = "glm-4-flash"
		case "moonshot", "kimi":
			cfg.Model = "moonshot-v1-8k"
		case "siliconflow":
			cfg.Model = "Qwen/Qwen2.5-7B-Instruct"
		case "ollama":
			cfg.Model = "qwen2.5:7b"
		default:
			if cfg.Protocol == ProtocolGemini {
				cfg.Model = "gemini-2.5-flash"
			} else if cfg.Protocol == ProtocolAnthropic {
				cfg.Model = "claude-3-5-haiku-latest"
			} else {
				cfg.Model = "gpt-4o-mini"
			}
		}
	}

	// Ollama local models may not require an API key; all other providers require one
	if cfg.APIKey == "" && cfg.Provider != "ollama" {
		return cfg, errors.New("API Key 不能为空")
	}

	return cfg, nil
}

// Configure updates the active runtime AI configuration in memory only.
func (c *Client) Configure(cfg ProviderConfig) (ConfigStatus, error) {
	norm, err := NormalizeConfig(cfg)
	if err != nil {
		return ConfigStatus{}, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// Wipe previous key buffer before replacing
	zeroBytes(c.apiKeyBuf)
	c.apiKeyBuf = []byte(norm.APIKey)
	c.provider = norm.Provider
	c.protocol = norm.Protocol
	c.baseURL = norm.BaseURL
	c.model = norm.Model
	c.configured = true
	c.updatedAt = time.Now().UTC().Format(time.RFC3339)

	// Close idle connections on old transport and use a clean transport
	if c.transport != nil {
		c.transport.CloseIdleConnections()
	}
	tr := newFreshTransport()
	c.transport = tr
	c.httpClient = &http.Client{
		Transport: tr,
		Timeout:   45 * time.Second,
	}

	return c.statusLocked(), nil
}

// Clear removes all API credentials from memory and resets HTTP connection pools
// so zero key data or transport caches remain in the backend.
func (c *Client) Clear() ConfigStatus {
	c.mu.Lock()
	defer c.mu.Unlock()

	zeroBytes(c.apiKeyBuf)
	c.apiKeyBuf = nil
	c.configured = false
	c.provider = ""
	c.protocol = ""
	c.baseURL = ""
	c.model = ""
	c.updatedAt = ""

	if c.transport != nil {
		c.transport.CloseIdleConnections()
	}
	tr := newFreshTransport()
	c.transport = tr
	c.httpClient = &http.Client{
		Transport: tr,
		Timeout:   45 * time.Second,
	}

	return c.statusLocked()
}

// Status returns the current non-sensitive configuration status.
func (c *Client) Status() ConfigStatus {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.statusLocked()
}

func (c *Client) statusLocked() ConfigStatus {
	if !c.configured {
		return ConfigStatus{Configured: false}
	}
	masked := "（本地无需 Key）"
	if len(c.apiKeyBuf) > 0 {
		masked = MaskKey(string(c.apiKeyBuf))
	}
	return ConfigStatus{
		Configured: true,
		Provider:   c.provider,
		Protocol:   c.protocol,
		BaseURL:    c.baseURL,
		Model:      c.model,
		MaskedKey:  masked,
		UpdatedAt:  c.updatedAt,
	}
}

// IsConfigured reports whether an AI API configuration is currently active.
func (c *Client) IsConfigured() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.configured
}

type configSnapshot struct {
	configured bool
	provider   string
	protocol   string
	baseURL    string
	model      string
	apiKey     string
	httpClient *http.Client
}

func (c *Client) snapshot() configSnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return configSnapshot{
		configured: c.configured,
		provider:   c.provider,
		protocol:   c.protocol,
		baseURL:    c.baseURL,
		model:      c.model,
		apiKey:     string(c.apiKeyBuf),
		httpClient: c.httpClient,
	}
}

// TestConnection verifies either a temporary config (without persisting it)
// or the currently active configuration.
func (c *Client) TestConnection(override *ProviderConfig) (string, int64, error) {
	var snap configSnapshot

	if override != nil && (override.APIKey != "" || override.Provider == "ollama" || override.BaseURL != "" || override.Model != "") {
		// If user left APIKey blank during test, reuse active key only if configured
		cfgCopy := *override
		if strings.TrimSpace(cfgCopy.APIKey) == "" && cfgCopy.Provider != "ollama" {
			cur := c.snapshot()
			if cur.configured {
				cfgCopy.APIKey = cur.apiKey
			}
		}
		norm, err := NormalizeConfig(cfgCopy)
		if err != nil {
			return "", 0, err
		}
		tr := newFreshTransport()
		defer tr.CloseIdleConnections()
		snap = configSnapshot{
			configured: true,
			provider:   norm.Provider,
			protocol:   norm.Protocol,
			baseURL:    norm.BaseURL,
			model:      norm.Model,
			apiKey:     norm.APIKey,
			httpClient: &http.Client{Transport: tr, Timeout: 25 * time.Second},
		}
	} else {
		snap = c.snapshot()
		if !snap.configured {
			return "", 0, ErrNotConfigured
		}
	}

	start := time.Now()
	reply, err := generateWithSnapshot(snap, "请仅回复 OK。", 0.1, 16)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return "", latency, err
	}
	return strings.TrimSpace(reply), latency, nil
}

// Generate sends a prompt to the configured LLM provider and returns the response text.
func (c *Client) Generate(prompt string, temperature float64, maxTokens int) (string, error) {
	snap := c.snapshot()
	if !snap.configured {
		return "", ErrNotConfigured
	}
	return generateWithSnapshot(snap, prompt, temperature, maxTokens)
}

func generateWithSnapshot(snap configSnapshot, prompt string, temperature float64, maxTokens int) (string, error) {
	var (
		text string
		err  error
	)
	switch snap.protocol {
	case ProtocolGemini:
		text, err = generateGemini(snap, prompt, temperature, maxTokens)
	case ProtocolAnthropic:
		text, err = generateAnthropic(snap, prompt, temperature, maxTokens)
	case ProtocolOpenAI:
		text, err = generateOpenAI(snap, prompt, temperature, maxTokens)
	default:
		return "", fmt.Errorf("不支持的协议: %s", snap.protocol)
	}
	if err != nil {
		return "", sanitizeError(err, snap.apiKey)
	}
	return text, nil
}

func sanitizeError(err error, secret string) error {
	if err == nil || secret == "" {
		return err
	}
	msg := strings.ReplaceAll(err.Error(), secret, "***")
	return errors.New(msg)
}

// ===== OpenAI-Compatible Protocol =====

func generateOpenAI(snap configSnapshot, prompt string, temperature float64, maxTokens int) (string, error) {
	endpoint := snap.baseURL
	if !strings.HasSuffix(endpoint, "/chat/completions") {
		endpoint = endpoint + "/chat/completions"
	}

	payload := map[string]interface{}{
		"model": snap.model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"temperature": temperature,
	}
	if maxTokens > 0 {
		payload["max_tokens"] = maxTokens
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %w", err)
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if snap.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+snap.apiKey)
	}

	resp, err := snap.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求 AI 服务失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error,omitempty"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		if resp.StatusCode >= 400 {
			return "", fmt.Errorf("API 返回 HTTP %d", resp.StatusCode)
		}
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", fmt.Errorf("API 错误: %s", parsed.Error.Message)
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("API 返回 HTTP %d", resp.StatusCode)
	}
	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return "", errors.New("API 返回内容为空")
	}

	return parsed.Choices[0].Message.Content, nil
}

// ===== Google Gemini Native Protocol =====

func generateGemini(snap configSnapshot, prompt string, temperature float64, maxTokens int) (string, error) {
	modelPath := snap.model
	if !strings.HasPrefix(modelPath, "models/") {
		modelPath = "models/" + modelPath
	}
	endpoint := fmt.Sprintf("%s/%s:generateContent", snap.baseURL, modelPath)

	payload := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]string{
					{"text": prompt},
				},
			},
		},
		"generationConfig": map[string]interface{}{
			"temperature":     temperature,
			"maxOutputTokens": maxTokens,
		},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %w", err)
	}

	// Pass API key via x-goog-api-key header instead of URL query string
	// so keys never appear in request URLs or transport error logs.
	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if snap.apiKey != "" {
		req.Header.Set("x-goog-api-key", snap.apiKey)
	}

	resp, err := snap.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求 Gemini 服务失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error,omitempty"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		if resp.StatusCode >= 400 {
			return "", fmt.Errorf("Gemini API 返回 HTTP %d", resp.StatusCode)
		}
		return "", fmt.Errorf("解析 Gemini 响应失败: %w", err)
	}

	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", fmt.Errorf("Gemini API 错误: %s", parsed.Error.Message)
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("Gemini API 返回 HTTP %d", resp.StatusCode)
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("Gemini 返回内容为空")
	}

	return parsed.Candidates[0].Content.Parts[0].Text, nil
}

// ===== Anthropic Native Protocol =====

func generateAnthropic(snap configSnapshot, prompt string, temperature float64, maxTokens int) (string, error) {
	endpoint := snap.baseURL
	if !strings.HasSuffix(endpoint, "/messages") {
		endpoint = endpoint + "/messages"
	}
	if maxTokens <= 0 {
		maxTokens = 300
	}

	payload := map[string]interface{}{
		"model":       snap.model,
		"max_tokens":  maxTokens,
		"temperature": temperature,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %w", err)
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("anthropic-version", "2023-06-01")
	if snap.apiKey != "" {
		req.Header.Set("x-api-key", snap.apiKey)
	}

	resp, err := snap.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求 Anthropic 服务失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	var parsed struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error,omitempty"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		if resp.StatusCode >= 400 {
			return "", fmt.Errorf("Anthropic API 返回 HTTP %d", resp.StatusCode)
		}
		return "", fmt.Errorf("解析 Anthropic 响应失败: %w", err)
	}

	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", fmt.Errorf("Anthropic API 错误: %s", parsed.Error.Message)
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("Anthropic API 返回 HTTP %d", resp.StatusCode)
	}
	for _, block := range parsed.Content {
		if block.Text != "" {
			return block.Text, nil
		}
	}
	return "", errors.New("Anthropic 返回内容为空")
}

// ===== Domain Prompts =====

// GetHint generates a concise coaching hint for the current position.
func (c *Client) GetHint(boardState string, moveHistory string, currentPlayer string) (string, error) {
	prompt := fmt.Sprintf(`你是一位围棋教练。请根据当前棋局状态给出简短的提示。

当前棋盘状态（.=空，X=黑，O=白）：
%s

最近几手棋：
%s

当前轮到：%s

请给出1-2句简短的提示，帮助玩家理解当前局势和推荐的方向。不要给出具体坐标，只给战略方向。用中文回答。`, boardState, moveHistory, currentPlayer)

	return c.Generate(prompt, 0.7, 180)
}

// GetReview generates a post-game review summary.
func (c *Client) GetReview(boardSize int, moveHistory string, events string, blackScore, whiteScore float64) (string, error) {
	prompt := fmt.Sprintf(`你是一位围棋教练，请为刚结束的对局生成简短复盘。

棋盘大小：%dx%d
对局记录：%s
关键事件：%s
最终比分：黑 %.1f vs 白 %.1f

请按以下格式生成复盘（用中文）：
1. 本局2-3个转折点（简述）
2. 最典型的1个错误（可改进的点）
3. 下一局只需记住的一条规则

总计不超过120字。`, boardSize, boardSize, moveHistory, events, blackScore, whiteScore)

	return c.Generate(prompt, 0.7, 320)
}

// GetMoveAnalysis analyzes the current position and suggests candidate moves in JSON.
func (c *Client) GetMoveAnalysis(boardState string, boardSize int, currentPlayer string) (string, error) {
	prompt := fmt.Sprintf(`你是一位围棋AI助手。分析当前%dx%d棋盘局势。

棋盘状态（.=空，X=黑，O=白）：
%s

当前轮到：%s

请用JSON格式返回分析结果：
{
  "assessment": "简短的局势评估（一句话）",
  "suggestions": [
    {"x": 坐标x, "y": 坐标y, "reason": "推荐理由"}
  ],
  "risk": "当前最大风险（一句话）"
}

只返回JSON，不要其他文字。坐标从0开始。`, boardSize, boardSize, boardState, currentPlayer)

	return c.Generate(prompt, 0.3, 350)
}

// GetSkillNarration generates flavor text for skill activation.
func (c *Client) GetSkillNarration(skillName string, context string) (string, error) {
	prompt := fmt.Sprintf(`你是一位围棋游戏解说员，风格热血夸张。玩家刚使用了技能"%s"。

场景：%s

请生成一句10字以内的热血解说词。只返回解说词本身。`, skillName, context)

	return c.Generate(prompt, 0.9, 50)
}

// CleanJSONResponse strips optional Markdown code fences from LLM JSON outputs.
func CleanJSONResponse(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```") {
		if idx := strings.Index(s, "\n"); idx != -1 {
			s = s[idx+1:]
		}
		if end := strings.LastIndex(s, "```"); end != -1 {
			s = s[:end]
		}
	}
	return strings.TrimSpace(s)
}

// FormatBoardForAI converts board grid to a string format for AI prompts.
func FormatBoardForAI(grid [][]int) string {
	var sb strings.Builder
	for y, row := range grid {
		for x, cell := range row {
			if x > 0 {
				sb.WriteString(" ")
			}
			switch cell {
			case 0:
				sb.WriteString(".")
			case 1:
				sb.WriteString("X")
			case 2:
				sb.WriteString("O")
			}
		}
		if y < len(grid)-1 {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

// FormatMoveHistory converts move history to a readable string.
func FormatMoveHistory(history []map[string]interface{}) string {
	var sb strings.Builder
	for i, move := range history {
		if i > 0 {
			sb.WriteString(", ")
		}
		if pass, ok := move["isPass"].(bool); ok && pass {
			sb.WriteString("Pass")
		} else {
			x := int(move["x"].(float64))
			y := int(move["y"].(float64))
			color := "黑"
			if int(move["color"].(float64)) == 2 {
				color = "白"
			}
			sb.WriteString(fmt.Sprintf("%s(%d,%d)", color, x, y))
		}
	}
	return sb.String()
}
