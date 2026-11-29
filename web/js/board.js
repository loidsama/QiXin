/**
 * GoBoard - Canvas-based Go board renderer
 * Renders a beautiful wooden Go board with realistic stones
 */
class GoBoard {
    constructor(canvasId) {
        this.canvas = document.getElementById(canvasId);
        this.ctx = this.canvas.getContext('2d');
        this.size = 9;
        this.cellSize = 48;
        this.padding = 36;
        this.stoneRadius = 0;
        this.grid = [];
        this.lastMove = null;
        this.ko = null;
        this.hoverPos = null;
        this.currentPlayer = 1;
        this.libertyMap = null;
        this.targetingMode = false;
        this.targetingSkill = null;

        // Callbacks
        this.onMove = null;
        this.onSkillTarget = null;

        // Pre-rendered textures
        this.woodTexture = null;
        this.blackStoneGrad = null;
        this.whiteStoneGrad = null;

        // Animation
        this.captureAnimations = [];
        this.lastPlacedStone = null;
        this.placeAnimProgress = 1;

        this._setupEvents();
    }

    /**
     * Initialize the board with given size
     */
    init(size) {
        this.size = size;

        // Calculate dimensions
        const maxDim = Math.min(window.innerWidth * 0.5, window.innerHeight - 80);
        this.cellSize = Math.floor((maxDim - this.padding * 2) / (size - 1));
        if (this.cellSize < 28) this.cellSize = 28;
        if (this.cellSize > 56) this.cellSize = 56;

        this.stoneRadius = this.cellSize * 0.44;

        const totalSize = this.cellSize * (size - 1) + this.padding * 2;
        this.canvas.width = totalSize;
        this.canvas.height = totalSize;

        // Initialize empty grid
        this.grid = [];
        for (let y = 0; y < size; y++) {
            this.grid[y] = [];
            for (let x = 0; x < size; x++) {
                this.grid[y][x] = 0;
            }
        }

        this.lastMove = null;
        this.ko = null;
        this.libertyMap = null;

        // Generate wood texture
        this._generateWoodTexture();

        this.draw();
    }

    /**
     * Update board state from server data
     */
    updateState(boardGrid, lastMove, ko, currentPlayer) {
        this.grid = boardGrid;
        this.lastMove = lastMove;
        this.ko = ko;
        this.currentPlayer = currentPlayer;
        this.draw();
    }

    /**
     * Set liberty map for qi_vision display
     */
    setLibertyMap(libMap) {
        this.libertyMap = libMap;
        this.draw();
    }

    clearLibertyMap() {
        this.libertyMap = null;
        this.draw();
    }

    /**
     * Enter targeting mode for skill
     */
    enterTargeting(skillId) {
        this.targetingMode = true;
        this.targetingSkill = skillId;
        this.canvas.style.cursor = 'crosshair';
    }

    exitTargeting() {
        this.targetingMode = false;
        this.targetingSkill = null;
        this.canvas.style.cursor = 'pointer';
    }

    /**
     * Play capture animation
     */
    animateCapture(points) {
        for (const p of points) {
            this.captureAnimations.push({
                x: p.x,
                y: p.y,
                progress: 0,
                startTime: performance.now()
            });
        }
        this._animateLoop();
    }

    /**
     * Play stone placement animation
     */
    animatePlacement(x, y) {
        this.lastPlacedStone = { x, y };
        this.placeAnimProgress = 0;
        this._animatePlaceLoop();
    }

    // ===== Private Methods =====

    _setupEvents() {
        this.canvas.addEventListener('mousemove', (e) => {
            const pos = this._canvasToBoard(e.offsetX, e.offsetY);
            if (pos && pos.x >= 0 && pos.x < this.size && pos.y >= 0 && pos.y < this.size) {
                this.hoverPos = pos;
            } else {
                this.hoverPos = null;
            }
            this.draw();
        });

        this.canvas.addEventListener('mouseleave', () => {
            this.hoverPos = null;
            this.draw();
        });

        this.canvas.addEventListener('click', (e) => {
            const pos = this._canvasToBoard(e.offsetX, e.offsetY);
            if (!pos) return;

            if (this.targetingMode && this.onSkillTarget) {
                this.onSkillTarget(this.targetingSkill, pos.x, pos.y);
                this.exitTargeting();
            } else if (this.onMove) {
                this.onMove(pos.x, pos.y);
            }
        });
    }

