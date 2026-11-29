<p align="center">
  <img src="docs/images/banner.svg" alt="棋心 QiXin Banner" width="100%" />
</p>

<h1 align="center">棋心 (QiXin)</h1>

<p align="center">
  <strong>AI Native 双模式围棋游戏 —— 教育陪练 × 万宁技能爽局</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.22+" />
  <img src="https://img.shields.io/badge/Frontend-HTML5%20Canvas%20%2B%20Vanilla%20JS-E34F26?style=flat-square" alt="Frontend" />
  <img src="https://img.shields.io/badge/AI-Multi--Provider%20LLM-d4a574?style=flat-square" alt="Multi-Provider LLM" />
  <img src="https://img.shields.io/badge/Privacy-Zero--Residual%20API%20Delete-44cc88?style=flat-square" alt="Zero Residual" />
</p>

---

## ✨ 游戏简介

**《棋心》（QiXin）** 是一款结合 **传统围棋教学** 与 **超能力技能对战** 的双模式 Web 围棋游戏。

- **规则严谨**：由 Go 裁判层统一判定气、提子、自杀禁手、打劫（Ko）与中国规则数子法计分（白贴 6.5 目）。
- **AI 赋能**：支持在前端自由接入多家主流大模型 API 担任 AI 教练与局后复盘解说；**未配置 API 时也可离线流畅游玩**，自动降级为本地启发式引擎。
- **隐私安全**：内置**一键删除 API** 功能，删除时同步清零后端内存密钥、关闭连接池并清空前后端缓存，绝不残留。

<p align="center">
  <img src="docs/images/dual-modes.svg" alt="棋心双模式玩法" width="100%" />
</p>

---

## 🎮 核心玩法

### 📚 教育模式（AI 围棋教练）
- **实时教练提示**：结合当前局面提供战略方向指导，不剧透死板坐标，帮助建立棋感。
- **局势深度分析**：输出局势评估、风险预警与推荐候选点。
- **局后智能复盘**：总结关键转折点、典型问题与下一局改进建议。
- **内置规则速查**：随时展开查阅中国围棋规则、打劫规则与常见术语。
- **多尺寸棋盘**：支持 `7×7` / `9×9` / `13×13` 与 5 档 AI 难度。

### ⚔️ 万宁模式（技能开挂爽局）
- **能量与冷却机制**：每落一子 `+1⚡`，每提一子 `+1⚡`，高频释放技能打连招。
- **6 大特色技能**：
  - ⚡ **强制提子**：直接提取气 ≤ 2 的敌方棋块（上限 6 子）
  - 🔥 **双子连击**：本回合连续落两手，一波奠定胜局
  - 💫 **无视打劫**：打破打劫规则限制，立即打回
  - 👁️ **气数透视**：全盘可视化标出每个棋块剩余气数
  - ✨ **神之一手**：由 AI 择优自动代落关键一手
  - ⏪ **悔棋券**：撤销失误，时光倒流
- **视觉特效**：悬停技能详情卡、技能喊话特效与提子粒子动画。

---

## 🔑 多厂商 AI API 配置与一键删除

点击页面右上角的 **「AI API 配置」** 按钮即可随时切换大模型厂商、测试连通性或一键清除凭据。

### 支持的厂商与协议

| 厂商预设 | 接口协议 | 默认 Base URL | 推荐默认模型 |
| :--- | :--- | :--- | :--- |
| **OpenAI** | `openai` | `https://api.openai.com/v1` | `gpt-4o-mini` |
| **DeepSeek** | `openai` | `https://api.deepseek.com/v1` | `deepseek-chat` |
| **Google Gemini** | `gemini` | `https://generativelanguage.googleapis.com/v1beta` | `gemini-2.5-flash` |
| **通义千问 (Qwen)** | `openai` | `https://dashscope.aliyuncs.com/compatible-mode/v1` | `qwen-plus` |
| **智谱 GLM** | `openai` | `https://open.bigmodel.cn/api/paas/v4` | `glm-4-flash` |
| **Kimi (Moonshot)** | `openai` | `https://api.moonshot.cn/v1` | `moonshot-v1-8k` |
| **Anthropic Claude** | `anthropic` | `https://api.anthropic.com/v1` | `claude-3-5-haiku-latest` |
| **硅基流动** | `openai` | `https://api.siliconflow.cn/v1` | `Qwen/Qwen2.5-7B-Instruct` |
| **Ollama 本地** | `openai` | `http://localhost:11434/v1` | `qwen2.5:7b` |
| **自定义中转/接口** | `openai` / `gemini` / `anthropic` | 自定义填写 | 自定义填写 |

