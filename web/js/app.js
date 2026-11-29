/**
 * App - Main application controller for 《棋心》 (QiXin)
 * Manages screens, UI, multi-provider AI API configuration, and game flow
 */

// ===== Multi-Provider AI Presets =====
const AI_PROVIDER_PRESETS = [
    {
        id: 'openai',
        label: 'OpenAI',
        protocol: 'openai',
        baseUrl: 'https://api.openai.com/v1',
        model: 'gpt-4o-mini'
    },
    {
        id: 'deepseek',
        label: 'DeepSeek',
        protocol: 'openai',
        baseUrl: 'https://api.deepseek.com/v1',
        model: 'deepseek-chat'
    },
    {
        id: 'gemini',
        label: 'Google Gemini',
        protocol: 'gemini',
        baseUrl: 'https://generativelanguage.googleapis.com/v1beta',
        model: 'gemini-2.5-flash'
    },
    {
        id: 'qwen',
        label: '通义千问',
        protocol: 'openai',
        baseUrl: 'https://dashscope.aliyuncs.com/compatible-mode/v1',
        model: 'qwen-plus'
    },
    {
        id: 'zhipu',
        label: '智谱 GLM',
        protocol: 'openai',
        baseUrl: 'https://open.bigmodel.cn/api/paas/v4',
        model: 'glm-4-flash'
    },
    {
        id: 'moonshot',
        label: 'Kimi',
        protocol: 'openai',
        baseUrl: 'https://api.moonshot.cn/v1',
        model: 'moonshot-v1-8k'
    },
    {
        id: 'anthropic',
        label: 'Claude',
        protocol: 'anthropic',
        baseUrl: 'https://api.anthropic.com/v1',
        model: 'claude-3-5-haiku-latest'
    },
    {
        id: 'siliconflow',
        label: '硅基流动',
        protocol: 'openai',
        baseUrl: 'https://api.siliconflow.cn/v1',
        model: 'Qwen/Qwen2.5-7B-Instruct'
    },
    {
        id: 'ollama',
        label: 'Ollama 本地',
        protocol: 'openai',
        baseUrl: 'http://localhost:11434/v1',
        model: 'qwen2.5:7b'
    },
    {
        id: 'custom',
        label: '自定义',
        protocol: 'openai',
        baseUrl: '',
        model: ''
    }
];

// ===== Skill Detailed Info (static game design data) =====
const SKILL_INFO = {
    force_capture: {
        icon: '⚡',
        desc: '立即提取气≤2的敌方棋块，最多提走6子。需要点击目标棋块释放。',
        type: '爆发战斗',
        typeTag: '战斗',
        rarity: 'rare',
        rarityName: '稀有',
        targeting: '点击目标白方棋块',
        tip: '瞄准白方气少的大块释放，可以一举扭转局势！'
    },
    double_move: {
        icon: '🔥',
        desc: '本回合允许连续下两手棋！第二手必须在第一手的距离3以内。',
        type: '爆发战斗',
        typeTag: '战斗',
        rarity: 'epic',
        rarityName: '史诗',
        targeting: '自动生效，下完第一手后可紧接第二手',
        tip: '先占关键点，再补一刀！双杀连击是翻盘利器。'
    },
    ignore_ko: {
        icon: '💫',
        desc: '无视打劫规则一次，可以立即打回劫争。每局限用1次。',
        type: '规则破坏',
        typeTag: '破规',
        rarity: 'epic',
        rarityName: '史诗',
        targeting: '自动生效，下次遇到劫时自动触发',
        tip: '在生死大劫时使用，直接打回让对手措手不及。'
    },
    qi_vision: {
        icon: '👁️',
        desc: '显示棋盘上所有棋块的气数，持续3回合。红色=1气（危险），橙色=2气，绿色=安全。',
        type: '透视侦查',
        typeTag: '透视',
        rarity: 'common',
        rarityName: '普通',
        targeting: '自动生效，持续3个回合',
        tip: '开局先开透视，找到对手最脆弱的棋块！'
    },
    god_move: {
        icon: '✨',
        desc: 'AI分析局势并推荐最佳落点，自动帮你落子。相当于让AI下一手。',
        type: '教练外挂',
        typeTag: '外挂',
        rarity: 'legendary',
        rarityName: '传说',
        targeting: '自动生效，AI自动选择最优落点',
        tip: '在关键时刻让AI出手，一手神棋扭转乾坤！'
    },
    undo_ticket: {
        icon: '⏪',
        desc: '悔棋一次，撤销你上一手和AI的回应。本局最多使用3次。',
        type: '教练外挂',
        typeTag: '外挂',
        rarity: 'common',
        rarityName: '普通',
        targeting: '自动生效，立即撤销上一手',
        tip: '下错了别慌，时光倒流救你一命。'
    }
};