    _canvasToBoard(cx, cy) {
        const x = Math.round((cx - this.padding) / this.cellSize);
        const y = Math.round((cy - this.padding) / this.cellSize);
        if (x < 0 || x >= this.size || y < 0 || y >= this.size) return null;

        // Check if click is close enough to intersection
        const bx = x * this.cellSize + this.padding;
        const by = y * this.cellSize + this.padding;
        const dist = Math.sqrt((cx - bx) ** 2 + (cy - by) ** 2);
        if (dist > this.cellSize * 0.48) return null;

        return { x, y };
    }

    _boardToCanvas(bx, by) {
        return {
            x: bx * this.cellSize + this.padding,
            y: by * this.cellSize + this.padding
        };
    }

    /**
     * Generate procedural wood texture
     */
    _generateWoodTexture() {
        const w = this.canvas.width;
        const h = this.canvas.height;
        const offscreen = document.createElement('canvas');
        offscreen.width = w;
        offscreen.height = h;
        const ctx = offscreen.getContext('2d');

        // Base wood color
        const baseGrad = ctx.createLinearGradient(0, 0, w, h);
        baseGrad.addColorStop(0, '#e0b06e');
        baseGrad.addColorStop(0.3, '#d4a554');
        baseGrad.addColorStop(0.5, '#dbb068');
        baseGrad.addColorStop(0.7, '#c99b4a');
        baseGrad.addColorStop(1, '#d6a85c');
        ctx.fillStyle = baseGrad;
        ctx.fillRect(0, 0, w, h);

        // Wood grain lines
        ctx.globalAlpha = 0.08;
        for (let i = 0; i < 60; i++) {
            const y = Math.random() * h;
            const thickness = 0.5 + Math.random() * 2;
            const wave = 3 + Math.random() * 6;

            ctx.beginPath();
            ctx.strokeStyle = Math.random() > 0.5 ? '#8B6914' : '#A0782C';
            ctx.lineWidth = thickness;

            ctx.moveTo(0, y);
            for (let x = 0; x <= w; x += 4) {
                const yOffset = Math.sin(x * 0.01 + i) * wave + Math.sin(x * 0.005) * wave * 0.5;
                ctx.lineTo(x, y + yOffset);
            }
            ctx.stroke();
        }

        // Subtle noise texture
        ctx.globalAlpha = 0.03;
        for (let i = 0; i < 3000; i++) {
            const x = Math.random() * w;
            const y = Math.random() * h;
            const s = 1 + Math.random() * 2;
            ctx.fillStyle = Math.random() > 0.5 ? '#000' : '#fff';
            ctx.fillRect(x, y, s, s);
        }

        // Warm vignette
        ctx.globalAlpha = 1;
        const vignetteGrad = ctx.createRadialGradient(w / 2, h / 2, w * 0.2, w / 2, h / 2, w * 0.7);
        vignetteGrad.addColorStop(0, 'rgba(0,0,0,0)');
        vignetteGrad.addColorStop(1, 'rgba(60,30,0,0.15)');
        ctx.fillStyle = vignetteGrad;
        ctx.fillRect(0, 0, w, h);

        this.woodTexture = offscreen;
    }

    /**
     * Main draw function
     */
    draw() {
        const ctx = this.ctx;
        const w = this.canvas.width;
        const h = this.canvas.height;

        // Draw wood texture
        if (this.woodTexture) {
            ctx.drawImage(this.woodTexture, 0, 0);
        } else {
            ctx.fillStyle = '#d4a554';
            ctx.fillRect(0, 0, w, h);
        }

        this._drawGrid();
        this._drawStarPoints();
        this._drawCoordinates();
        this._drawStones();
        this._drawLastMove();
        this._drawHover();
        this._drawKoMark();
        this._drawLiberties();
        this._drawCaptureAnimations();
    }

