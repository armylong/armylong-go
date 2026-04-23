import {
    TABLE_WIDTH,
    TABLE_HEIGHT,
    CUSHION_WIDTH,
    CUSHION_COLOR,
    FELT_COLOR,
    BORDER_COLOR,
    BALL_RADIUS,
    POCKET_RADIUS,
    BALL_COLORS,
    BALL_STRIPES,
    COLORS,
    CUE_LENGTH,
    CUE_WIDTH,
    MAX_POWER,
    MIN_POWER,
    GAME_STATES
} from './config.js';

export class Renderer {
    constructor(canvas) {
        this.canvas = canvas;
        this.ctx = canvas.getContext('2d');
        this.scale = 1;
        this.offsetX = 0;
        this.offsetY = 0;

        this.resize();
        window.addEventListener('resize', () => this.resize());
    }

    resize() {
        const container = this.canvas.parentElement;
        const maxWidth = container.clientWidth - 40;
        const maxHeight = container.clientHeight - 40;

        const tableRatio = TABLE_WIDTH / TABLE_HEIGHT;
        const screenRatio = maxWidth / maxHeight;

        if (screenRatio > tableRatio) {
            this.scale = maxHeight / TABLE_HEIGHT;
        } else {
            this.scale = maxWidth / TABLE_WIDTH;
        }

        this.canvas.width = TABLE_WIDTH;
        this.canvas.height = TABLE_HEIGHT;

        this.canvas.style.width = `${TABLE_WIDTH * this.scale}px`;
        this.canvas.style.height = `${TABLE_HEIGHT * this.scale}px`;

        this.offsetX = (maxWidth - TABLE_WIDTH * this.scale) / 2;
        this.offsetY = (maxHeight - TABLE_HEIGHT * this.scale) / 2;
    }

    getScale() {
        return this.scale;
    }

    getOffset() {
        return { x: this.offsetX, y: this.offsetY };
    }

    render(game, isMouseDown = false) {
        this.ctx.clearRect(0, 0, TABLE_WIDTH, TABLE_HEIGHT);

        this.drawTable();
        this.drawPockets(game.getPockets());

        if (game.getState() === GAME_STATES.AIMING) {
            this.drawTrajectory(game.getTrajectoryPoints());
        }

        this.drawBalls(game.getBalls());

        if (game.getState() === GAME_STATES.AIMING) {
            this.drawCue(game);
            this.drawAimHint(isMouseDown);
        }

        this.drawScoreboard(game);
        this.drawMessage(game.getMessage());

        if (game.getState() === GAME_STATES.GAME_OVER) {
            this.drawGameOver(game);
        }
    }

    drawTable() {
        this.ctx.fillStyle = BORDER_COLOR;
        this.ctx.fillRect(0, 0, TABLE_WIDTH, TABLE_HEIGHT);

        this.ctx.fillStyle = FELT_COLOR;
        this.ctx.fillRect(
            CUSHION_WIDTH,
            CUSHION_WIDTH,
            TABLE_WIDTH - 2 * CUSHION_WIDTH,
            TABLE_HEIGHT - 2 * CUSHION_WIDTH
        );

        this.ctx.strokeStyle = CUSHION_COLOR;
        this.ctx.lineWidth = 4;
        this.ctx.strokeRect(
            CUSHION_WIDTH,
            CUSHION_WIDTH,
            TABLE_WIDTH - 2 * CUSHION_WIDTH,
            TABLE_HEIGHT - 2 * CUSHION_WIDTH
        );

        this.ctx.strokeStyle = 'rgba(255, 255, 255, 0.1)';
        this.ctx.lineWidth = 2;
        this.ctx.setLineDash([5, 5]);
        
        const headStringX = CUSHION_WIDTH + 150;
        this.ctx.beginPath();
        this.ctx.moveTo(headStringX, CUSHION_WIDTH);
        this.ctx.lineTo(headStringX, TABLE_HEIGHT - CUSHION_WIDTH);
        this.ctx.stroke();

        this.ctx.setLineDash([]);
    }

    drawPockets(pockets) {
        this.ctx.fillStyle = '#000000';
        for (const pocket of pockets) {
            this.ctx.beginPath();
            this.ctx.arc(pocket.x, pocket.y, POCKET_RADIUS, 0, Math.PI * 2);
            this.ctx.fill();
        }
    }

