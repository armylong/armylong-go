/**
 * 猜拳游戏核心逻辑
 */

import { CONFIG } from './config.js';

export class Game {
    constructor() {
        this.playerCount = 2;
        this.players = [];
        this.isPlaying = false;
        this.roundResult = null;
    }

    init() {
        this.bindEvents();
        this.renderStats();
    }

    bindEvents() {
        const playerCountInput = document.getElementById('playerCount');
        const startBtn = document.getElementById('startBtn');
        const playBtn = document.getElementById('playBtn');
        const resetBtn = document.getElementById('resetBtn');

        playerCountInput.addEventListener('input', (e) => {
            let value = parseInt(e.target.value, 10);
            if (isNaN(value) || value < 2) {
                value = 2;
            } else if (value > 10) {
                value = 10;
            }
            this.playerCount = value;
        });

        startBtn.addEventListener('click', () => {
            const inputValue = parseInt(playerCountInput.value, 10);
            
            if (isNaN(inputValue)) {
                alert('请输入有效的参与人数！');
                playerCountInput.value = 2;
                playerCountInput.focus();
                return;
            }
            
            if (inputValue < 2) {
                alert('参与人数不能少于2人！');
                playerCountInput.value = 2;
                playerCountInput.focus();
                return;
            }
            
            if (inputValue > 10) {
                alert('参与人数最多为10人！');
                playerCountInput.value = 10;
                playerCountInput.focus();
                return;
            }
            
            this.playerCount = inputValue;
            this.startGame();
        });

        playBtn.addEventListener('click', () => {
            this.playRound();
        });

        resetBtn.addEventListener('click', () => {
            this.resetGame();
        });
    }

    startGame() {
        this.initPlayers();
        
        document.getElementById('setupPanel').style.display = 'none';
        document.getElementById('gamePanel').style.display = 'flex';
        
        this.renderHands();
        this.renderStats();
    }

    initPlayers() {
        this.players = [];
        for (let i = 0; i < this.playerCount; i++) {
            this.players.push({
                id: i,
                name: `玩家${i + 1}`,
                score: 0,
                choice: null,
                isWinner: false,
                isLoser: false
            });
        }
    }

    renderHands() {
        const container = document.getElementById('handsContainer');
        container.innerHTML = '';

        this.players.forEach((player, index) => {
            const handWrapper = document.createElement('div');
            handWrapper.className = 'hand-wrapper';
            handWrapper.id = `player-${player.id}`;

            const label = document.createElement('div');
            label.className = 'hand-label';
            label.textContent = player.name;

            const hand = document.createElement('div');
            hand.className = 'hand';
            hand.id = `hand-${player.id}`;
            hand.innerHTML = CONFIG.HAND_EMOJIS.ready;

            handWrapper.appendChild(label);
            handWrapper.appendChild(hand);
            container.appendChild(handWrapper);
        });
    }

    renderStats() {
        const statsTable = document.getElementById('statsTable');
        statsTable.innerHTML = '';

        this.players.forEach(player => {
            const statCard = document.createElement('div');
            statCard.className = `stat-card ${player.isWinner ? 'winner' : ''} ${player.isLoser ? 'loser' : ''}`;
            
            const nameDiv = document.createElement('div');
            nameDiv.className = 'player-name';
            nameDiv.textContent = player.name;

            const scoreDiv = document.createElement('div');
            scoreDiv.className = 'player-score';
            scoreDiv.textContent = player.score;

            const labelDiv = document.createElement('div');
            labelDiv.className = 'score-label';
            labelDiv.textContent = '分数';

            statCard.appendChild(nameDiv);
            statCard.appendChild(scoreDiv);
            statCard.appendChild(labelDiv);
            statsTable.appendChild(statCard);
        });
    }