    _drawGrid() {
        const ctx = this.ctx;
        ctx.strokeStyle = 'rgba(40, 25, 10, 0.7)';
        ctx.lineWidth = 1;

        for (let i = 0; i < this.size; i++) {
            const pos = i * this.cellSize + this.padding;

            // Horizontal
            ctx.beginPath();
            ctx.moveTo(this.padding, pos);
            ctx.lineTo(this.padding + (this.size - 1) * this.cellSize, pos);
            ctx.stroke();

            // Vertical
            ctx.beginPath();
            ctx.moveTo(pos, this.padding);
            ctx.lineTo(pos, this.padding + (this.size - 1) * this.cellSize);
            ctx.stroke();
        }

        // Thicker border
        ctx.strokeStyle = 'rgba(40, 25, 10, 0.85)';
        ctx.lineWidth = 2;
        ctx.strokeRect(
            this.padding,
            this.padding,
            (this.size - 1) * this.cellSize,
            (this.size - 1) * this.cellSize
        );
    }

    _drawStarPoints() {
        const ctx = this.ctx;
        const points = this._getStarPoints();
        const radius = Math.max(3, this.cellSize * 0.08);

        ctx.fillStyle = 'rgba(40, 25, 10, 0.8)';
        for (const p of points) {
            const { x, y } = this._boardToCanvas(p.x, p.y);
            ctx.beginPath();
            ctx.arc(x, y, radius, 0, Math.PI * 2);
            ctx.fill();
        }
    }

    _getStarPoints() {
        switch (this.size) {
            case 7: return [{ x: 3, y: 3 }];
            case 9: return [
                { x: 2, y: 2 }, { x: 6, y: 2 }, { x: 4, y: 4 },
                { x: 2, y: 6 }, { x: 6, y: 6 }
            ];
            case 13: return [
                { x: 3, y: 3 }, { x: 9, y: 3 }, { x: 6, y: 6 },
                { x: 3, y: 9 }, { x: 9, y: 9 }
            ];
            case 19: return [
                { x: 3, y: 3 }, { x: 9, y: 3 }, { x: 15, y: 3 },
                { x: 3, y: 9 }, { x: 9, y: 9 }, { x: 15, y: 9 },
                { x: 3, y: 15 }, { x: 9, y: 15 }, { x: 15, y: 15 }
            ];
            default: return [];
        }
    }

    _drawCoordinates() {
        const ctx = this.ctx;
        ctx.font = `${Math.max(10, this.cellSize * 0.24)}px 'Noto Sans SC', sans-serif`;
        ctx.fillStyle = 'rgba(60, 40, 15, 0.5)';
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';

        const letters = 'ABCDEFGHJKLMNOPQRST'; // skip I

        for (let i = 0; i < this.size; i++) {
            const pos = i * this.cellSize + this.padding;

            // Top letters
            ctx.fillText(letters[i], pos, this.padding * 0.4);
            // Bottom letters
            ctx.fillText(letters[i], pos, this.canvas.height - this.padding * 0.4);

            // Left numbers
            ctx.fillText(String(this.size - i), this.padding * 0.35, pos);
            // Right numbers
            ctx.fillText(String(this.size - i), this.canvas.width - this.padding * 0.35, pos);
        }
    }

    _drawStones() {
        const ctx = this.ctx;

        for (let y = 0; y < this.size; y++) {
            for (let x = 0; x < this.size; x++) {
                const stone = this.grid[y][x];
                if (stone === 0) continue;

                const { x: cx, y: cy } = this._boardToCanvas(x, y);

                // Skip if being animated for placement
                if (this.lastPlacedStone && this.lastPlacedStone.x === x &&
                    this.lastPlacedStone.y === y && this.placeAnimProgress < 1) {
                    const scale = 0.5 + this.placeAnimProgress * 0.5;
                    this._drawStone(cx, cy, stone, this.stoneRadius * scale, 1);
                } else {
                    this._drawStone(cx, cy, stone, this.stoneRadius, 1);
                }
            }
        }
    }