    drawBalls(balls) {
        for (const ball of balls) {
            if (ball.pocketed) continue;

            this.drawBall(ball);
        }
    }

    drawBall(ball) {
        const x = ball.x;
        const y = ball.y;
        const radius = ball.radius;

        const gradient = this.ctx.createRadialGradient(
            x - radius * 0.3,
            y - radius * 0.3,
            radius * 0.1,
            x,
            y,
            radius
        );

        const baseColor = BALL_COLORS[ball.number] || '#ffffff';
        
        if (ball.number === 0) {
            gradient.addColorStop(0, '#ffffff');
            gradient.addColorStop(1, '#e0e0e0');
        } else if (BALL_STRIPES[ball.number]) {
            gradient.addColorStop(0, '#ffffff');
            gradient.addColorStop(1, baseColor);
        } else {
            gradient.addColorStop(0, this.lightenColor(baseColor, 30));
            gradient.addColorStop(1, baseColor);
        }

        this.ctx.beginPath();
        this.ctx.arc(x, y, radius, 0, Math.PI * 2);
        this.ctx.fillStyle = gradient;
        this.ctx.fill();

        if (BALL_STRIPES[ball.number]) {
            this.ctx.save();
            this.ctx.beginPath();
            this.ctx.arc(x, y, radius, 0, Math.PI * 2);
            this.ctx.clip();

            this.ctx.fillStyle = baseColor;
            this.ctx.fillRect(x - radius, y - radius * 0.4, radius * 2, radius * 0.8);

            this.ctx.restore();
        }

        if (ball.number > 0) {
            this.ctx.fillStyle = '#ffffff';
            this.ctx.beginPath();
            this.ctx.arc(x, y, radius * 0.4, 0, Math.PI * 2);
            this.ctx.fill();

            this.ctx.fillStyle = '#000000';
            this.ctx.font = `bold ${radius * 0.5}px Arial`;
            this.ctx.textAlign = 'center';
            this.ctx.textBaseline = 'middle';
            this.ctx.fillText(ball.number.toString(), x, y);
        }

        const highlightGradient = this.ctx.createRadialGradient(
            x - radius * 0.3,
            y - radius * 0.3,
            0,
            x - radius * 0.3,
            y - radius * 0.3,
            radius * 0.5
        );
        highlightGradient.addColorStop(0, 'rgba(255, 255, 255, 0.6)');
        highlightGradient.addColorStop(1, 'rgba(255, 255, 255, 0)');

        this.ctx.beginPath();
        this.ctx.arc(x - radius * 0.3, y - radius * 0.3, radius * 0.5, 0, Math.PI * 2);
        this.ctx.fillStyle = highlightGradient;
        this.ctx.fill();

        this.ctx.strokeStyle = 'rgba(0, 0, 0, 0.3)';
        this.ctx.lineWidth = 1;
        this.ctx.beginPath();
        this.ctx.arc(x, y, radius, 0, Math.PI * 2);
        this.ctx.stroke();
    }

    lightenColor(color, percent) {
        const num = parseInt(color.replace('#', ''), 16);
        const amt = Math.round(2.55 * percent);
        const R = (num >> 16) + amt;
        const G = (num >> 8 & 0x00FF) + amt;
        const B = (num & 0x0000FF) + amt;
        return '#' + (
            0x1000000 +
            (R < 255 ? R < 1 ? 0 : R : 255) * 0x10000 +
            (G < 255 ? G < 1 ? 0 : G : 255) * 0x100 +
            (B < 255 ? B < 1 ? 0 : B : 255)
        ).toString(16).slice(1);
    }

    drawTrajectory(points) {
        if (points.length < 2) return;

        this.ctx.strokeStyle = COLORS.TRAIL_LINE;
        this.ctx.lineWidth = 2;
        this.ctx.setLineDash([5, 5]);

        this.ctx.beginPath();
        this.ctx.moveTo(points[0].x, points[0].y);

        for (let i = 1; i < points.length; i++) {
            this.ctx.lineTo(points[i].x, points[i].y);
        }
        this.ctx.stroke();

        this.ctx.setLineDash([]);

        for (let i = 1; i < points.length; i++) {
            const point = points[i];
            if (point.isBounce) {
                this.ctx.fillStyle = COLORS.TRAIL_DOT;
                this.ctx.beginPath();
                this.ctx.arc(point.x, point.y, 4, 0, Math.PI * 2);
                this.ctx.fill();
            }
            if (point.hitBall !== undefined) {
                this.ctx.fillStyle = '#f39c12';
                this.ctx.beginPath();
                this.ctx.arc(point.x, point.y, 6, 0, Math.PI * 2);
                this.ctx.fill();
            }
        }
    }

