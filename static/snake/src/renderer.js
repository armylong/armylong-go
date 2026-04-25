/**
 * 渲染器模块
 * 负责游戏画面的绘制，包括网格、蛇、食物、分数和提示文字
 */

import { GRID_SIZE, COLORS, GAME_STATES } from './config.js';

export class Renderer {
    /**
     * 构造函数
     * @param {HTMLCanvasElement} canvas - Canvas 元素
     */
    constructor(canvas) {
        this.canvas = canvas;
        this.ctx = canvas.getContext('2d');
    }

    /**
     * 清除整个画布
     */
    clear() {
        this.ctx.fillStyle = COLORS.BACKGROUND;
        this.ctx.fillRect(0, 0, this.canvas.width, this.canvas.height);
    }

    /**
     * 绘制网格线
     * @param {number} gridWidth - 网格宽度（格数）
     * @param {number} gridHeight - 网格高度（格数）
     */
    drawGrid(gridWidth, gridHeight) {
        this.ctx.strokeStyle = COLORS.GRID_LINE;
        this.ctx.lineWidth = 0.5;

        // 绘制垂直线
        for (let x = 0; x <= gridWidth; x++) {
            this.ctx.beginPath();
            this.ctx.moveTo(x * GRID_SIZE, 0);
            this.ctx.lineTo(x * GRID_SIZE, gridHeight * GRID_SIZE);
            this.ctx.stroke();
        }

        // 绘制水平线
        for (let y = 0; y <= gridHeight; y++) {
            this.ctx.beginPath();
            this.ctx.moveTo(0, y * GRID_SIZE);
            this.ctx.lineTo(gridWidth * GRID_SIZE, y * GRID_SIZE);
            this.ctx.stroke();
        }
    }

    /**
     * 绘制蛇
     * @param {Array} segments - 蛇的所有节
     * @param {Object} head - 蛇头位置
     * @param {Array} body - 蛇身位置数组
     */
    drawSnake(segments, head, body) {
        // 绘制蛇身
        this.ctx.fillStyle = COLORS.SNAKE_BODY;
        for (const segment of body) {
            this._drawCell(segment.x, segment.y);
        }

        // 绘制蛇头
        this.ctx.fillStyle = COLORS.SNAKE_HEAD;
        this._drawCell(head.x, head.y);
    }

    /**
     * 绘制食物
     * @param {Object} food - 食物位置 {x, y}
     */
    drawFood(food) {
        if (!food) return;

        this.ctx.fillStyle = COLORS.FOOD;
        this._drawCell(food.x, food.y);
    }

    /**
     * 绘制单个格子
     * @param {number} gridX - 网格 X 坐标
     * @param {number} gridY - 网格 Y 坐标
     */
    _drawCell(gridX, gridY) {
        const x = gridX * GRID_SIZE;
        const y = gridY * GRID_SIZE;
        const padding = 1;

        this.ctx.fillRect(
            x + padding,
            y + padding,
            GRID_SIZE - padding * 2,
            GRID_SIZE - padding * 2
        );
    }

    /**
     * 绘制分数
     * @param {number} score - 当前分数
     */
    drawScore(score) {
        this.ctx.fillStyle = COLORS.TEXT;
        this.ctx.font = 'bold 24px Arial';
        this.ctx.textAlign = 'left';
        this.ctx.textBaseline = 'top';
        this.ctx.fillText(`分数: ${score}`, 20, 20);
    }

    /**
     * 绘制游戏开始界面
     */
    drawStartScreen() {
        const centerX = this.canvas.width / 2;
        const centerY = this.canvas.height / 2;

        // 半透明遮罩
        this.ctx.fillStyle = 'rgba(0, 0, 0, 0.7)';
        this.ctx.fillRect(0, 0, this.canvas.width, this.canvas.height);

        // 标题
        this.ctx.fillStyle = '#ffffff';
        this.ctx.font = 'bold 48px Arial';
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'middle';
        this.ctx.fillText('贪吃蛇游戏', centerX, centerY - 60);

        // 提示文字
        this.ctx.font = '24px Arial';
        this.ctx.fillText('按 空格键 开始游戏', centerX, centerY);

        // 操作说明
        this.ctx.font = '18px Arial';
        this.ctx.fillStyle = '#cccccc';
        this.ctx.fillText('使用 方向键 控制蛇的移动', centerX, centerY + 50);
    }

    /**
     * 绘制游戏结束界面
     * @param {number} finalScore - 最终分数
     */
    drawGameOverScreen(finalScore) {
        const centerX = this.canvas.width / 2;
        const centerY = this.canvas.height / 2;

        // 半透明遮罩
        this.ctx.fillStyle = 'rgba(0, 0, 0, 0.7)';
        this.ctx.fillRect(0, 0, this.canvas.width, this.canvas.height);

        // 游戏结束标题
        this.ctx.fillStyle = '#ff5252';
        this.ctx.font = 'bold 48px Arial';
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'middle';
        this.ctx.fillText('游戏结束', centerX, centerY - 60);

        // 最终分数
        this.ctx.fillStyle = '#ffffff';
        this.ctx.font = 'bold 28px Arial';
        this.ctx.fillText(`最终分数: ${finalScore}`, centerX, centerY);

        // 重新开始提示
        this.ctx.font = '20px Arial';
        this.ctx.fillStyle = '#cccccc';
        this.ctx.fillText('按 空格键 重新开始', centerX, centerY + 50);
    }

    /**
     * 渲染完整的游戏画面
     * @param {Object} gameState - 游戏状态
     * @param {number} gridWidth - 网格宽度
     * @param {number} gridHeight - 网格高度
     * @param {Object} snake - 蛇对象
     * @param {Object} food - 食物对象
     * @param {number} score - 当前分数
     */
    render(gameState, gridWidth, gridHeight, snake, food, score) {
        this.clear();
        
        // 绘制网格
        this.drawGrid(gridWidth, gridHeight);

        // 根据游戏状态渲染不同内容
        if (gameState === GAME_STATES.WAITING) {
            // 等待开始状态：绘制开始界面
            this.drawStartScreen();
        } else if (gameState === GAME_STATES.PLAYING) {
            // 游戏中状态：绘制蛇、食物、分数
            this.drawFood(food ? food.getPosition() : null);
            if (snake) {
                this.drawSnake(
                    snake.getSegments(),
                    snake.getHead(),
                    snake.getBody()
                );
            }
            this.drawScore(score);
        } else if (gameState === GAME_STATES.GAME_OVER) {
            // 游戏结束状态：先绘制最后的画面，再覆盖结束界面
            this.drawFood(food ? food.getPosition() : null);
            if (snake) {
                this.drawSnake(
                    snake.getSegments(),
                    snake.getHead(),
                    snake.getBody()
                );
            }
            this.drawScore(score);
            this.drawGameOverScreen(score);
        }
    }
}