    _drawStone(cx, cy, color, radius, alpha) {
        const ctx = this.ctx;
        ctx.save();
        ctx.globalAlpha = alpha;

        // Shadow
        ctx.beginPath();
        ctx.arc(cx + 2, cy + 2, radius, 0, Math.PI * 2);
        ctx.fillStyle = 'rgba(0,0,0,0.3)';
        ctx.fill();

        if (color === 1) {
            // Black stone
            const grad = ctx.createRadialGradient(
                cx - radius * 0.3, cy - radius * 0.3, radius * 0.1,
                cx, cy, radius
            );
            grad.addColorStop(0, '#666');
            grad.addColorStop(0.4, '#333');
            grad.addColorStop(0.8, '#1a1a1a');
            grad.addColorStop(1, '#000');

            ctx.beginPath();
            ctx.arc(cx, cy, radius, 0, Math.PI * 2);
            ctx.fillStyle = grad;
            ctx.fill();

            // Highlight
            const highlight = ctx.createRadialGradient(
                cx - radius * 0.35, cy - radius * 0.35, 0,
                cx - radius * 0.35, cy - radius * 0.35, radius * 0.5
            );
            highlight.addColorStop(0, 'rgba(255,255,255,0.25)');
            highlight.addColorStop(1, 'rgba(255,255,255,0)');
            ctx.fillStyle = highlight;
            ctx.fill();
        } else {
            // White stone
            const grad = ctx.createRadialGradient(
                cx - radius * 0.25, cy - radius * 0.25, radius * 0.1,
                cx, cy, radius
            );
            grad.addColorStop(0, '#ffffff');
            grad.addColorStop(0.5, '#f0f0f0');
            grad.addColorStop(0.85, '#ddd');
            grad.addColorStop(1, '#bbb');

            ctx.beginPath();
            ctx.arc(cx, cy, radius, 0, Math.PI * 2);
            ctx.fillStyle = grad;
            ctx.fill();

            // Subtle edge
            ctx.beginPath();
            ctx.arc(cx, cy, radius, 0, Math.PI * 2);
            ctx.strokeStyle = 'rgba(0,0,0,0.1)';
            ctx.lineWidth = 0.5;
            ctx.stroke();
        }

        ctx.restore();
    }

    _drawLastMove() {
        if (!this.lastMove) return;
        const ctx = this.ctx;
        const { x: cx, y: cy } = this._boardToCanvas(this.lastMove.x, this.lastMove.y);
        const stone = this.grid[this.lastMove.y][this.lastMove.x];

        ctx.beginPath();
        ctx.arc(cx, cy, this.stoneRadius * 0.28, 0, Math.PI * 2);
        ctx.fillStyle = stone === 1 ? 'rgba(255,255,255,0.7)' : 'rgba(0,0,0,0.5)';
        ctx.fill();
    }

    _drawHover() {
        if (!this.hoverPos) return;
        const { x, y } = this.hoverPos;
        if (this.grid[y] && this.grid[y][x] !== 0) return;

        const { x: cx, y: cy } = this._boardToCanvas(x, y);

        if (this.targetingMode) {
            // Red targeting cursor
            const ctx = this.ctx;
            ctx.save();
            ctx.strokeStyle = 'rgba(255,80,60,0.8)';
            ctx.lineWidth = 2;
            const r = this.stoneRadius * 0.6;
            ctx.beginPath();
            ctx.arc(cx, cy, r, 0, Math.PI * 2);
            ctx.stroke();
            ctx.beginPath();
            ctx.moveTo(cx - r * 1.3, cy);
            ctx.lineTo(cx + r * 1.3, cy);
            ctx.moveTo(cx, cy - r * 1.3);
            ctx.lineTo(cx, cy + r * 1.3);
            ctx.stroke();
            ctx.restore();
        } else {
            // Ghost stone
            const color = this.currentPlayer;
            this._drawStone(cx, cy, color, this.stoneRadius, 0.35);
        }
    }

