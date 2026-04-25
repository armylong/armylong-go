/**
 * 游戏引擎模块
 * 负责游戏状态管理、游戏循环、键盘事件处理
 * 协调蛇、食物、渲染器等模块
 */

import { Snake } from './snake.js';
import { Food } from './food.js';
import { Renderer } from './renderer.js';
import { GRID_SIZE, GAME_SPEED, DIRECTIONS, GAME_STATES } from './config.js';

export class Game {
    /**
     * 构造函数
     * @param {HTMLCanvasElement} canvas - Canvas 元素
     */
    constructor(canvas) {
        this.canvas = canvas;
        this.renderer = new Renderer(canvas);
        
        // 网格尺寸（格数）
        this.gridWidth = 0;
        this.gridHeight = 0;
        
        // 游戏对象
        this.snake = null;
        this.food = null;
        
        // 游戏状态
        this.state = GAME_STATES.WAITING;
        this.score = 0;
        this.gameLoopId = null;
        this.lastUpdateTime = 0;

        // 绑定事件处理函数
        this._handleKeyDown = this._handleKeyDown.bind(this);
        this._handleResize = this._handleResize.bind(this);

        this._init();
    }

    /**
     * 初始化游戏
     */
    _init() {
        // 计算网格大小
        this._updateGridSize();

        // 初始化游戏对象
        this._initGameObjects();

        // 绑定事件
        document.addEventListener('keydown', this._handleKeyDown);
        window.addEventListener('resize', this._handleResize);

        // 初始渲染
        this._render();
    }

    /**
     * 计算并更新网格大小
     * 根据窗口大小和每格尺寸计算网格的格数
     */
    _updateGridSize() {
        // 确保网格大小是每格尺寸的整数倍
        this.gridWidth = Math.floor(window.innerWidth / GRID_SIZE);
        this.gridHeight = Math.floor(window.innerHeight / GRID_SIZE);

        // 设置画布尺寸
        this.canvas.width = this.gridWidth * GRID_SIZE;
        this.canvas.height = this.gridHeight * GRID_SIZE;

        // 确保网格大小至少为 5x5，防止游戏无法进行
        if (this.gridWidth < 5) this.gridWidth = 5;
        if (this.gridHeight < 5) this.gridHeight = 5;
    }

    /**
     * 初始化游戏对象（蛇和食物）
     */
    _initGameObjects() {
        // 确保网格大小有效
        if (this.gridWidth <= 0 || this.gridHeight <= 0) {
            console.error('网格大小无效');
            return;
        }

        // 创建蛇实例
        this.snake = new Snake(this.gridWidth, this.gridHeight);

        // 创建食物实例
        this.food = new Food(this.gridWidth, this.gridHeight);

        // 生成第一个食物
        if (this.snake) {
            this.food.generate(this.snake.getSegments());
        }
    }

    /**
     * 开始游戏
     */
    start() {
        if (this.state === GAME_STATES.PLAYING) {
            return;
        }

        this.state = GAME_STATES.PLAYING;
        this.lastUpdateTime = performance.now();
        this._gameLoop();
    }

    /**
     * 重新开始游戏
     */
    restart() {
        // 停止当前游戏循环
        this._stopGameLoop();

        // 重置分数
        this.score = 0;

        // 重新初始化游戏对象
        this._initGameObjects();

        // 直接开始游戏，而不是停在等待状态
        this.start();
    }

    /**
     * 结束游戏
     */
    _gameOver() {
        this.state = GAME_STATES.GAME_OVER;
        this._stopGameLoop();
        this._render();
    }

    /**
     * 停止游戏循环
     */
    _stopGameLoop() {
        if (this.gameLoopId !== null) {
            cancelAnimationFrame(this.gameLoopId);
            this.gameLoopId = null;
        }
    }

    /**
     * 游戏主循环
     * 使用 requestAnimationFrame 实现平滑动画
     * @param {number} currentTime - 当前时间戳
     */
    _gameLoop(currentTime = performance.now()) {
        this.gameLoopId = requestAnimationFrame((time) => this._gameLoop(time));

        // 计算时间差
        const deltaTime = currentTime - this.lastUpdateTime;

        // 只有达到设定的时间间隔才更新游戏逻辑
        if (deltaTime >= GAME_SPEED) {
            this.lastUpdateTime = currentTime - (deltaTime % GAME_SPEED);
            this._update();
        }

        // 每一帧都渲染
        this._render();
    }

