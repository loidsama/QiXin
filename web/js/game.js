/**
 * GameClient - Manages game state and API communication
 */
class GameClient {
    constructor() {
        this.gameId = null;
        this.mode = 'education';
        this.boardSize = 9;
        this.difficulty = 3;
        this.hintsOn = true;
        this.state = null;
        this.isPlayerTurn = true;
        this.isProcessing = false;
    }

    /**
     * Create a new game
     */
    async newGame(mode, boardSize, difficulty, hintsOn) {
        this.mode = mode;
        this.boardSize = boardSize;
        this.difficulty = difficulty;
        this.hintsOn = hintsOn;

        const resp = await this._post('/api/game/new', {
            mode,
            boardSize,
            difficulty,
            hintsOn
        });

        if (resp.success) {
            this.gameId = resp.data.id;
            this.state = resp.data;
            this.isPlayerTurn = true;
        }
        return resp;
    }

    /**
     * Make a move
     */
    async makeMove(x, y) {
        if (this.isProcessing) return null;
        this.isProcessing = true;

        try {
            const resp = await this._post('/api/game/move', {
                gameId: this.gameId,
                x, y
            });

            if (resp.success) {
                this.state = resp.data.gameState;
                return resp.data;
            } else {
                throw new Error(resp.error);
            }
        } finally {
            this.isProcessing = false;
        }
    }

    /**
     * Request AI move
     */
    async requestAIMove() {
        if (this.isProcessing) return null;
        this.isProcessing = true;

        try {
            const resp = await this._post('/api/ai/move', {
                gameId: this.gameId
            });

            if (resp.success) {
                this.state = resp.data.gameState;
                return resp.data;
            }
            return null;
        } finally {
            this.isProcessing = false;
        }
    }

    /**
     * Pass turn
     */
    async pass() {
        const resp = await this._post('/api/game/pass', {
            gameId: this.gameId
        });
        if (resp.success) {
            this.state = resp.data;
        }
        return resp;
    }

    /**
     * Resign
     */
    async resign() {
        const resp = await this._post('/api/game/resign', {
            gameId: this.gameId
        });
        if (resp.success) {
            this.state = resp.data.gameState;
        }
        return resp;
    }

    /**
     * Undo last move
     */
    async undo() {
        const resp = await this._post('/api/game/undo', {
            gameId: this.gameId
        });
        if (resp.success) {
            this.state = resp.data;
        }
        return resp;
    }

    /**
     * Get current game state
     */
    async getState() {
        const resp = await this._get(`/api/game/state?gameId=${this.gameId}`);
        if (resp.success) {
            this.state = resp.data;
        }
        return resp;
    }

    /**
     * Get AI hint
     */
    async getHint() {
        return await this._post('/api/ai/hint', {
            gameId: this.gameId
        });
    }

    /**
     * Get AI analysis
     */
    async analyze() {
        return await this._post('/api/ai/analyze', {
            gameId: this.gameId
        });
    }

    /**
     * Get post-game review
     */
    async getReview() {
        return await this._post('/api/ai/review', {
            gameId: this.gameId
        });
    }

    /**
     * Cast skill (wanning mode)
     */
    async castSkill(skillId, targetX, targetY) {
        const resp = await this._post('/api/skill/cast', {
            gameId: this.gameId,
            skillId,
            targetX: targetX || 0,
            targetY: targetY || 0
        });
        if (resp.success) {
            this.state = resp.data.gameState;
        }
        return resp;
    }

    /**
     * Get liberty map
     */
    async getLiberties() {
        return await this._get(`/api/skill/liberties?gameId=${this.gameId}`);
    }

    /**
     * Get score
     */
    async getScore() {
        return await this._post('/api/game/score', {
            gameId: this.gameId
        });
    }

    // ===== AI API Config Endpoints =====

    async getAIConfig() {
        return await this._get('/api/config/ai');
    }

    async saveAIConfig(config) {
        return await this._post('/api/config/ai', config);
    }

    async testAIConfig(config) {
        return await this._post('/api/config/ai/test', config || {});
    }

    async deleteAIConfig() {
        return await this._delete('/api/config/ai');
    }

    // ===== HTTP Helpers =====

    async _post(url, data) {
        try {
            const resp = await fetch(url, {
                method: 'POST',
                cache: 'no-store',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(data)
            });
            return await resp.json();
        } catch (err) {
            return { success: false, error: err.message };
        }
    }

    async _get(url) {
        try {
            const resp = await fetch(url, { cache: 'no-store' });
            return await resp.json();
        } catch (err) {
            return { success: false, error: err.message };
        }
    }

    async _delete(url) {
        try {
            const resp = await fetch(url, {
                method: 'DELETE',
                cache: 'no-store'
            });
            return await resp.json();
        } catch (err) {
            return { success: false, error: err.message };
        }
    }
}
