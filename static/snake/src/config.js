/**
 * 游戏配置模块
 * 定义游戏中使用的所有常量和配置参数
 * 包含网格大小、颜色设置、速度控制等
 */

// 每格的像素大小
export const GRID_SIZE = 20;

// 游戏速度，单位为毫秒
export const GAME_SPEED = 150;

// 蛇的初始长度
export const INITIAL_SNAKE_LENGTH = 3;

// 颜色配置
export const COLORS = {
    // 蛇头颜色 - 深绿色
    SNAKE_HEAD: '#2e7d32',
    // 蛇身颜色 - 浅绿色
    SNAKE_BODY: '#81c784',
    // 食物颜色 - 红色
    FOOD: '#e53935',
    // 背景颜色
    BACKGROUND: '#f5f5f5',
    // 网格线颜色
    GRID_LINE: '#e0e0e0',
    // 文本颜色
    TEXT: '#333333'
};

// 方向枚举
export const DIRECTIONS = {
    UP: { x: 0, y: -1 },
    DOWN: { x: 0, y: 1 },
    LEFT: { x: -1, y: 0 },
    RIGHT: { x: 1, y: 0 }
};

// 游戏状态枚举
export const GAME_STATES = {
    // 等待开始
    WAITING: 'waiting',
    // 游戏中
    PLAYING: 'playing',
    // 游戏结束
    GAME_OVER: 'game_over',
    // 暂停
    PAUSED: 'paused'
};
