/**
 * 渲染模块
 * 负责所有Canvas绘制逻辑
 */

import {
    COLS,
    ROWS,
    CELL_SIZE,
    PREVIEW_CELL_SIZE,
    COLORS
} from './config.js';

export class Renderer {
    constructor(canvas, previewCanvas) {
        this.canvas = canvas;
        this.previewCanvas = previewCanvas;
        this.ctx = canvas.getContext('2d');
        this.previewCtx = previewCanvas.getContext('2d');
        this.boardOffsetX = 0;
        this.boardOffsetY = 0;
        this.previewOffsetX = 0;
        this.previewOffsetY = 0;

        this.resize();
    }

    resize() {
        const container = this.canvas.parentElement;
        const containerWidth = container.clientWidth;
        const containerHeight = container.clientHeight;

        const boardWidth = COLS * CELL_SIZE;
        const boardHeight = ROWS * CELL_SIZE;
        const infoPanelWidth = 200;
        const totalWidth = boardWidth + infoPanelWidth + 40;
        const totalHeight = Math.max(boardHeight, 500);

        const scale = Math.min(
            containerWidth / totalWidth,
            containerHeight / totalHeight,
            1.2
        );

        this.canvas.width = totalWidth * scale;
        this.canvas.height = totalHeight * scale;

        this.boardOffsetX = 20 * scale;
        this.boardOffsetY = (this.canvas.height - boardHeight * scale) / 2;
        this.cellSize = CELL_SIZE * scale;

        const previewWidth = 4 * PREVIEW_CELL_SIZE * scale;
        const previewHeight = 4 * PREVIEW_CELL_SIZE * scale;
        this.previewCanvas.width = previewWidth;
        this.previewCanvas.height = previewHeight;
        this.previewOffsetX = this.boardOffsetX + boardWidth * scale + 20 * scale;
        this.previewOffsetY = this.boardOffsetY + 20 * scale;
        this.previewCellSize = PREVIEW_CELL_SIZE * scale;
    }

    clear() {
        this.ctx.fillStyle = COLORS.BACKGROUND;
        this.ctx.fillRect(0, 0, this.canvas.width, this.canvas.height);
        this._drawGrid();
        this._drawInfoPanel();
    }

    _drawGrid() {
        this.ctx.strokeStyle = COLORS.GRID;
        this.ctx.lineWidth = 1;

        for (let col = 0; col <= COLS; col++) {
            const x = this.boardOffsetX + col * this.cellSize;
            this.ctx.beginPath();
            this.ctx.moveTo(x, this.boardOffsetY);
            this.ctx.lineTo(x, this.boardOffsetY + ROWS * this.cellSize);
            this.ctx.stroke();
        }

        for (let row = 0; row <= ROWS; row++) {
            const y = this.boardOffsetY + row * this.cellSize;
            this.ctx.beginPath();
            this.ctx.moveTo(this.boardOffsetX, y);
            this.ctx.lineTo(this.boardOffsetX + COLS * this.cellSize, y);
            this.ctx.stroke();
        }

        this.ctx.strokeStyle = COLORS.BOARD_BORDER;
        this.ctx.lineWidth = 3;
        this.ctx.strokeRect(
            this.boardOffsetX,
            this.boardOffsetY,
            COLS * this.cellSize,
            ROWS * this.cellSize
        );
    }

    _drawInfoPanel() {
        const panelX = this.boardOffsetX + COLS * this.cellSize + 20 * (this.cellSize / CELL_SIZE);
        const panelWidth = 180 * (this.cellSize / CELL_SIZE);

        this.ctx.fillStyle = COLORS.PANEL_BACKGROUND;
        this.ctx.fillRect(
            panelX,
            this.boardOffsetY,
            panelWidth,
            ROWS * this.cellSize
        );

        this.ctx.strokeStyle = COLORS.PANEL_BORDER;
        this.ctx.lineWidth = 2;
        this.ctx.strokeRect(
            panelX,
            this.boardOffsetY,
            panelWidth,
            ROWS * this.cellSize
        );
    }

    _drawCell(x, y, color, cellSize, offsetX, offsetY, isGhost = false) {
        const ctx = this.ctx;

        if (isGhost) {
            ctx.globalAlpha = 0.3;
        }

        ctx.fillStyle = color;
        ctx.fillRect(
            offsetX + x * cellSize + 1,
            offsetY + y * cellSize + 1,
            cellSize - 2,
            cellSize - 2
        );

        ctx.fillStyle = 'rgba(255, 255, 255, 0.3)';
        ctx.fillRect(
            offsetX + x * cellSize + 1,
            offsetY + y * cellSize + 1,
            cellSize - 2,
            (cellSize - 2) * 0.3
        );

        ctx.fillStyle = 'rgba(0, 0, 0, 0.2)';
        ctx.fillRect(
            offsetX + x * cellSize + 1,
            offsetY + y * cellSize + (cellSize - 2) * 0.7 + 1,
            cellSize - 2,
            (cellSize - 2) * 0.3
        );

        ctx.strokeStyle = 'rgba(0, 0, 0, 0.5)';
        ctx.lineWidth = 1;
        ctx.strokeRect(
            offsetX + x * cellSize + 1,
            offsetY + y * cellSize + 1,
            cellSize - 2,
            cellSize - 2
        );

        ctx.globalAlpha = 1;
    }