    _drawKoMark() {
        if (!this.ko) return;
        const ctx = this.ctx;
        const { x: cx, y: cy } = this._boardToCanvas(this.ko.x, this.ko.y);

        ctx.save();
        ctx.strokeStyle = 'rgba(255,60,60,0.6)';
        ctx.lineWidth = 2;
        const s = this.cellSize * 0.18;
        ctx.beginPath();
        ctx.moveTo(cx - s, cy - s);
        ctx.lineTo(cx + s, cy + s);
        ctx.moveTo(cx + s, cy - s);
        ctx.lineTo(cx - s, cy + s);
        ctx.stroke();
        ctx.restore();
    }

    _drawLiberties() {
        if (!this.libertyMap) return;
        const ctx = this.ctx;
        ctx.save();
        ctx.font = `bold ${Math.max(10, this.cellSize * 0.28)}px sans-serif`;
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';

        for (const [key, libs] of Object.entries(this.libertyMap)) {
            const [x, y] = key.split(',').map(Number);
            const { x: cx, y: cy } = this._boardToCanvas(x, y);
            const stone = this.grid[y][x];

            let bgColor, textColor;
            if (libs <= 1) {
                bgColor = 'rgba(255,40,40,0.8)';
                textColor = '#fff';
            } else if (libs <= 2) {
                bgColor = 'rgba(255,160,40,0.8)';
                textColor = '#fff';
            } else {
                bgColor = 'rgba(40,180,80,0.7)';
                textColor = '#fff';
            }

            const r = this.cellSize * 0.18;
            ctx.fillStyle = bgColor;
            ctx.beginPath();
            ctx.arc(cx + this.stoneRadius * 0.5, cy - this.stoneRadius * 0.5, r, 0, Math.PI * 2);
            ctx.fill();

            ctx.fillStyle = textColor;
            ctx.fillText(String(libs), cx + this.stoneRadius * 0.5, cy - this.stoneRadius * 0.5);
        }

        ctx.restore();
    }

    _drawCaptureAnimations() {
        const now = performance.now();
        const ctx = this.ctx;

        this.captureAnimations = this.captureAnimations.filter(anim => {
            const elapsed = now - anim.startTime;
            const duration = 600;
            if (elapsed > duration) return false;

            const progress = elapsed / duration;
            const { x: cx, y: cy } = this._boardToCanvas(anim.x, anim.y);

            ctx.save();
            ctx.globalAlpha = 1 - progress;

            // Expanding ring
            ctx.beginPath();
            ctx.arc(cx, cy, this.stoneRadius * (1 + progress * 0.8), 0, Math.PI * 2);
            ctx.strokeStyle = 'rgba(255,200,60,0.8)';
            ctx.lineWidth = 2;
            ctx.stroke();

            // Particles
            for (let i = 0; i < 6; i++) {
                const angle = (i / 6) * Math.PI * 2 + progress * 2;
                const dist = progress * this.cellSize * 0.8;
                const px = cx + Math.cos(angle) * dist;
                const py = cy + Math.sin(angle) * dist;
                const ps = 2 * (1 - progress);

                ctx.fillStyle = 'rgba(255,200,60,0.6)';
                ctx.beginPath();
                ctx.arc(px, py, ps, 0, Math.PI * 2);
                ctx.fill();
            }

            ctx.restore();
            return true;
        });

        if (this.captureAnimations.length > 0) {
            requestAnimationFrame(() => this.draw());
        }
    }

    _animateLoop() {
        if (this.captureAnimations.length > 0) {
            this.draw();
            requestAnimationFrame(() => this._animateLoop());
        }
    }

    _animatePlaceLoop() {
        if (this.placeAnimProgress < 1) {
            this.placeAnimProgress += 0.15;
            if (this.placeAnimProgress > 1) this.placeAnimProgress = 1;
            this.draw();
            requestAnimationFrame(() => this._animatePlaceLoop());
        }
    }
}