    drawCue(game) {
        const whiteBall = game.getWhiteBall();
        const angle = game.getCueAngle();
        const power = game.getCuePower();

        const cueStartX = whiteBall.x - Math.cos(angle) * (BALL_RADIUS + 5);
        const cueStartY = whiteBall.y - Math.sin(angle) * (BALL_RADIUS + 5);

        const powerRatio = (power - MIN_POWER) / (MAX_POWER - MIN_POWER);
        const pullBack = 30 + powerRatio * 50;

        const cueEndX = cueStartX - Math.cos(angle) * (CUE_LENGTH + pullBack);
        const cueEndY = cueStartY - Math.sin(angle) * (CUE_LENGTH + pullBack);

        this.ctx.save();

        this.ctx.strokeStyle = 'rgba(0, 0, 0, 0.3)';
        this.ctx.lineWidth = CUE_WIDTH + 2;
        this.ctx.beginPath();
        this.ctx.moveTo(cueEndX + 2, cueEndY + 2);
        this.ctx.lineTo(cueStartX + 2, cueStartY + 2);
        this.ctx.stroke();

        const cueGradient = this.ctx.createLinearGradient(cueEndX, cueEndY, cueStartX, cueStartY);
        cueGradient.addColorStop(0, '#654321');
        cueGradient.addColorStop(0.3, '#8b4513');
        cueGradient.addColorStop(0.7, '#a0522d');
        cueGradient.addColorStop(1, '#d2691e');

        this.ctx.strokeStyle = COLORS.CUE_COLOR;
        this.ctx.lineWidth = CUE_WIDTH;
        this.ctx.beginPath();
        this.ctx.moveTo(cueEndX, cueEndY);
        this.ctx.lineTo(cueStartX, cueStartY);
        this.ctx.stroke();

        this.ctx.fillStyle = COLORS.CUE_TIP_COLOR;
        this.ctx.beginPath();
        this.ctx.arc(cueStartX, cueStartY, 3, 0, Math.PI * 2);
        this.ctx.fill();

        this.ctx.restore();

        this.drawPowerBar(power);
    }

    drawPowerBar(power) {
        const barWidth = 150;
        const barHeight = 15;
        const barX = CUSHION_WIDTH + 20;
        const barY = TABLE_HEIGHT - CUSHION_WIDTH - 30;

        this.ctx.fillStyle = COLORS.POWER_BAR_BG;
        this.ctx.fillRect(barX - 2, barY - 2, barWidth + 4, barHeight + 4);

        this.ctx.fillStyle = '#333';
        this.ctx.fillRect(barX, barY, barWidth, barHeight);

        const powerRatio = (power - MIN_POWER) / (MAX_POWER - MIN_POWER);
        const fillWidth = powerRatio * barWidth;

        const powerGradient = this.ctx.createLinearGradient(barX, barY, barX + barWidth, barY);
        powerGradient.addColorStop(0, '#27ae60');
        powerGradient.addColorStop(0.5, '#f39c12');
        powerGradient.addColorStop(1, '#e74c3c');

        this.ctx.fillStyle = powerGradient;
        this.ctx.fillRect(barX, barY, fillWidth, barHeight);

        this.ctx.strokeStyle = '#fff';
        this.ctx.lineWidth = 2;
        this.ctx.strokeRect(barX, barY, barWidth, barHeight);

        this.ctx.fillStyle = '#fff';
        this.ctx.font = 'bold 12px Arial';
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'middle';
        this.ctx.fillText(`力道: ${Math.round(powerRatio * 100)}%`, barX + barWidth / 2, barY - 10);
    }

