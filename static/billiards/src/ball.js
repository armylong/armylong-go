import { BALL_RADIUS, BALL_MASS, FRICTION, MIN_VELOCITY } from './config.js';

export class Ball {
    constructor(number, x, y) {
        this.number = number;
        this.x = x;
        this.y = y;
        this.vx = 0;
        this.vy = 0;
        this.radius = BALL_RADIUS;
        this.mass = BALL_MASS;
        this.pocketed = false;
        this.inHand = false;
    }

    update() {
        if (this.pocketed) return;

        this.x += this.vx;
        this.y += this.vy;

        this.vx *= FRICTION;
        this.vy *= FRICTION;

        if (Math.abs(this.vx) < MIN_VELOCITY) this.vx = 0;
        if (Math.abs(this.vy) < MIN_VELOCITY) this.vy = 0;
    }

    isMoving() {
        return Math.abs(this.vx) > 0 || Math.abs(this.vy) > 0;
    }

    getSpeed() {
        return Math.sqrt(this.vx * this.vx + this.vy * this.vy);
    }

    getAngle() {
        return Math.atan2(this.vy, this.vx);
    }

    reset(x, y) {
        this.x = x;
        this.y = y;
        this.vx = 0;
        this.vy = 0;
        this.pocketed = false;
        this.inHand = false;
    }

    static distance(b1, b2) {
        const dx = b2.x - b1.x;
        const dy = b2.y - b1.y;
        return Math.sqrt(dx * dx + dy * dy);
    }

    static checkCollision(b1, b2) {
        const dist = Ball.distance(b1, b2);
        return dist <= b1.radius + b2.radius;
    }
}
