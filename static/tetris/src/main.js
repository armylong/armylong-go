/**
 * 入口模块
 * 初始化游戏并绑定事件监听器
 */

import { Game } from './game.js';

document.addEventListener('DOMContentLoaded', () => {
    const canvas = document.getElementById('gameCanvas');
    const previewCanvas = document.getElementById('previewCanvas');
    const game = new Game(canvas, previewCanvas);

    document.addEventListener('keydown', (event) => {
        if (['ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'Space', 'KeyP'].includes(event.code)) {
            event.preventDefault();
            game.handleKeyDown(event.code);
        }
    });

    window.addEventListener('resize', () => {
        game.renderer.resize();
    });
});
