/**
 * 游戏入口模块
 * 负责初始化游戏并启动
 */

import { Game } from './game.js';

/**
 * DOM 加载完成后初始化游戏
 */
document.addEventListener('DOMContentLoaded', () => {
    // 获取 Canvas 元素
    const canvas = document.getElementById('gameCanvas');
    
    // 检查 Canvas 是否存在
    if (!canvas) {
        console.error('未找到 Canvas 元素');
        return;
    }

    // 创建游戏实例
    let game = null;
    
    try {
        game = new Game(canvas);
    } catch (error) {
        console.error('游戏初始化失败:', error);
    }

    // 页面卸载时清理资源
    window.addEventListener('beforeunload', () => {
        if (game) {
            game.destroy();
        }
    });
});
