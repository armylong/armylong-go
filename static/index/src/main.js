const MODULES = [
    {
        name: '游戏栏目',
        icon: '🎮',
        categories: [
            {
                name: '棋牌游戏',
                games: [
                    {
                        name: '五子棋',
                        icon: '⚫',
                        description: '经典黑白对弈，五子连珠获胜',
                        players: '2人',
                        url: 'gomoku/index.html',
                        color: '#2c3e50'
                    },
                    {
                        name: '中国象棋',
                        icon: '♔',
                        description: '楚河汉界，红黑对弈',
                        players: '2人',
                        url: 'chinese-chess/index.html',
                        color: '#c0392b'
                    },
                    {
                        name: '围棋',
                        icon: '◯',
                        description: '黑白之道，纵横十九路',
                        players: '2人',
                        url: 'go/index.html',
                        color: '#2c3e50'
                    }
                ]
            },
            {
                name: '扑克游戏',
                games: [
                    {
                        name: '斗地主',
                        icon: '🃏',
                        description: '经典扑克游戏，叫地主、炸牌、火箭',
                        players: '3人',
                        url: 'doudizhu/index.html',
                        color: '#e74c3c'
                    },
                    {
                        name: '够级',
                        icon: '🎴',
                        description: '山东特色扑克，6人3对3团队对抗',
                        players: '6人',
                        url: 'gouji/index.html',
                        color: '#f39c12'
                    },
                    {
                        name: '保皇',
                        icon: '👑',
                        description: '山东特色扑克，皇帝+保皇派 vs 平民',
                        players: '5人',
                        url: 'baohuang/index.html',
                        color: '#9b59b6'
                    }
                ]
            },
            {
                name: '休闲游戏',
                games: [
                    {
                        name: '贪吃蛇',
                        icon: '🐍',
                        description: '经典小游戏，控制蛇吃食物不断成长',
                        players: '1人',
                        url: 'snake/index.html',
                        color: '#27ae60'
                    },
                    {
                        name: '俄罗斯方块',
                        icon: '🧱',
                        description: '经典益智游戏，旋转消除方块得分',
                        players: '1人',
                        url: 'tetris/index.html',
                        color: '#e67e22'
                    }
                ]
            }
        ]
    },
    {
        name: 'Young应用',
        icon: '🚀',
        categories: [
            {
                name: '氧分系统',
                games: [
                    {
                        name: '氧分管理',
                        icon: '💨',
                        description: '氧分充值、消费、转账、查询',
                        players: '多用户',
                        url: 'yangfen/index.html',
                        color: '#3498db'
                    }
                ]
            }
        ]
    }
];

function render() {
    const app = document.getElementById('app');

    app.innerHTML = `
        <div class="container">
            <header class="header">
                <h1>🎯 应用中心</h1>
                <p>选择一个应用开始体验</p>
            </header>

            ${MODULES.map(module => `
                <section class="module">
                    <div class="module-title">
                        <span class="icon">${module.icon}</span>
                        <span>${module.name}</span>
                    </div>
                    ${module.categories.map(category => `
                        <div class="category">
                            <div class="category-title">${category.name}</div>
                            <div class="games-grid">
                                ${category.games.map(game => createGameCard(game)).join('')}
                            </div>
                        </div>
                    `).join('')}
                </section>
            `).join('')}

            <footer class="footer">
                <p>按 R 键可重新开始游戏 | 祝你使用愉快！</p>
            </footer>
        </div>
    `;

    document.querySelectorAll('.game-card').forEach(card => {
        card.addEventListener('click', () => {
            const url = card.dataset.url;
            window.open(url, '_blank');
        });
    });
}

function createGameCard(game) {
    return `
        <div class="game-card" data-url="${game.url}" style="--card-color: ${game.color}">
            <div class="game-icon">${game.icon}</div>
            <h3>${game.name}</h3>
            <p>${game.description}</p>
            <div class="players">
                <span>${game.players}</span>
            </div>
        </div>
    `;
}

render();
