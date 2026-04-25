/**
 * 猜拳游戏入口模块
 */

import { Game } from './game.js';

document.addEventListener('DOMContentLoaded', () => {
    const game = new Game();
    game.init();
});
