/**
 * 蛇模块
 * 负责蛇的移动、方向控制、生长和碰撞检测
 */

import { DIRECTIONS, INITIAL_SNAKE_LENGTH } from './config.js';

export class Snake {
    /**
     * 构造函数
     * @param {number} gridWidth - 网格宽度（格数）
     * @param {number} gridHeight - 网格高度（格数）
     */
    constructor(gridWidth, gridHeight) {
        this.gridWidth = gridWidth;
        this.gridHeight = gridHeight;
        this.body = [];
        this.direction = DIRECTIONS.RIGHT;
        this.nextDirection = DIRECTIONS.RIGHT;
        
        this.init();
    }

    /**
     * 初始化蛇
     * 将蛇放置在画布中央，初始长度为3节
     */
    init() {
        // 计算初始位置（画布中央）
        const centerX = Math.floor(this.gridWidth / 2);
        const centerY = Math.floor(this.gridHeight / 2);
        
        // 清空身体
        this.body = [];
        
        // 创建初始长度的蛇
        for (let i = 0; i < INITIAL_SNAKE_LENGTH; i++) {
            this.body.push({
                x: centerX - i,
                y: centerY
            });
        }
        
        // 重置方向
        this.direction = DIRECTIONS.RIGHT;
        this.nextDirection = DIRECTIONS.RIGHT;
    }

    /**
     * 获取蛇头位置
     * @returns {Object} 蛇头坐标 {x, y}
     */
    getHead() {
        return this.body[0];
    }

    /**
     * 获取蛇的身体（不包括蛇头）
     * @returns {Array} 身体坐标数组
     */
    getBody() {
        return this.body.slice(1);
    }

    /**
     * 获取整个蛇（包括蛇头和身体）
     * @returns {Array} 蛇的所有节
     */
    getSegments() {
        return [...this.body];
    }

    /**
     * 改变蛇的移动方向
     * 防止180度转向（例如向右移动时不能直接向左转）
     * @param {Object} newDirection - 新方向 {x, y}
     */
    setDirection(newDirection) {
        // 不能直接180度转向
        const isOpposite = (
            this.direction.x + newDirection.x === 0 &&
            this.direction.y + newDirection.y === 0
        );
        
        if (!isOpposite) {
            this.nextDirection = newDirection;
        }
    }

    /**
     * 移动蛇
     * 添加新的头部，移除尾部（除非需要生长）
     * @param {boolean} shouldGrow - 是否需要生长
     */
    move(shouldGrow = false) {
        // 更新方向
        this.direction = this.nextDirection;
        
        // 计算新的头部位置
        const head = this.getHead();
        const newHead = {
            x: head.x + this.direction.x,
            y: head.y + this.direction.y
        };
        
        // 添加新头部
        this.body.unshift(newHead);
        
        // 如果不需要生长，移除尾部
        if (!shouldGrow) {
            this.body.pop();
        }
    }

    /**
     * 检测是否撞墙
     * @returns {boolean} 是否撞墙
     */
    checkWallCollision() {
        const head = this.getHead();
        
        // 检查是否超出边界
        return (
            head.x < 0 ||
            head.x >= this.gridWidth ||
            head.y < 0 ||
            head.y >= this.gridHeight
        );
    }

    /**
     * 检测是否撞到自己
     * @returns {boolean} 是否撞到自己
     */
    checkSelfCollision() {
        const head = this.getHead();
        const body = this.getBody();
        
        // 检查蛇头是否与身体任何一节重叠
        for (const segment of body) {
            if (head.x === segment.x && head.y === segment.y) {
                return true;
            }
        }
        
        return false;
    }

    /**
     * 检测是否吃到食物
     * @param {Object} food - 食物坐标 {x, y}
     * @returns {boolean} 是否吃到食物
     */
    checkFoodCollision(food) {
        if (!food) return false;
        
        const head = this.getHead();
        return head.x === food.x && head.y === food.y;
    }

    /**
     * 检查指定位置是否在蛇身上
     * @param {number} x - X坐标
     * @param {number} y - Y坐标
     * @returns {boolean} 是否在蛇身上
     */
    isOnSnake(x, y) {
        for (const segment of this.body) {
            if (segment.x === x && segment.y === y) {
                return true;
            }
        }
        return false;
    }

    /**
     * 更新网格大小并调整蛇的位置（如果需要）
     * @param {number} newGridWidth - 新的网格宽度
     * @param {number} newGridHeight - 新的网格高度
     * @returns {boolean} 是否需要重置（蛇超出新边界且无法调整）
     */
    updateGridSize(newGridWidth, newGridHeight) {
        // 保存旧的网格大小
        const oldGridWidth = this.gridWidth;
        const oldGridHeight = this.gridHeight;
        
        // 更新网格大小
        this.gridWidth = newGridWidth;
        this.gridHeight = newGridHeight;
        
        // 检查蛇是否在新边界内
        const allInside = this._isAllSegmentsInside();
        
        if (allInside) {
            // 所有节都在边界内，无需调整
            return false;
        }
        
        // 尝试调整蛇的位置到边界内
        // 如果窗口变大，蛇的位置仍然有效，只是可能在新区域的左上角
        // 如果窗口变小，蛇可能超出边界，这时需要检查是否可以调整
        
        // 检查蛇头是否在边界内
        const head = this.getHead();
        if (head.x >= 0 && head.x < newGridWidth && 
            head.y >= 0 && head.y < newGridHeight) {
            // 蛇头在边界内，检查身体是否在边界内
            // 如果身体超出，可能是窗口缩小了，这时候最好重置
            // 但也可以尝试只保留在边界内的身体部分
            
            // 简单处理：只要有任何一节超出边界，就需要重置
            return true;
        }
        
        // 蛇头也超出边界了，需要重置
        return true;
    }

    /**
     * 检查蛇的所有节是否都在当前边界内
     * @returns {boolean} 是否都在边界内
     */
    _isAllSegmentsInside() {
        for (const segment of this.body) {
            if (segment.x < 0 || segment.x >= this.gridWidth ||
                segment.y < 0 || segment.y >= this.gridHeight) {
                return false;
            }
        }
        return true;
    }
}