    drawBoard(board) {
        for (let row = 0; row < ROWS; row++) {
            for (let col = 0; col < COLS; col++) {
                if (board[row][col]) {
                    this._drawCell(
                        col,
                        row,
                        board[row][col],
                        this.cellSize,
                        this.boardOffsetX,
                        this.boardOffsetY
                    );
                }
            }
        }
    }

    drawPiece(piece) {
        const shape = piece.getShape();
        const { x, y } = piece.getPosition();
        const color = piece.getColor();

        for (let row = 0; row < shape.length; row++) {
            for (let col = 0; col < shape[row].length; col++) {
                if (shape[row][col]) {
                    const boardY = y + row;
                    if (boardY >= 0) {
                        this._drawCell(
                            x + col,
                            boardY,
                            color,
                            this.cellSize,
                            this.boardOffsetX,
                            this.boardOffsetY
                        );
                    }
                }
            }
        }
    }

    drawGhostPiece(piece, board) {
        const shape = piece.getShape();
        const { x, y } = piece.getPosition();
        const color = piece.getColor();

        let ghostY = y;
        while (this._canMove(shape, x, ghostY + 1, board)) {
            ghostY++;
        }

        if (ghostY === y) {
            return;
        }

        for (let row = 0; row < shape.length; row++) {
            for (let col = 0; col < shape[row].length; col++) {
                if (shape[row][col]) {
                    const boardY = ghostY + row;
                    if (boardY >= 0) {
                        this._drawCell(
                            x + col,
                            boardY,
                            color,
                            this.cellSize,
                            this.boardOffsetX,
                            this.boardOffsetY,
                            true
                        );
                    }
                }
            }
        }
    }

    _canMove(shape, x, y, board) {
        for (let row = 0; row < shape.length; row++) {
            for (let col = 0; col < shape[row].length; col++) {
                if (shape[row][col]) {
                    const newX = x + col;
                    const newY = y + row;

                    if (newX < 0 || newX >= COLS || newY >= ROWS) {
                        return false;
                    }

                    if (newY >= 0 && board[newY][newX]) {
                        return false;
                    }
                }
            }
        }
        return true;
    }

