/**
 * 食物模块
 * 负责食物的随机生成和位置管理
 * 确保食物不会出现在蛇身上
 */

export class Food {
    /**
     * 构造函数
     * @param {number} gridWidth - 网格宽度（格数）
     * @param {number} gridHeight - 网格高度（格数）
     */
    constructor(gridWidth, gridHeight) {
        this.gridWidth = gridWidth;
        this.gridHeight = gridHeight;
        this.position = null;
    }

    /**
     * 生成随机位置
     * @returns {Object} 随机坐标 {x, y}
     */
    getRandomPosition() {
        return {
            x: Math.floor(Math.random() * this.gridWidth),
            y: Math.floor(Math.random() * this.gridHeight)
        };
    }

    /**
     * 生成新的食物位置
     * 确保食物不会出现在蛇身上
     * @param {Array} snakeSegments - 蛇的所有节
     * @returns {Object} 食物位置 {x, y}
     */
    generate(snakeSegments) {
        // 如果没有蛇段信息，直接返回随机位置
        if (!snakeSegments || snakeSegments.length === 0) {
            this.position = this.getRandomPosition();
            return this.position;
        }

        // 检查是否还有可用位置
        // 当蛇充满整个屏幕时，防止无限循环
        const totalCells = this.gridWidth * this.gridHeight;
        if (snakeSegments.length >= totalCells) {
            // 蛇已经填满整个屏幕，没有空间生成食物
            // 这种情况实际上游戏应该已经结束了
            return null;
        }

        let position;
        let attempts = 0;
        const maxAttempts = totalCells;

        // 尝试生成不与蛇重叠的位置
        do {
            position = this.getRandomPosition();
            attempts++;
        } while (this.isOnSnake(position, snakeSegments) && attempts < maxAttempts);

        // 如果用尽了尝试次数（理论上不应该发生，因为已经检查过）
        if (attempts >= maxAttempts) {
            console.warn('无法生成食物位置，游戏可能已结束');
            return null;
        }

        this.position = position;
        return this.position;
    }

    /**
     * 检查位置是否在蛇身上
     * @param {Object} position - 要检查的位置 {x, y}
     * @param {Array} snakeSegments - 蛇的所有节
     * @returns {boolean} 是否在蛇身上
     */
    isOnSnake(position, snakeSegments) {
        for (const segment of snakeSegments) {
            if (position.x === segment.x && position.y === segment.y) {
                return true;
            }
        }
        return false;
    }

    /**
     * 获取当前食物位置
     * @returns {Object|null} 食物位置 {x, y} 或 null
     */
    getPosition() {
        return this.position;
    }

    /**
     * 清除食物位置
     */
    clear() {
        this.position = null;
    }

    /**
     * 更新网格大小并检查食物位置是否有效
     * @param {number} newGridWidth - 新的网格宽度
     * @param {number} newGridHeight - 新的网格高度
     * @returns {boolean} 食物是否需要重新生成（超出边界）
     */
    updateGridSize(newGridWidth, newGridHeight) {
        this.gridWidth = newGridWidth;
        this.gridHeight = newGridHeight;
        
        // 如果没有食物，无需处理
        if (!this.position) {
            return false;
        }
        
        // 检查食物是否在新边界内
        const isInside = (
            this.position.x >= 0 && 
            this.position.x < newGridWidth &&
            this.position.y >= 0 && 
            this.position.y < newGridHeight
        );
        
        // 如果超出边界，需要重新生成
        return !isInside;
    }
}