    async playRound() {
        if (this.isPlaying) return;
        
        this.isPlaying = true;
        const playBtn = document.getElementById('playBtn');
        playBtn.disabled = true;
        
        document.getElementById('resultPanel').style.display = 'none';
        
        this.players.forEach(player => {
            player.isWinner = false;
            player.isLoser = false;
            player.choice = null;
        });

        await this.shakeHands();
        this.makeChoices();
        await this.showHands();
        
        this.determineWinner();
        this.updateScores();
        this.renderStats();
        this.showResult();
        
        this.isPlaying = false;
        playBtn.disabled = false;
    }

    async shakeHands() {
        this.players.forEach(player => {
            const hand = document.getElementById(`hand-${player.id}`);
            hand.innerHTML = CONFIG.HAND_EMOJIS.ready;
            hand.className = 'hand shaking';
            hand.style.transform = '';
        });

        await this.sleep(1500);
    }

    makeChoices() {
        const choices = ['rock', 'paper', 'scissors'];
        this.players.forEach(player => {
            player.choice = choices[Math.floor(Math.random() * choices.length)];
        });
    }

    async showHands() {
        this.players.forEach(player => {
            const hand = document.getElementById(`hand-${player.id}`);
            hand.className = `hand show`;
            hand.innerHTML = CONFIG.HAND_EMOJIS[player.choice];
            hand.style.transform = '';
        });

        await this.sleep(800);
    }

    determineWinner() {
        const choices = this.players.map(p => p.choice);
        const uniqueChoices = [...new Set(choices)];

        if (uniqueChoices.length === 1 || uniqueChoices.length === 3) {
            return;
        }

        const wins = this.determineWinningChoice(uniqueChoices);
        
        this.players.forEach(player => {
            if (wins.includes(player.choice)) {
                player.isWinner = true;
            } else {
                player.isLoser = true;
            }
        });
    }

    determineWinningChoice(uniqueChoices) {
        const winningRules = {
            'rock': 'scissors',
            'paper': 'rock',
            'scissors': 'paper'
        };

        if (uniqueChoices.includes('rock') && uniqueChoices.includes('scissors')) {
            return ['rock'];
        }
        if (uniqueChoices.includes('paper') && uniqueChoices.includes('rock')) {
            return ['paper'];
        }
        if (uniqueChoices.includes('scissors') && uniqueChoices.includes('paper')) {
            return ['scissors'];
        }

        return [];
    }

    updateScores() {
        this.players.forEach(player => {
            if (player.isWinner) {
                player.score += 1;
            } else if (player.isLoser) {
                player.score -= 1;
            }
        });
    }

    showResult() {
        const resultPanel = document.getElementById('resultPanel');
        const resultTitle = document.getElementById('resultTitle');
        const resultDetails = document.getElementById('resultDetails');

        const winners = this.players.filter(p => p.isWinner);
        const losers = this.players.filter(p => p.isLoser);

        if (winners.length === 0 && losers.length === 0) {
            resultTitle.textContent = '🤝 平局！';
        } else {
            resultTitle.textContent = `🎉 ${winners.map(w => w.name).join(', ')} 获胜！`;
        }

        let detailsHtml = '';
        
        this.players.forEach(player => {
            let scoreInfo = '';
            let itemClass = 'draw';
            
            if (player.isWinner) {
                scoreInfo = ' (+1分)';
                itemClass = 'win';
            } else if (player.isLoser) {
                scoreInfo = ' (-1分)';
                itemClass = 'lose';
            }
            
            detailsHtml += `
                <div class="result-item ${itemClass}">
                    ${player.name}: ${CONFIG.HAND_EMOJIS[player.choice]} ${CONFIG.CHOICE_NAMES[player.choice]}${scoreInfo}
                </div>
            `;
        });

        resultDetails.innerHTML = detailsHtml;
        resultPanel.style.display = 'block';
    }

    resetGame() {
        this.players = [];
        this.isPlaying = false;
        this.roundResult = null;
        
        document.getElementById('gamePanel').style.display = 'none';
        document.getElementById('setupPanel').style.display = 'flex';
        document.getElementById('resultPanel').style.display = 'none';
        
        document.getElementById('playBtn').disabled = false;
    }

    sleep(ms) {
        return new Promise(resolve => setTimeout(resolve, ms));
    }
}
