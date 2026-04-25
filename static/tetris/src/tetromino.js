/**
 * 方块类模块
 * 处理方块形状、旋转、移动等功能
 */

import { TETROMINOS, TETROMINO_TYPES, COLS } from './config.js';

export class Tetromino {
    constructor(type = null) {
        this.type = type || this._getRandomType();
        this.shape = TETROMINOS[this.type].shape.map(row => [...row]);
        this.color = TETROMINOS[this.type].color;
        this.x = Math.floor(COLS / 2) - Math.floor(this.shape[0].length / 2);
        this.y = 0;
    }

    _getRandomType() {
        const randomIndex = Math.floor(Math.random() * TETROMINO_TYPES.length);
        return TETROMINO_TYPES[randomIndex];
    }

    getShape() {
        return this.shape;
    }

    getColor() {
        return this.color;
    }

    getType() {
        return this.type;
    }

    getPosition() {
        return { x: this.x, y: this.y };
    }

    setPosition(x, y) {
        this.x = x;
        this.y = y;
    }

    moveLeft() {
        this.x--;
    }

    moveRight() {
        this.x++;
    }

    moveDown() {
        this.y++;
    }

    moveUp() {
        this.y--;
    }

    rotate() {
        const rotatedShape = [];
        const size = this.shape.length;

        for (let i = 0; i < size; i++) {
            rotatedShape[i] = [];
            for (let j = 0; j < size; j++) {
                rotatedShape[i][j] = this.shape[size - 1 - j][i];
            }
        }

        this.shape = rotatedShape;
    }

    getRotatedShape() {
        const rotatedShape = [];
        const size = this.shape.length;

        for (let i = 0; i < size; i++) {
            rotatedShape[i] = [];
            for (let j = 0; j < size; j++) {
                rotatedShape[i][j] = this.shape[size - 1 - j][i];
            }
        }

        return rotatedShape;
    }

    clone() {
        const clone = new Tetromino(this.type);
        clone.shape = this.shape.map(row => [...row]);
        clone.x = this.x;
        clone.y = this.y;
        return clone;
    }
}