    /**
     * 更新游戏逻辑
     */
    _update() {
        if (this.state !== GAME_STATES.PLAYING || !this.snake || !this.food) {
            return;
        }

        // 检查是否吃到食物
        const foodPosition = this.food.getPosition();
        const shouldGrow = this.snake.checkFoodCollision(foodPosition);

        if (shouldGrow) {
            // 吃到食物，增加分数
            this.score += 10;

            // 生成新的食物
            const newFoodPosition = this.food.generate(this.snake.getSegments());
            
            // 如果无法生成新食物（蛇填满了屏幕），游戏结束
            if (newFoodPosition === null) {
                this._gameOver();
                return;
            }
        }

        // 移动蛇
        this.snake.move(shouldGrow);

        // 检查碰撞（撞墙或撞到自己）
        if (this.snake.checkWallCollision() || this.snake.checkSelfCollision()) {
            this._gameOver();
            return;
        }
    }

    /**
     * 渲染游戏画面
     */
    _render() {
        this.renderer.render(
            this.state,
            this.gridWidth,
            this.gridHeight,
            this.snake,
            this.food,
            this.score
        );
    }

    /**
     * 键盘事件处理
     * @param {KeyboardEvent} event - 键盘事件对象
     */
    _handleKeyDown(event) {
        // 空格键处理
        if (event.code === 'Space') {
            event.preventDefault();
            
            if (this.state === GAME_STATES.WAITING) {
                // 等待状态：开始游戏
                this.start();
            } else if (this.state === GAME_STATES.GAME_OVER) {
                // 游戏结束状态：重新开始
                this.restart();
            }
            return;
        }

        // 方向键处理（仅在游戏中状态有效）
        if (this.state !== GAME_STATES.PLAYING || !this.snake) {
            return;
        }

        switch (event.code) {
            case 'ArrowUp':
                event.preventDefault();
                this.snake.setDirection(DIRECTIONS.UP);
                break;
            case 'ArrowDown':
                event.preventDefault();
                this.snake.setDirection(DIRECTIONS.DOWN);
                break;
            case 'ArrowLeft':
                event.preventDefault();
                this.snake.setDirection(DIRECTIONS.LEFT);
                break;
            case 'ArrowRight':
                event.preventDefault();
                this.snake.setDirection(DIRECTIONS.RIGHT);
                break;
        }
    }

    /**
     * 窗口大小改变处理
     * 智能处理窗口大小变化，尽量保持游戏进度不丢失
     */
    _handleResize() {
        // 保存当前游戏状态
        const wasPlaying = this.state === GAME_STATES.PLAYING;
        const currentScore = this.score;
        
        // 停止游戏循环
        this._stopGameLoop();

        // 计算新的网格大小
        const oldGridWidth = this.gridWidth;
        const oldGridHeight = this.gridHeight;
        
        this._updateGridSize();

        // 如果网格大小没有变化，无需处理
        if (this.gridWidth === oldGridWidth && this.gridHeight === oldGridHeight) {
            // 恢复游戏循环
            if (wasPlaying) {
                this.lastUpdateTime = performance.now();
                this._gameLoop();
            }
            return;
        }

        // 检查是否需要重置游戏
        let needReset = false;

        // 更新蛇的网格大小并检查是否超出边界
        if (this.snake) {
            needReset = this.snake.updateGridSize(this.gridWidth, this.gridHeight);
        }

        // 更新食物的网格大小并检查是否超出边界
        let needRegenerateFood = false;
        if (this.food) {
            needRegenerateFood = this.food.updateGridSize(this.gridWidth, this.gridHeight);
        }

        // 如果需要重置游戏
        if (needReset) {
            // 重置游戏对象
            this._initGameObjects();
            // 保持分数不变
            this.score = currentScore;
            // 切换到等待状态
            this.state = GAME_STATES.WAITING;
        } else {
            // 如果食物超出边界，重新生成
            if (needRegenerateFood && this.food && this.snake) {
                this.food.generate(this.snake.getSegments());
            }
        }

        // 恢复游戏循环（如果之前在游戏中且不需要重置）
        if (wasPlaying && !needReset) {
            this.lastUpdateTime = performance.now();
            this._gameLoop();
        } else if (needReset) {
            // 如果需要重置，确保状态是 WAITING
            this.state = GAME_STATES.WAITING;
        }

        // 重新渲染
        this._render();
    }

    /**
     * 销毁游戏实例，清理资源
     */
    destroy() {
        this._stopGameLoop();
        document.removeEventListener('keydown', this._handleKeyDown);
        window.removeEventListener('resize', this._handleResize);
    }
}