### 🔒 零残留删除保障
1. **绝不硬编码 / 绝不落盘**：API Key 仅存于后端当前进程的受保护内存缓冲中，不写入配置文件、数据库或日志，也不存入浏览器 `localStorage`。
2. **Header 安全鉴权**：Gemini 请求通过 `x-goog-api-key` 请求头传递密钥，避免密钥出现在 URL 或网络报错日志中。
3. **响应禁止缓存**：所有 `/api/config/*` 与 `/api/ai/*` 响应强制附带 `Cache-Control: no-store, no-cache, must-revalidate, private`。
4. **一键删除彻底清理**：点击「一键删除 API」调用 `DELETE /api/config/ai`，后端立即原地覆写清零密钥字节缓冲、关闭并重建 HTTP `Transport` 连接池、清空所有活动对局的 AI 提示缓存；前端同步清空输入框与本地存储状态。

---

## 🏗️ 系统架构

<p align="center">
  <img src="docs/images/architecture.svg" alt="棋心系统架构图" width="100%" />
</p>

核心原则：**裁判层负责规则正确性，大模型只做教练解释与对局包装。**

---

## 🚀 快速开始

### 环境要求
- Go `1.22+`（后端零第三方依赖，仅使用 Go 标准库）

### 本地运行

```bash
# 进入项目目录
cd qixin

# 方式一：直接运行
go run ./cmd/server/main.go

# 方式二：编译后运行
go build -o qixin ./cmd/server/main.go
./qixin
```

启动后访问：`http://localhost:8080`

> 💡 **无需预先配置环境变量即可直接游玩**。如需启用大模型教练与复盘，打开页面后点击右上角 **「AI API 配置」** 填写对应厂商的 API Key 即可。

### 可选环境变量

| 变量名 | 说明 | 默认值 |
| :--- | :--- | :--- |
| `PORT` | HTTP 服务监听端口 | `8080` |
| `AI_API_KEY` | 启动时可选预加载的 AI API Key（可在前端随时覆盖或一键删除） | 空 |
| `AI_PROVIDER` | 厂商标识（如 `deepseek` / `openai` / `gemini` / `anthropic`） | `custom` |
| `AI_PROTOCOL` | 接口协议（`openai` / `gemini` / `anthropic`） | 按厂商自动推断 |
| `AI_BASE_URL` | 自定义 API Base URL | 按厂商默认 |
| `AI_MODEL` | 默认模型名称 | 按厂商默认 |

---

## 📁 项目结构

```text
qixin/
├── cmd/server/main.go              # HTTP 服务入口
├── configs/skills.json             # 万宁模式技能数据配置
├── docs/images/                    # README 矢量配图资源
│   ├── banner.svg                  # 主视觉横幅
│   ├── dual-modes.svg              # 双模式玩法展示图
│   └── architecture.svg            # 系统架构与零残留机制图
├── internal/
│   ├── ai/
│   │   ├── client.go               # 多厂商 AI 客户端（含零残留清理）
│   │   └── client_test.go          # 多协议与清零单元测试
│   ├── game/
│   │   ├── board.go                # 围棋棋盘与规则引擎（裁判层）
│   │   ├── game.go                 # 双模式对局与技能状态管理
│   │   └── ai_simple.go            # 本地启发式围棋 AI 对手
│   └── handler/
│       ├── api.go                  # RESTful HTTP API 处理器
│       └── api_test.go             # 配置生命周期与缓存清理测试
├── web/
│   ├── index.html                  # 主页面与 API 配置弹窗
│   ├── css/style.css               # 暗色木纹主题样式
│   └── js/
│       ├── board.js                # HTML5 Canvas 程序化木纹棋盘渲染
│       ├── game.js                 # 前端 API 客户端
│       └── app.js                  # 交互逻辑与多厂商配置管理
├── 《棋心》游戏策划书.md            # 游戏设计策划文档
├── DEV_LOG.md                      # 版本迭代与开发日志
├── go.mod
└── README.md
```

---

## 🔌 API 接口概览

| 分类 | 方法与路径 | 说明 |
| :--- | :--- | :--- |
| **AI 配置** | `GET /api/config/ai` | 获取当前 API 配置状态（仅返回脱敏密钥） |
| **AI 配置** | `POST /api/config/ai` | 保存多厂商 API 配置至后端运行内存 |
| **AI 配置** | `POST /api/config/ai/test` | 测试目标厂商 API 连通性与响应耗时 |
| **AI 配置** | `DELETE /api/config/ai` | 一键删除 API，清零后端内存并清理缓存 |
| **对局管理** | `POST /api/game/new` / `move` / `pass` / `undo` / `resign` / `end` / `score` | 围棋核心对局与终局计分接口 |
| **AI 辅助** | `POST /api/ai/move` / `hint` / `analyze` / `review` | AI 走棋、教练提示、局势分析与复盘 |
| **技能系统** | `POST /api/skill/cast`、`GET /api/skill/liberties` | 万宁模式技能施放与气数查询 |

---

## 📖 相关文档

- 游戏策划文档：[《棋心》游戏策划书.md](《棋心》游戏策划书.md)
- 迭代开发日志：[DEV_LOG.md](DEV_LOG.md)
