import {
    TABLE_WIDTH,
    TABLE_HEIGHT,
    CUSHION_WIDTH,
    BALL_RADIUS,
    POCKET_RADIUS,
    GAME_STATES,
    MAX_POWER,
    MIN_POWER,
    TRAIL_BOUNCES
} from './config.js';
import { Ball } from './ball.js';
import { Physics } from './physics.js';

export class Game {
    constructor() {
        this.state = GAME_STATES.AIMING;
        this.balls = [];
        this.whiteBall = null;
        this.cueAngle = 0;
        this.cuePower = 5;
        this.pockets = [];
        this.tableBounds = null;
        this.trajectoryPoints = [];
        this.score = 0;
        this.gamesWon = 0;
        this.gamesLost = 0;
        this.currentTarget = 1;
        this.firstContact = null;
        this.breakShot = true;
        this.message = '';
        this.messageTimer = null;

        this.initTable();
        this.initBalls();
        this.initPockets();
    }

    initTable() {
        const playLeft = CUSHION_WIDTH;
        const playTop = CUSHION_WIDTH;
        const playRight = TABLE_WIDTH - CUSHION_WIDTH;
        const playBottom = TABLE_HEIGHT - CUSHION_WIDTH;

        this.tableBounds = {
            left: playLeft,
            right: playRight,
            top: playTop,
            bottom: playBottom,
            radius: BALL_RADIUS
        };
    }

    initPockets() {
        const playLeft = CUSHION_WIDTH;
        const playTop = CUSHION_WIDTH;
        const playRight = TABLE_WIDTH - CUSHION_WIDTH;
        const playBottom = TABLE_HEIGHT - CUSHION_WIDTH;

        this.pockets = [
            { x: playLeft, y: playTop },
            { x: TABLE_WIDTH / 2, y: playTop },
            { x: playRight, y: playTop },
            { x: playLeft, y: playBottom },
            { x: TABLE_WIDTH / 2, y: playBottom },
            { x: playRight, y: playBottom }
        ];
    }

    initBalls() {
        this.balls = [];

        const startX = CUSHION_WIDTH + 150;
        const startY = TABLE_HEIGHT / 2;
        this.whiteBall = new Ball(0, startX, startY);
        this.balls.push(this.whiteBall);

        const rackX = TABLE_WIDTH - 200;
        const rackY = TABLE_HEIGHT / 2;
        const spacing = BALL_RADIUS * 2.2;

        const rackOrder = [
            [1],
            [2, 3],
            [8, 9, 4],
            [5, 6, 7]
        ];

        for (let row = 0; row < rackOrder.length; row++) {
            const rowBalls = rackOrder[row];
            const rowOffsetX = row * spacing * Math.cos(Math.PI / 6);
            const rowStartY = rackY - (rowBalls.length - 1) * spacing / 2;

            for (let col = 0; col < rowBalls.length; col++) {
                const ballNum = rowBalls[col];
                const x = rackX + rowOffsetX;
                const y = rowStartY + col * spacing;
                this.balls.push(new Ball(ballNum, x, y));
            }
        }
    }

    setCueAngleAndPower(angle, power) {
        if (this.state !== GAME_STATES.AIMING) return;
        
        this.cueAngle = angle;
        this.cuePower = Math.max(MIN_POWER, Math.min(MAX_POWER, power));
        this.updateTrajectory();
    }

    updateTrajectory() {
        this.trajectoryPoints = Physics.predictTrajectory(
            this.whiteBall,
            this.cueAngle,
            this.cuePower,
            this.tableBounds,
            this.balls,
            TRAIL_BOUNCES
        );
    }

    shoot() {
        if (this.state !== GAME_STATES.AIMING) return;

        const power = this.cuePower;
        this.whiteBall.vx = Math.cos(this.cueAngle) * power;
        this.whiteBall.vy = Math.sin(this.cueAngle) * power;

        this.state = GAME_STATES.MOVING;
        this.firstContact = null;
        this.trajectoryPoints = [];
    }

