/**
 * 游戏主逻辑模块
 * 管理游戏状态、游戏循环、碰撞检测、消行逻辑、计分系统
 */

import { Tetromino } from './tetromino.js';
import { Renderer } from './renderer.js';
import {
    COLS,
    ROWS,
    INITIAL_SPEED,
    MIN_SPEED,
    SPEED_DECREMENT,
    SCORE_SINGLE,
    SCORE_DOUBLE,
    SCORE_TRIPLE,
    SCORE_TETRIS,
    SCORE_SOFT_DROP,
    SCORE_HARD_DROP,
    GAME_STATES
} from './config.js';

export class Game {
    constructor(canvas, previewCanvas) {
        this.canvas = canvas;
        this.previewCanvas = previewCanvas;
        this.renderer = new Renderer(canvas, previewCanvas);
        this.board = null;
        this.currentPiece = null;
        this.nextPiece = null;
        this.score = 0;
        this.highScore = this._loadHighScore();
        this.linesCleared = 0;
        this.level = 1;
        this.state = GAME_STATES.IDLE;
        this.gameLoop = null;
        this.speed = INITIAL_SPEED;
        this.lastDropTime = 0;

        this._init();
    }

    _init() {
        this._resizeCanvas();
        window.addEventListener('resize', () => this._resizeCanvas());
        this.renderer.drawStartScreen(this.highScore);
    }

    _resizeCanvas() {
        this.renderer.resize();
        if (this.state === GAME_STATES.PLAYING) {
            this._render();
        } else if (this.state === GAME_STATES.PAUSED) {
            this._render();
            this.renderer.drawPauseScreen();
        } else if (this.state === GAME_STATES.IDLE) {
            this.renderer.drawStartScreen(this.highScore);
        } else if (this.state === GAME_STATES.GAME_OVER) {
            this._render();
            const isNewHighScore = this.score >= this.highScore && this.score > 0;
            this.renderer.drawGameOver(this.score, this.highScore, isNewHighScore);
        }
    }

    _loadHighScore() {
        const saved = localStorage.getItem('tetris_high_score');
        return saved ? parseInt(saved, 10) : 0;
    }

    _saveHighScore() {
        if (this.score > this.highScore) {
            this.highScore = this.score;
            localStorage.setItem('tetris_high_score', this.highScore.toString());
            return true;
        }
        return false;
    }

    _createEmptyBoard() {
        return Array.from({ length: ROWS }, () => Array(COLS).fill(null));
    }

    start() {
        if (this.state === GAME_STATES.PLAYING) {
            return;
        }

        this.board = this._createEmptyBoard();
        this.score = 0;
        this.linesCleared = 0;
        this.level = 1;
        this.speed = INITIAL_SPEED;
        this.state = GAME_STATES.PLAYING;
        this.nextPiece = new Tetromino();
        this._spawnNewPiece();
        this._startGameLoop();
    }

    _startGameLoop() {
        if (this.gameLoop) {
            cancelAnimationFrame(this.gameLoop);
        }
        this.lastDropTime = 0;
        this._gameLoopFunction = (time) => this._update(time);
        this.gameLoop = requestAnimationFrame(this._gameLoopFunction);
    }

    _update(currentTime) {
        if (this.state !== GAME_STATES.PLAYING) {
            this.gameLoop = requestAnimationFrame(this._gameLoopFunction);
            return;
        }

        if (this.lastDropTime === 0) {
            this.lastDropTime = currentTime;
        }

        const deltaTime = currentTime - this.lastDropTime;

        if (deltaTime >= this.speed) {
            this._moveDown();
            this.lastDropTime = currentTime;
        }

        this._render();
        this.gameLoop = requestAnimationFrame(this._gameLoopFunction);
    }

    _spawnNewPiece() {
        this.currentPiece = this.nextPiece;
        this.nextPiece = new Tetromino();

        if (this._checkCollision(this.currentPiece)) {
            this._gameOver();
        }
    }

    _checkCollision(piece, offsetX = 0, offsetY = 0, shape = null) {
        const pieceShape = shape || piece.getShape();
        const { x, y } = piece.getPosition();

        for (let row = 0; row < pieceShape.length; row++) {
            for (let col = 0; col < pieceShape[row].length; col++) {
                if (pieceShape[row][col]) {
                    const newX = x + col + offsetX;
                    const newY = y + row + offsetY;

                    if (newX < 0 || newX >= COLS || newY >= ROWS) {
                        return true;
                    }

                    if (newY >= 0 && this.board[newY][newX]) {
                        return true;
                    }
                }
            }
        }

        return false;
    }

    _moveLeft() {
        if (!this._checkCollision(this.currentPiece, -1, 0)) {
            this.currentPiece.moveLeft();
        }
    }

    _moveRight() {
        if (!this._checkCollision(this.currentPiece, 1, 0)) {
            this.currentPiece.moveRight();
        }
    }

    _moveDown() {
        if (!this._checkCollision(this.currentPiece, 0, 1)) {
            this.currentPiece.moveDown();
        } else {
            this._lockPiece();
        }
    }

    _softDrop() {
        if (!this._checkCollision(this.currentPiece, 0, 1)) {
            this.currentPiece.moveDown();
        } else {
            this._lockPiece();
        }
    }