    drawNextPiece(piece) {
        const panelX = this.boardOffsetX + COLS * this.cellSize + 20 * (this.cellSize / CELL_SIZE);
        const panelWidth = 180 * (this.cellSize / CELL_SIZE);
        const titleY = this.boardOffsetY + 20 * (this.cellSize / CELL_SIZE);

        this.ctx.fillStyle = COLORS.TEXT;
        this.ctx.font = `bold ${16 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'top';
        this.ctx.fillText('下一个', panelX + panelWidth / 2, titleY);

        const shape = piece.getShape();
        const color = piece.getColor();
        const previewSize = 4 * this.previewCellSize;
        const previewX = panelX + (panelWidth - previewSize) / 2;
        const previewY = titleY + 30 * (this.cellSize / CELL_SIZE);

        const shapeWidth = shape[0].length;
        const shapeHeight = shape.length;
        const offsetX = (4 - shapeWidth) / 2;
        const offsetY = (4 - shapeHeight) / 2;

        for (let row = 0; row < shape.length; row++) {
            for (let col = 0; col < shape[row].length; col++) {
                if (shape[row][col]) {
                    this._drawCell(
                        offsetX + col,
                        offsetY + row,
                        color,
                        this.previewCellSize,
                        previewX,
                        previewY
                    );
                }
            }
        }
    }

    drawScore(score, highScore, level, linesCleared) {
        const panelX = this.boardOffsetX + COLS * this.cellSize + 20 * (this.cellSize / CELL_SIZE);
        const panelWidth = 180 * (this.cellSize / CELL_SIZE);
        const startY = this.boardOffsetY + 180 * (this.cellSize / CELL_SIZE);
        const lineHeight = 50 * (this.cellSize / CELL_SIZE);

        this.ctx.fillStyle = COLORS.TEXT;
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'top';

        this.ctx.font = `bold ${14 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.fillText('分数', panelX + panelWidth / 2, startY);
        this.ctx.font = `bold ${20 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.fillText(score.toString(), panelX + panelWidth / 2, startY + 20 * (this.cellSize / CELL_SIZE));

        this.ctx.font = `bold ${14 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.fillText('最高分', panelX + panelWidth / 2, startY + lineHeight);
        this.ctx.font = `bold ${18 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.fillText(highScore.toString(), panelX + panelWidth / 2, startY + lineHeight + 20 * (this.cellSize / CELL_SIZE));

        this.ctx.font = `bold ${14 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.fillText('等级', panelX + panelWidth / 2, startY + lineHeight * 2);
        this.ctx.font = `bold ${18 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.fillText(level.toString(), panelX + panelWidth / 2, startY + lineHeight * 2 + 20 * (this.cellSize / CELL_SIZE));

        this.ctx.font = `bold ${14 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.fillText('消除行数', panelX + panelWidth / 2, startY + lineHeight * 3);
        this.ctx.font = `bold ${18 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.fillText(linesCleared.toString(), panelX + panelWidth / 2, startY + lineHeight * 3 + 20 * (this.cellSize / CELL_SIZE));
    }

    drawControls() {
        const panelX = this.boardOffsetX + COLS * this.cellSize + 20 * (this.cellSize / CELL_SIZE);
        const panelWidth = 180 * (this.cellSize / CELL_SIZE);
        const startY = this.boardOffsetY + ROWS * this.cellSize - 180 * (this.cellSize / CELL_SIZE);

        this.ctx.fillStyle = COLORS.TEXT;
        this.ctx.font = `bold ${12 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'top';

        this.ctx.fillText('操作说明', panelX + panelWidth / 2, startY);

        const controls = [
            '← →  左右移动',
            '↑    旋转',
            '↓    加速下落',
            '空格  直接落下',
            'P     暂停'
        ];

        this.ctx.font = `${11 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.textAlign = 'left';

        controls.forEach((text, index) => {
            this.ctx.fillText(
                text,
                panelX + 10 * (this.cellSize / CELL_SIZE),
                startY + 25 * (this.cellSize / CELL_SIZE) + index * 20 * (this.cellSize / CELL_SIZE)
            );
        });
    }

    drawStartScreen(highScore) {
        this.clear();

        this.ctx.fillStyle = 'rgba(0, 0, 0, 0.7)';
        this.ctx.fillRect(0, 0, this.canvas.width, this.canvas.height);

        const centerX = this.canvas.width / 2;
        const centerY = this.canvas.height / 2;

        this.ctx.fillStyle = COLORS.TEXT;
        this.ctx.font = `bold ${48 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'middle';
        this.ctx.fillText('俄罗斯方块', centerX, centerY - 80 * (this.cellSize / CELL_SIZE));

        this.ctx.font = `${24 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.fillText('按空格键开始游戏', centerX, centerY);

        this.ctx.font = `${18 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.fillText(`最高分: ${highScore}`, centerX, centerY + 40 * (this.cellSize / CELL_SIZE));

        this.ctx.font = `${14 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.fillText('使用方向键控制方块移动和旋转', centerX, centerY + 80 * (this.cellSize / CELL_SIZE));
    }

    drawPauseScreen() {
        this.ctx.fillStyle = 'rgba(0, 0, 0, 0.7)';
        this.ctx.fillRect(0, 0, this.canvas.width, this.canvas.height);

        const centerX = this.canvas.width / 2;
        const centerY = this.canvas.height / 2;

        this.ctx.fillStyle = COLORS.TEXT;
        this.ctx.font = `bold ${48 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'middle';
        this.ctx.fillText('游戏暂停', centerX, centerY - 40 * (this.cellSize / CELL_SIZE));

        this.ctx.font = `${24 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.fillText('按 P 键继续游戏', centerX, centerY + 20 * (this.cellSize / CELL_SIZE));
    }

    drawGameOver(score, highScore, isNewHighScore) {
        this.ctx.fillStyle = 'rgba(0, 0, 0, 0.7)';
        this.ctx.fillRect(0, 0, this.canvas.width, this.canvas.height);

        const centerX = this.canvas.width / 2;
        const centerY = this.canvas.height / 2;

        this.ctx.fillStyle = '#e94560';
        this.ctx.font = `bold ${48 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'middle';
        this.ctx.fillText('游戏结束', centerX, centerY - 100 * (this.cellSize / CELL_SIZE));

        this.ctx.fillStyle = COLORS.TEXT;
        this.ctx.font = `bold ${28 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.fillText(`当前分数: ${score}`, centerX, centerY - 40 * (this.cellSize / CELL_SIZE));

        this.ctx.font = `bold ${24 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.fillText(`最高分: ${highScore}`, centerX, centerY + 10 * (this.cellSize / CELL_SIZE));

        if (isNewHighScore) {
            this.ctx.fillStyle = '#00f000';
            this.ctx.font = `bold ${28 * (this.cellSize / CELL_SIZE)}px Arial`;
            this.ctx.fillText('🎉 新纪录！🎉', centerX, centerY + 60 * (this.cellSize / CELL_SIZE));
        }

        this.ctx.fillStyle = COLORS.TEXT;
        this.ctx.font = `${22 * (this.cellSize / CELL_SIZE)}px Arial`;
        this.ctx.fillText('按空格键重新开始', centerX, centerY + 110 * (this.cellSize / CELL_SIZE));
    }
}