    drawScoreboard(game) {
        const score = game.getScore();
        const target = game.getCurrentTarget();

        const boxWidth = 120;
        const boxHeight = 80;
        const boxX = TABLE_WIDTH - CUSHION_WIDTH - boxWidth - 20;
        const boxY = CUSHION_WIDTH + 20;

        this.ctx.fillStyle = COLORS.SCOREBOARD_BG;
        this.ctx.fillRect(boxX, boxY, boxWidth, boxHeight);

        this.ctx.strokeStyle = '#fff';
        this.ctx.lineWidth = 2;
        this.ctx.strokeRect(boxX, boxY, boxWidth, boxHeight);

        this.ctx.fillStyle = '#fff';
        this.ctx.font = 'bold 14px Arial';
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'top';
        this.ctx.fillText('计分板', boxX + boxWidth / 2, boxY + 8);

        this.ctx.font = '12px Arial';
        this.ctx.textAlign = 'left';
        this.ctx.fillText(`胜: ${score.wins}`, boxX + 10, boxY + 30);
        this.ctx.fillText(`负: ${score.losses}`, boxX + 10, boxY + 48);

        this.ctx.font = 'bold 11px Arial';
        this.ctx.fillStyle = '#f39c12';
        this.ctx.fillText(`目标: ${target}号`, boxX + 10, boxY + 66);
    }

    drawMessage(message) {
        if (!message) return;

        const boxWidth = 300;
        const boxHeight = 40;
        const boxX = TABLE_WIDTH / 2 - boxWidth / 2;
        const boxY = CUSHION_WIDTH + 30;

        this.ctx.fillStyle = 'rgba(0, 0, 0, 0.8)';
        this.ctx.fillRect(boxX, boxY, boxWidth, boxHeight);

        this.ctx.strokeStyle = '#f39c12';
        this.ctx.lineWidth = 2;
        this.ctx.strokeRect(boxX, boxY, boxWidth, boxHeight);

        this.ctx.fillStyle = '#fff';
        this.ctx.font = 'bold 16px Arial';
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'middle';
        this.ctx.fillText(message, TABLE_WIDTH / 2, boxY + boxHeight / 2);
    }

    drawGameOver(game) {
        const score = game.getScore();
        const isWin = score.wins > score.losses || game.getMessage().includes('赢');

        this.ctx.fillStyle = 'rgba(0, 0, 0, 0.7)';
        this.ctx.fillRect(0, 0, TABLE_WIDTH, TABLE_HEIGHT);

        const centerX = TABLE_WIDTH / 2;
        const centerY = TABLE_HEIGHT / 2;

        this.ctx.fillStyle = isWin ? '#27ae60' : '#e74c3c';
        this.ctx.font = 'bold 48px Arial';
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'middle';
        this.ctx.fillText(isWin ? '胜利！' : '失败！', centerX, centerY - 40);

        this.ctx.fillStyle = '#fff';
        this.ctx.font = '24px Arial';
        this.ctx.fillText(`比分: ${score.wins} - ${score.losses}`, centerX, centerY + 10);

        this.ctx.font = '18px Arial';
        this.ctx.fillStyle = '#ccc';
        this.ctx.fillText('按 R 键重新开始', centerX, centerY + 50);
    }

    drawAimHint(isMouseDown) {
        const boxWidth = 280;
        const boxHeight = 35;
        const boxX = CUSHION_WIDTH + 20;
        const boxY = CUSHION_WIDTH + 20;

        this.ctx.fillStyle = isMouseDown ? 'rgba(46, 204, 113, 0.9)' : 'rgba(52, 152, 219, 0.9)';
        this.ctx.fillRect(boxX - 2, boxY - 2, boxWidth + 4, boxHeight + 4);

        this.ctx.fillStyle = 'rgba(0, 0, 0, 0.8)';
        this.ctx.fillRect(boxX, boxY, boxWidth, boxHeight);

        this.ctx.fillStyle = '#fff';
        this.ctx.font = 'bold 12px Arial';
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'middle';

        if (isMouseDown) {
            this.ctx.fillText('🔒 方向已锁定 - 前后移动调力道，释放击球', boxX + boxWidth / 2, boxY + boxHeight / 2);
        } else {
            this.ctx.fillText('🎯 自由瞄准 - 移动鼠标调方向，点击按住锁定', boxX + boxWidth / 2, boxY + boxHeight / 2);
        }
    }
}