    _hardDrop() {
        while (!this._checkCollision(this.currentPiece, 0, 1)) {
            this.currentPiece.moveDown();
        }
        this._lockPiece();
    }

    _rotate() {
        const rotatedShape = this.currentPiece.getRotatedShape();
        
        if (!this._checkCollision(this.currentPiece, 0, 0, rotatedShape)) {
            this.currentPiece.rotate();
        } else if (!this._checkCollision(this.currentPiece, -1, 0, rotatedShape)) {
            this.currentPiece.moveLeft();
            this.currentPiece.rotate();
        } else if (!this._checkCollision(this.currentPiece, 1, 0, rotatedShape)) {
            this.currentPiece.moveRight();
            this.currentPiece.rotate();
        } else if (!this._checkCollision(this.currentPiece, -2, 0, rotatedShape)) {
            this.currentPiece.moveLeft();
            this.currentPiece.moveLeft();
            this.currentPiece.rotate();
        } else if (!this._checkCollision(this.currentPiece, 2, 0, rotatedShape)) {
            this.currentPiece.moveRight();
            this.currentPiece.moveRight();
            this.currentPiece.rotate();
        }
    }

    _lockPiece() {
        const shape = this.currentPiece.getShape();
        const { x, y } = this.currentPiece.getPosition();
        const color = this.currentPiece.getColor();

        let isGameOver = false;

        if (y < 0) {
            isGameOver = true;
        }

        for (let row = 0; row < shape.length; row++) {
            for (let col = 0; col < shape[row].length; col++) {
                if (shape[row][col]) {
                    const boardY = y + row;
                    const boardX = x + col;

                    if (boardY < 0) {
                        isGameOver = true;
                    }

                    if (boardY >= 0) {
                        this.board[boardY][boardX] = color;
                    }
                }
            }
        }

        const isTopRowOccupied = this.board[0].some(cell => cell !== null);
        if (isTopRowOccupied) {
            isGameOver = true;
        }

        if (isGameOver) {
            this._gameOver();
            return;
        }

        this._clearLines();
        this._spawnNewPiece();
    }

    _clearLines() {
        let linesCleared = 0;

        for (let row = ROWS - 1; row >= 0; row--) {
            if (this.board[row].every(cell => cell !== null)) {
                this.board.splice(row, 1);
                this.board.unshift(Array(COLS).fill(null));
                linesCleared++;
                row++;
            }
        }

        if (linesCleared > 0) {
            this.linesCleared += linesCleared;
            this._addScore(linesCleared);
            this._updateLevel();
        }
    }

    _addScore(linesCleared) {
        switch (linesCleared) {
            case 1:
                this.score += SCORE_SINGLE * this.level;
                break;
            case 2:
                this.score += SCORE_DOUBLE * this.level;
                break;
            case 3:
                this.score += SCORE_TRIPLE * this.level;
                break;
            case 4:
                this.score += SCORE_TETRIS * this.level;
                break;
        }
    }

    _updateLevel() {
        const newLevel = Math.floor(this.linesCleared / 10) + 1;
        if (newLevel > this.level) {
            this.level = newLevel;
            this.speed = Math.max(MIN_SPEED, INITIAL_SPEED - (this.level - 1) * SPEED_DECREMENT);
        }
    }

    _gameOver() {
        this.state = GAME_STATES.GAME_OVER;
        cancelAnimationFrame(this.gameLoop);
        this.gameLoop = null;
        const isNewHighScore = this._saveHighScore();
        this.renderer.drawGameOver(this.score, this.highScore, isNewHighScore);
    }

    _render() {
        this.renderer.clear();
        this.renderer.drawBoard(this.board);
        this.renderer.drawPiece(this.currentPiece);
        this.renderer.drawGhostPiece(this.currentPiece, this.board);
        this.renderer.drawScore(this.score, this.highScore, this.level, this.linesCleared);
        this.renderer.drawNextPiece(this.nextPiece);
        this.renderer.drawControls();
    }

    togglePause() {
        if (this.state === GAME_STATES.PLAYING) {
            this.state = GAME_STATES.PAUSED;
            this.renderer.drawPauseScreen();
        } else if (this.state === GAME_STATES.PAUSED) {
            this.state = GAME_STATES.PLAYING;
            this.lastDropTime = 0;
        }
    }

    handleKeyDown(keyCode) {
        if (keyCode === 'Space') {
            if (this.state === GAME_STATES.IDLE || this.state === GAME_STATES.GAME_OVER) {
                this.start();
            } else if (this.state === GAME_STATES.PLAYING) {
                this._hardDrop();
            }
            return;
        }

        if (keyCode === 'KeyP') {
            if (this.state === GAME_STATES.PLAYING || this.state === GAME_STATES.PAUSED) {
                this.togglePause();
            }
            return;
        }

        if (this.state !== GAME_STATES.PLAYING) {
            return;
        }

        switch (keyCode) {
            case 'ArrowUp':
                this._rotate();
                break;
            case 'ArrowDown':
                this._softDrop();
                break;
            case 'ArrowLeft':
                this._moveLeft();
                break;
            case 'ArrowRight':
                this._moveRight();
                break;
        }
    }
}