const App = {
    board: null,
    game: null,

    // Settings
    selectedMode: null,
    boardSize: 9,
    difficulty: 3,
    hintsOn: true,

    // AI API state (non-sensitive status only, never stores plaintext key)
    aiConfigStatus: { configured: false },
    selectedProviderId: 'deepseek',

    // State
    isAIThinking: false,
    activeTooltipSkill: null,

    /**
     * Initialize the application
     */
    init() {
        this.board = new GoBoard('board-canvas');
        this.game = new GameClient();

        // Set up board callbacks
        this.board.onMove = (x, y) => this.handlePlayerMove(x, y);
        this.board.onSkillTarget = (skillId, x, y) => this.handleSkillTarget(skillId, x, y);

        this.renderProviderPresets();
        this.selectProviderPreset('deepseek');
        this.refreshApiStatus();

        this.showScreen('menu-screen');
    },

    // ===== AI API Configuration & Zero-Residual Deletion =====

    renderProviderPresets() {
        const container = document.getElementById('provider-presets');
        if (!container) return;
        container.innerHTML = '';

        for (const preset of AI_PROVIDER_PRESETS) {
            const btn = document.createElement('button');
            btn.type = 'button';
            btn.className = 'preset-btn';
            btn.dataset.provider = preset.id;
            btn.textContent = preset.label;
            btn.onclick = () => this.selectProviderPreset(preset.id);
            container.appendChild(btn);
        }
    },

    selectProviderPreset(providerId) {
        const preset = AI_PROVIDER_PRESETS.find(p => p.id === providerId) || AI_PROVIDER_PRESETS[0];
        this.selectedProviderId = preset.id;

        document.querySelectorAll('.preset-btn').forEach(btn => {
            btn.classList.toggle('active', btn.dataset.provider === preset.id);
        });

        document.getElementById('api-protocol').value = preset.protocol;
        if (preset.id !== 'custom') {
            document.getElementById('api-base-url').value = preset.baseUrl;
            document.getElementById('api-model').value = preset.model;
        }

        const keyHint = document.getElementById('api-key-hint');
        if (keyHint) {
            keyHint.textContent = preset.id === 'ollama' ? '（本地 Ollama 可留空）' : '（必填，仅驻留后端内存）';
        }
    },

    async refreshApiStatus() {
        const resp = await this.game.getAIConfig();
        if (resp.success && resp.data) {
            this.aiConfigStatus = resp.data;
        } else {
            this.aiConfigStatus = { configured: false };
        }
        this.updateApiStatusUI();
    },

    updateApiStatusUI() {
        const st = this.aiConfigStatus || { configured: false };
        const dot = document.getElementById('api-dot');
        const label = document.getElementById('api-status-label');
        const quickDel = document.getElementById('api-quick-delete-btn');
        const modalDot = document.getElementById('modal-api-dot');
        const modalSummary = document.getElementById('modal-api-summary');
        const modalDel = document.getElementById('modal-delete-btn');

        const preset = AI_PROVIDER_PRESETS.find(p => p.id === st.provider);
        const providerName = preset ? preset.label : (st.provider || '自定义');

        if (st.configured) {
            dot.classList.add('active');
            modalDot.classList.add('active');
            label.textContent = `AI API：${providerName} · ${st.model}`;
            modalSummary.textContent = `已启用：${providerName}（${st.model}） · Key: ${st.maskedKey || '****'}`;
            quickDel.style.display = 'inline-flex';
            modalDel.style.display = 'inline-flex';
        } else {
            dot.classList.remove('active');
            modalDot.classList.remove('active');
            label.textContent = 'AI API：未配置（本地引擎）';
            modalSummary.textContent = '当前状态：未配置 API（本地规则引擎运行中）';
            quickDel.style.display = 'none';
            modalDel.style.display = 'none';
        }
    },

    async openApiModal() {
        await this.refreshApiStatus();

        const st = this.aiConfigStatus;
        if (st && st.configured) {
            const matched = AI_PROVIDER_PRESETS.find(p => p.id === st.provider);
            this.selectProviderPreset(matched ? matched.id : 'custom');
            document.getElementById('api-protocol').value = st.protocol || 'openai';
            document.getElementById('api-base-url').value = st.baseUrl || '';
            document.getElementById('api-model').value = st.model || '';
            document.getElementById('api-key').value = '';
            document.getElementById('api-key').placeholder = `已配置（${st.maskedKey}），如需更换请重新输入`;
        } else {
            document.getElementById('api-key').value = '';
            document.getElementById('api-key').placeholder = '输入你的 API Key（仅存于后端运行内存）';
        }

        const testBox = document.getElementById('api-test-result');
        testBox.style.display = 'none';
        testBox.textContent = '';

        document.getElementById('api-config-overlay').style.display = 'flex';
    },

    closeApiModal() {
        // Clear plaintext key field whenever modal closes so it never lingers in DOM
        const keyInput = document.getElementById('api-key');
        if (keyInput) {
            keyInput.value = '';
            keyInput.type = 'password';
        }
        document.getElementById('api-config-overlay').style.display = 'none';
    },

    handleApiOverlayClick(event) {
        if (event.target && event.target.id === 'api-config-overlay') {
            this.closeApiModal();
        }
    },

    toggleApiKeyVisibility() {
        const input = document.getElementById('api-key');
        const btn = document.getElementById('toggle-key-btn');
        if (!input) return;
        if (input.type === 'password') {
            input.type = 'text';
            btn.textContent = '🙈';
        } else {
            input.type = 'password';
            btn.textContent = '👁️';
        }
    },

    _collectApiForm() {
        return {
            provider: this.selectedProviderId || 'custom',
            protocol: document.getElementById('api-protocol').value,
            baseUrl: document.getElementById('api-base-url').value.trim(),
            model: document.getElementById('api-model').value.trim(),
            apiKey: document.getElementById('api-key').value.trim()
        };
    },

    async saveApiConfig() {
        const payload = this._collectApiForm();
        if (!payload.apiKey && payload.provider !== 'ollama') {
            this.showToast('请输入 API Key', 'error');
            return;
        }

        const saveBtn = document.getElementById('api-save-btn');
        saveBtn.disabled = true;
        saveBtn.textContent = '保存中...';

        try {
            const resp = await this.game.saveAIConfig(payload);
            if (resp.success) {
                this.aiConfigStatus = resp.data;
                // Immediately scrub plaintext key from DOM input
                const keyInput = document.getElementById('api-key');
                keyInput.value = '';
                keyInput.type = 'password';
                keyInput.placeholder = `已配置（${resp.data.maskedKey}），如需更换请重新输入`;

                this.updateApiStatusUI();
                this.showToast('AI API 配置已保存（仅存内存，不写磁盘）', 'success');
            } else {
                this.showToast('保存失败: ' + (resp.error || '未知错误'), 'error');
            }
        } finally {
            saveBtn.disabled = false;
            saveBtn.textContent = '💾 保存配置';
        }
    },

    async testApiConfig() {
        const payload = this._collectApiForm();
        const testBtn = document.getElementById('api-test-btn');
        const testBox = document.getElementById('api-test-result');

        testBtn.disabled = true;
        testBtn.textContent = '测试中...';
        testBox.style.display = 'block';
        testBox.className = 'api-test-result testing';
        testBox.textContent = '正在向目标厂商发送连通性探测...';

        try {
            const resp = await this.game.testAIConfig(payload);
            if (resp.success && resp.data && resp.data.ok) {
                testBox.className = 'api-test-result success';
                testBox.textContent = `✅ 连接成功（耗时 ${resp.data.latencyMs}ms，响应：${resp.data.reply || 'OK'}）`;
            } else {
                testBox.className = 'api-test-result error';
                testBox.textContent = `❌ 连接失败：${resp.error || '请检查 Base URL、模型名与 API Key'}`;
            }
        } finally {
            testBtn.disabled = false;
            testBtn.textContent = '🔌 测试连接';
        }
    },

    async deleteApiConfig() {
        const resp = await this.game.deleteAIConfig();

        // Wipe any browser storage keys & in-memory state regardless of backend status
        try {
            const keysToClear = [];
            for (let i = 0; i < localStorage.length; i++) {
                const k = localStorage.key(i);
                if (k && k.toLowerCase().includes('qixin')) keysToClear.push(k);
            }
            keysToClear.forEach(k => localStorage.removeItem(k));
            sessionStorage.clear();
        } catch (_) {
            // Ignore storage access errors in restricted browsers
        }

        // Scrub DOM form fields
        const keyInput = document.getElementById('api-key');
        if (keyInput) {
            keyInput.value = '';
            keyInput.type = 'password';
            keyInput.placeholder = '输入你的 API Key（仅存于后端运行内存）';
        }
        const testBox = document.getElementById('api-test-result');
        if (testBox) {
            testBox.style.display = 'none';
            testBox.textContent = '';
        }

        this.aiConfigStatus = { configured: false };
        this.updateApiStatusUI();

        if (resp && resp.success) {
            this.showToast('已一键删除 API，前后端内存与缓存已彻底清空', 'success');
        } else {
            this.showToast('已清除本地状态，后端清理返回异常: ' + (resp ? resp.error : '网络错误'), 'error');
        }
    },

    // ===== Screen Management =====

    showScreen(screenId) {
        document.querySelectorAll('.screen').forEach(s => s.classList.remove('active'));
        document.getElementById(screenId).classList.add('active');
    },

    // ===== Menu =====

    selectMode(mode) {
        this.selectedMode = mode;
        const panel = document.getElementById('settings-panel');
        panel.style.display = 'block';

        const title = document.getElementById('settings-title');
        title.textContent = mode === 'education' ? '📚 教育模式设置' : '⚔️ 万宁模式设置';

        const hintsRow = document.getElementById('hints-setting');
        hintsRow.style.display = mode === 'education' ? 'flex' : 'none';

        // Default board size for wanning
        if (mode === 'wanning' && this.boardSize > 9) {
            this.setBoardSize(7);
        }
    },

    setBoardSize(size) {
        this.boardSize = size;
        document.querySelectorAll('[data-size]').forEach(btn => {
            btn.classList.toggle('active', parseInt(btn.dataset.size) === size);
        });
    },

    setDifficulty(diff) {
        this.difficulty = diff;
        document.querySelectorAll('[data-diff]').forEach(btn => {
            btn.classList.toggle('active', parseInt(btn.dataset.diff) === diff);
        });
    },

    setHints(on) {
        this.hintsOn = on;
        document.querySelectorAll('[data-hints]').forEach(btn => {
            btn.classList.toggle('active', btn.dataset.hints === String(on));
        });
    },

    // ===== Game Start =====

    async startGame() {
        if (!this.selectedMode) return;

        // Create game on server
        const resp = await this.game.newGame(
            this.selectedMode,
            this.boardSize,
            this.difficulty,
            this.hintsOn
        );

        if (!resp.success) {
            this.showToast('创建游戏失败: ' + resp.error, 'error');
            return;
        }

        // Switch to game screen first (so canvas has dimensions)
        this.showScreen('game-screen');

        // Setup mode-specific UI
        const modeLabel = document.getElementById('game-mode-label');
        const eduPanel = document.getElementById('edu-panel');
        const wanningPanel = document.getElementById('wanning-panel');

        if (this.selectedMode === 'education') {
            modeLabel.textContent = '教育';
            eduPanel.style.display = 'block';
            wanningPanel.style.display = 'none';
        } else {
            modeLabel.textContent = '万宁';
            eduPanel.style.display = 'none';
            wanningPanel.style.display = 'block';
        }

        this.clearLog();
        this.addLog('对局开始！你执黑先行。', 'info');

        // Initialize board after screen layout is ready
        requestAnimationFrame(() => {
            this.board.init(this.boardSize);
            this.updateUI();
        });
    },

    // ===== Game Actions =====

    async handlePlayerMove(x, y) {
        if (this.isAIThinking || this.game.isProcessing) return;
        if (this.game.state && this.game.state.state === 'finished') return;

        // Player is always Black (1)
        if (this.game.state && this.game.state.currentTurn !== 1) return;

        try {
            const result = await this.game.makeMove(x, y);
            if (!result) return;

            // Animate placement
            this.board.animatePlacement(x, y);

            // Animate captures
            if (result.moveResult.captured && result.moveResult.captured.length > 0) {
                this.board.animateCapture(result.moveResult.captured);
                this.addLog(`提子 ${result.moveResult.captured.length} 枚！`, 'capture');
            }

            this.updateUI();

            // Check game end
            if (this.game.state.state === 'finished') {
                this.handleGameEnd();
                return;
            }

            // Trigger AI turn only if turn actually switched to White (respects double_move skill)
            if (this.game.state.currentTurn === 2) {
                await this.triggerAIMove();
            } else {
                this.addLog('连击生效！请继续落第二手。', 'skill');
            }
        } catch (err) {
            this.showToast(err.message, 'error');
        }
    },

    async triggerAIMove() {
        this.isAIThinking = true;
        document.getElementById('turn-indicator').textContent = 'AI思考中...';

        // Small delay for visual feedback
        await new Promise(r => setTimeout(r, 400 + Math.random() * 600));

        try {
            const result = await this.game.requestAIMove();
            if (!result) {
                this.addLog('AI 停了一手。', 'info');
                this.updateUI();
                return;
            }

            // AI resigned!
            if (result.resign) {
                this.addLog('AI 认输了！', 'capture');
                this.game.state = result.gameState;
                this.updateUI();
                this.handleGameEnd();
                return;
            }

            if (result.pass) {
                this.addLog('AI 停了一手。', 'info');
            } else if (result.move) {
                this.board.animatePlacement(result.move.x, result.move.y);
                if (result.moveResult && result.moveResult.captured && result.moveResult.captured.length > 0) {
                    this.board.animateCapture(result.moveResult.captured);
                    this.addLog(`AI 提子 ${result.moveResult.captured.length} 枚！`, 'capture');
                }
            }

            this.updateUI();

            // Check game end
            if (this.game.state.state === 'finished') {
                this.handleGameEnd();
            }
        } catch (err) {
            this.showToast('AI出错: ' + err.message, 'error');
        } finally {
            this.isAIThinking = false;
        }
    },

    async pass() {
        if (this.isAIThinking) return;
        const resp = await this.game.pass();
        if (resp.success) {
            this.addLog('你停了一手。', 'info');
            this.updateUI();

            if (this.game.state.state === 'finished') {
                this.handleGameEnd();
                return;
            }

            await this.triggerAIMove();
        }
    },

    async resign() {
        if (!confirm('确定要认输吗？')) return;
        const resp = await this.game.resign();
        if (resp.success) {
            this.addLog('你认输了。', 'info');
            this.handleGameEnd();
        }
    },

    async requestEndGame() {
        if (this.isAIThinking) return;
        if (!confirm('确定要终局计分吗？将按照中国规则（数子法）计算胜负。')) return;

        try {
            const resp = await this.game._post('/api/game/end', {
                gameId: this.game.gameId
            });
            if (resp.success) {
                this.game.state = resp.data.gameState;
                this.addLog('终局计分。', 'info');
                this.updateUI();
                this.handleGameEnd();
            } else {
                this.showToast(resp.error || '终局失败', 'error');
            }
        } catch (err) {
            this.showToast('终局失败: ' + err.message, 'error');
        }
    },

    async undo() {
        if (this.isAIThinking) return;
        // Undo twice (player + AI)
        let resp = await this.game.undo();
        if (resp.success) {
            resp = await this.game.undo();
        }
        if (resp.success) {
            this.addLog('悔棋成功。', 'info');
            this.updateUI();
        } else {
            this.showToast('无法悔棋', 'error');
        }
    },

    // ===== AI Features =====

    async getHint() {
        const hintText = document.getElementById('hint-text');
        hintText.textContent = '正在分析...';

        const resp = await this.game.getHint();
        if (resp.success) {
            const tag = resp.data.source === 'llm' ? '【AI 教练】' : '【本地提示】';
            hintText.textContent = `${tag}${resp.data.hint}`;
            this.addLog('获取了教练提示。', 'info');
        } else {
            hintText.textContent = '获取提示失败，请稍后再试。';
        }
    },

    async analyze() {
        const hintText = document.getElementById('hint-text');
        hintText.textContent = '正在深度分析...';

        const resp = await this.game.analyze();
        if (resp.success) {
            const analysis = resp.data.analysis;
            if (typeof analysis === 'object' && analysis !== null) {
                let text = '';
                if (analysis.assessment) text += `局势：${analysis.assessment}\n`;
                if (analysis.risk) text += `风险：${analysis.risk}\n`;
                if (analysis.suggestions && analysis.suggestions.length > 0) {
                    text += '建议：\n';
                    for (const s of analysis.suggestions) {
                        text += `  · (${s.x},${s.y}) ${s.reason}\n`;
                    }
                }
                hintText.textContent = text;
            } else {
                hintText.textContent = analysis;
            }
        } else {
            hintText.textContent = '分析失败，请稍后再试。';
        }
    },

    // ===== Skills (Wanning Mode) =====

    async castSkill(skillId) {
        if (this.isAIThinking) return;

        // Skills that need targeting
        const targetSkills = ['force_capture'];
        if (targetSkills.includes(skillId)) {
            this.board.enterTargeting(skillId);
            this.showToast('请在棋盘上选择目标', 'info');
            const btn = document.querySelector(`[data-skill="${skillId}"]`);
            if (btn) btn.classList.add('targeting');
            return;
        }

        // Non-targeting skills
        await this._executeCastSkill(skillId, 0, 0);
    },

    async handleSkillTarget(skillId, x, y) {
        document.querySelectorAll('.skill-btn.targeting').forEach(b => b.classList.remove('targeting'));
        await this._executeCastSkill(skillId, x, y);
    },

    async _executeCastSkill(skillId, x, y) {
        const resp = await this.game.castSkill(skillId, x, y);
        if (resp.success) {
            const result = resp.data.skillResult;
            if (result.skillEffect) {
                this.showVFX(result.skillEffect);
            }
            if (result.captured && result.captured.length > 0) {
                this.board.animateCapture(result.captured);
                this.addLog(`技能提子 ${result.captured.length} 枚！`, 'skill');
            }

            // Handle qi_vision buff
            if (skillId === 'qi_vision') {
                const libResp = await this.game.getLiberties();
                if (libResp.success) {
                    this.board.setLibertyMap(libResp.data);
                    setTimeout(() => this.board.clearLibertyMap(), 15000);
                }
            }

            // Handle god_move
            if (skillId === 'god_move') {
                this.showToast('AI正在思考最佳落点...', 'info');
                const analyzeResp = await this.game.analyze();
                if (analyzeResp.success && analyzeResp.data.analysis && analyzeResp.data.analysis.suggestions) {
                    const suggestions = analyzeResp.data.analysis.suggestions;
                    if (suggestions.length > 0) {
                        const chosen = suggestions[0];
                        await this.handlePlayerMove(chosen.x, chosen.y);
                    }
                }
            }

            this.addLog('释放技能！', 'skill');
            this.updateUI();
        } else {
            this.showToast(resp.error, 'error');
        }
    },

    // ===== Game End =====

    async handleGameEnd() {
        const state = this.game.state;
        const overlay = document.getElementById('result-overlay');
        const icon = document.getElementById('result-icon');
        const title = document.getElementById('result-title');
        const blackScore = document.getElementById('result-black-score');
        const whiteScore = document.getElementById('result-white-score');
        const reviewBox = document.getElementById('result-review');

        overlay.style.display = 'flex';

        if (state.result) {
            if (state.result.winner === 1) {
                icon.textContent = '🏆';
                title.textContent = '恭喜你赢了！';
            } else {
                icon.textContent = '💪';
                title.textContent = '再接再厉！';
            }
            blackScore.textContent = state.result.blackScore ? state.result.blackScore.toFixed(1) : '-';
            whiteScore.textContent = state.result.whiteScore ? state.result.whiteScore.toFixed(1) : '-';
        }

        // Get AI review
        reviewBox.innerHTML = '<p>正在生成复盘总结...</p>';
        const reviewResp = await this.game.getReview();
        reviewBox.innerHTML = '';
        const p = document.createElement('p');
        if (reviewResp.success) {
            p.textContent = reviewResp.data.review;
            if (reviewResp.data.blackScore) {
                blackScore.textContent = reviewResp.data.blackScore.toFixed(1);
            }
            if (reviewResp.data.whiteScore) {
                whiteScore.textContent = reviewResp.data.whiteScore.toFixed(1);
            }
        } else {
            p.textContent = '复盘生成失败，但不影响你的进步！';
        }
        reviewBox.appendChild(p);
    },

    async playAgain() {
        document.getElementById('result-overlay').style.display = 'none';
        await this.startGame();
    },

    backToMenu() {
        document.getElementById('result-overlay').style.display = 'none';
        this.showScreen('menu-screen');
    },

    // ===== UI Updates =====

    updateUI() {
        const state = this.game.state;
        if (!state) return;
        if (this.board.canvas.width === 0) return;

        // Update board
        this.board.updateState(
            state.board,
            state.lastMove,
            state.ko,
            state.currentTurn
        );

        // Update info
        document.getElementById('move-count').textContent = state.moveNumber || 0;
        document.getElementById('black-captures').textContent = `提子: ${state.blackCap || 0}`;
        document.getElementById('white-captures').textContent = `提子: ${state.whiteCap || 0}`;

        // Turn indicator
        const turnEl = document.getElementById('turn-indicator');
        if (state.state === 'finished') {
            turnEl.textContent = '对局结束';
        } else if (state.currentTurn === 1) {
            turnEl.textContent = '你的回合';
        } else {
            turnEl.textContent = 'AI思考中...';
        }

        // Wanning mode UI
        if (this.selectedMode === 'wanning') {
            this.updateWanningUI(state);
        }
    },

    updateWanningUI(state) {
        // Energy bar
        const energy = state.energy || 0;
        const maxEnergy = 20;
        const pct = Math.min(100, (energy / maxEnergy) * 100);
        document.getElementById('energy-fill').style.width = pct + '%';
        document.getElementById('energy-text').textContent = `${energy} / ${maxEnergy}`;

        // Skills
        const grid = document.getElementById('skills-grid');
        grid.innerHTML = '';

        if (state.skills) {
            for (const skill of state.skills) {
                const info = SKILL_INFO[skill.skillId] || {};
                const btn = document.createElement('button');
                btn.className = 'skill-btn';
                btn.dataset.skill = skill.skillId;

                const onCD = skill.cooldown > 0;
                const noEnergy = energy < skill.costEnergy;
                const noUses = skill.usesLeft <= 0;

                if (onCD) btn.classList.add('on-cooldown');
                if (noEnergy || noUses) btn.classList.add('no-energy');

                let statusText = `⚡${skill.costEnergy}`;
                if (onCD) statusText = `CD:${skill.cooldown}`;
                if (noUses) statusText = '已用完';

                const rarity = info.rarity || 'common';
                const usesText = skill.maxUses < 99 ? ` · 剩${skill.usesLeft}次` : '';

                btn.innerHTML = `
                    <span class="skill-icon">${info.icon || '⭐'}</span>
                    <span class="skill-info">
                        <span class="skill-name">${skill.name}</span>
                        <span class="skill-desc">${info.desc ? info.desc.substring(0, 20) + '...' : ''}</span>
                    </span>
                    <span class="skill-meta">
                        <span class="skill-type-tag">${info.typeTag || ''}</span>
                        <span class="skill-cost">${statusText}${usesText}</span>
                        <span class="rarity-dot ${rarity}"></span>
                    </span>
                `;

                if (!onCD && !noEnergy && !noUses) {
                    btn.onclick = (e) => {
                        e.stopPropagation();
                        this.castSkill(skill.skillId);
                    };
                }

                btn.oncontextmenu = (e) => {
                    e.preventDefault();
                    e.stopPropagation();
                    this.showSkillTooltip(skill.skillId, skill);
                };

                btn.onmouseenter = () => {
                    this.showSkillTooltip(skill.skillId, skill);
                };
                btn.onmouseleave = () => {
                    this._tooltipHideTimer = setTimeout(() => {
                        if (this.activeTooltipSkill === skill.skillId) {
                            this.hideSkillTooltip();
                        }
                    }, 300);
                };

                grid.appendChild(btn);
            }
        }
    },

    showSkillTooltip(skillId, skill) {
        clearTimeout(this._tooltipHideTimer);
        this.activeTooltipSkill = skillId;
        const info = SKILL_INFO[skillId];
        if (!info) return;

        const tooltip = document.getElementById('skill-tooltip');
        tooltip.style.display = 'block';

        document.getElementById('tooltip-icon').textContent = info.icon;
        document.getElementById('tooltip-name').textContent = skill.name;

        const rarityEl = document.getElementById('tooltip-rarity');
        rarityEl.textContent = info.rarityName;
        rarityEl.className = `tooltip-rarity ${info.rarity}`;

        document.getElementById('tooltip-type').textContent = `${info.type} · ${info.targeting}`;
        document.getElementById('tooltip-desc').textContent = info.desc;

        const statsEl = document.getElementById('tooltip-stats');
        let statsHtml = `<span class="tooltip-stat">消耗 <b>⚡${skill.costEnergy}</b></span>`;
        if (skill.maxCd > 0) statsHtml += `<span class="tooltip-stat">冷却 <b>${skill.maxCd}回合</b></span>`;
        if (skill.maxUses < 99) statsHtml += `<span class="tooltip-stat">限用 <b>${skill.usesLeft}/${skill.maxUses}次</b></span>`;
        statsEl.innerHTML = statsHtml;

        document.getElementById('tooltip-tip').textContent = `💡 ${info.tip}`;

        tooltip.onmouseenter = () => clearTimeout(this._tooltipHideTimer);
        tooltip.onmouseleave = () => this.hideSkillTooltip();
    },

    hideSkillTooltip() {
        this.activeTooltipSkill = null;
        document.getElementById('skill-tooltip').style.display = 'none';
    },

    // ===== Event Log =====

    addLog(message, type = 'info') {
        const entries = document.getElementById('log-entries');
        const entry = document.createElement('div');
        entry.className = `log-entry ${type}`;

        const time = new Date().toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' });
        entry.textContent = `[${time}] ${message}`;

        entries.insertBefore(entry, entries.firstChild);

        while (entries.children.length > 50) {
            entries.removeChild(entries.lastChild);
        }
    },

    clearLog() {
        document.getElementById('log-entries').innerHTML = '';
    },

    // ===== Rules Panel =====

    toggleRules() {
        const content = document.getElementById('rules-content');
        const toggle = document.getElementById('rules-toggle');
        if (content.style.display === 'none') {
            content.style.display = 'block';
            toggle.classList.add('open');
        } else {
            content.style.display = 'none';
            toggle.classList.remove('open');
        }
    },

    // ===== VFX =====

    showVFX(text) {
        const el = document.getElementById('vfx-text');
        el.textContent = text;
        el.style.display = 'block';

        el.style.animation = 'none';
        el.offsetHeight; // Trigger reflow
        el.style.animation = 'vfxPop 1.5s ease-out forwards';

        setTimeout(() => {
            el.style.display = 'none';
        }, 1500);
    },

    // ===== Toast =====

    showToast(message, type = 'info') {
        const container = document.getElementById('toast-container');
        const toast = document.createElement('div');
        toast.className = `toast ${type}`;
        toast.textContent = message;
        container.appendChild(toast);

        setTimeout(() => {
            if (toast.parentNode) toast.parentNode.removeChild(toast);
        }, 3000);
    }
};

// ===== Initialize on load =====
window.addEventListener('DOMContentLoaded', () => {
    App.init();
});
