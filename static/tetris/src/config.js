/**
 * 游戏配置模块
 * 定义游戏的全局常量和配置项
 */

export const COLS = 10;
export const ROWS = 20;
export const CELL_SIZE = 30;
export const PREVIEW_CELL_SIZE = 20;

export const INITIAL_SPEED = 800;
export const MIN_SPEED = 100;
export const SPEED_DECREMENT = 50;

export const SCORE_SINGLE = 100;
export const SCORE_DOUBLE = 300;
export const SCORE_TRIPLE = 500;
export const SCORE_TETRIS = 800;
export const SCORE_SOFT_DROP = 1;
export const SCORE_HARD_DROP = 2;

export const TETROMINOS = {
    I: {
        shape: [
            [0, 0, 0, 0],
            [1, 1, 1, 1],
            [0, 0, 0, 0],
            [0, 0, 0, 0]
        ],
        color: '#00f0f0'
    },
    O: {
        shape: [
            [1, 1],
            [1, 1]
        ],
        color: '#f0f000'
    },
    T: {
        shape: [
            [0, 1, 0],
            [1, 1, 1],
            [0, 0, 0]
        ],
        color: '#a000f0'
    },
    S: {
        shape: [
            [0, 1, 1],
            [1, 1, 0],
            [0, 0, 0]
        ],
        color: '#00f000'
    },
    Z: {
        shape: [
            [1, 1, 0],
            [0, 1, 1],
            [0, 0, 0]
        ],
        color: '#f00000'
    },
    J: {
        shape: [
            [1, 0, 0],
            [1, 1, 1],
            [0, 0, 0]
        ],
        color: '#0000f0'
    },
    L: {
        shape: [
            [0, 0, 1],
            [1, 1, 1],
            [0, 0, 0]
        ],
        color: '#f0a000'
    }
};

export const TETROMINO_TYPES = Object.keys(TETROMINOS);

export const COLORS = {
    BACKGROUND: '#1a1a2e',
    GRID: '#16213e',
    BOARD_BORDER: '#0f3460',
    TEXT: '#ffffff',
    BUTTON: '#e94560',
    BUTTON_HOVER: '#ff6b6b',
    PANEL_BACKGROUND: '#16213e',
    PANEL_BORDER: '#0f3460'
};

export const GAME_STATES = {
    IDLE: 'idle',
    PLAYING: 'playing',
    PAUSED: 'paused',
    GAME_OVER: 'game_over'
};