    update() {
        if (this.state !== GAME_STATES.MOVING) return;

        let allStopped = true;

        for (const ball of this.balls) {
            if (ball.pocketed) continue;

            ball.update();
            Physics.resolveWallCollision(ball, this.tableBounds);

            if (ball.isMoving()) {
                allStopped = false;
            }
        }

        for (let i = 0; i < this.balls.length; i++) {
            for (let j = i + 1; j < this.balls.length; j++) {
                const b1 = this.balls[i];
                const b2 = this.balls[j];

                if (b1.pocketed || b2.pocketed) continue;

                if (Physics.checkCollision(b1, b2)) {
                    if (this.firstContact === null) {
                        if (b1.number === 0 || b2.number === 0) {
                            this.firstContact = b1.number === 0 ? b2.number : b1.number;
                        }
                    }
                    Physics.resolveBallCollision(b1, b2);
                }
            }
        }

        for (const ball of this.balls) {
            if (ball.pocketed) continue;
            Physics.checkPocket(ball, this.pockets, POCKET_RADIUS);
        }

        if (allStopped) {
            this.checkGameState();
        }
    }

    checkGameState() {
        const whitePocketed = this.whiteBall.pocketed;
        const ninePocketed = this.balls.find(b => b.number === 9)?.pocketed;

        if (whitePocketed) {
            this.gamesLost++;
            this.showMessage('白球入袋！你输了！');
            this.state = GAME_STATES.GAME_OVER;
            return;
        }

        if (ninePocketed) {
            if (this.breakShot) {
                if (this.firstContact === 1 || this.firstContact === null) {
                    this.gamesWon++;
                    this.showMessage('黄金开球！你赢了！');
                    this.state = GAME_STATES.GAME_OVER;
                    return;
                }
            } else {
                if (this.firstContact === this.currentTarget) {
                    this.gamesWon++;
                    this.showMessage('9号球入袋！你赢了！');
                    this.state = GAME_STATES.GAME_OVER;
                    return;
                }
            }
        }

        this.breakShot = false;

        let lowestUnpocketed = 9;
        for (let i = 1; i <= 9; i++) {
            const ball = this.balls.find(b => b.number === i);
            if (ball && !ball.pocketed) {
                lowestUnpocketed = i;
                break;
            }
        }

        if (this.firstContact === null && !this.breakShot) {
            this.showMessage('犯规：未击中任何球！');
            this.state = GAME_STATES.GAME_OVER;
            this.gamesLost++;
            return;
        }

        if (this.firstContact !== null && this.firstContact !== this.currentTarget) {
            this.showMessage(`犯规：必须先击打${this.currentTarget}号球！`);
            this.state = GAME_STATES.GAME_OVER;
            this.gamesLost++;
            return;
        }

        const targetBall = this.balls.find(b => b.number === this.currentTarget);
        if (targetBall && targetBall.pocketed) {
            this.currentTarget++;
            this.showMessage(`${this.currentTarget - 1}号球入袋！`);
        }

        this.state = GAME_STATES.AIMING;
        this.updateTrajectory();
    }

    showMessage(msg) {
        this.message = msg;
        if (this.messageTimer) {
            clearTimeout(this.messageTimer);
        }
        this.messageTimer = setTimeout(() => {
            this.message = '';
        }, 3000);
    }

    restart() {
        this.state = GAME_STATES.AIMING;
        this.currentTarget = 1;
        this.firstContact = null;
        this.breakShot = true;
        this.message = '';
        this.trajectoryPoints = [];
        this.cueAngle = 0;
        this.cuePower = 5;

        this.initBalls();
        this.updateTrajectory();
    }

    getTableBounds() {
        return this.tableBounds;
    }

    getPockets() {
        return this.pockets;
    }

    getBalls() {
        return this.balls;
    }

    getWhiteBall() {
        return this.whiteBall;
    }

    getCueAngle() {
        return this.cueAngle;
    }

    getCuePower() {
        return this.cuePower;
    }

    getTrajectoryPoints() {
        return this.trajectoryPoints;
    }

    getState() {
        return this.state;
    }

    getScore() {
        return {
            wins: this.gamesWon,
            losses: this.gamesLost
        };
    }

    getCurrentTarget() {
        return this.currentTarget;
    }

    getMessage() {
        return this.message;
    }
}
