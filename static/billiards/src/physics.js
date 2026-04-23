import { RESTITUTION } from './config.js';
import { Ball } from './ball.js';

export class Physics {
    static resolveBallCollision(b1, b2) {
        if (!Ball.checkCollision(b1, b2)) return false;

        const dx = b2.x - b1.x;
        const dy = b2.y - b1.y;
        const dist = Math.sqrt(dx * dx + dy * dy);

        const nx = dx / dist;
        const ny = dy / dist;

        const overlap = (b1.radius + b2.radius) - dist;
        if (overlap > 0) {
            b1.x -= nx * (overlap / 2);
            b1.y -= ny * (overlap / 2);
            b2.x += nx * (overlap / 2);
            b2.y += ny * (overlap / 2);
        }

        const dvx = b1.vx - b2.vx;
        const dvy = b1.vy - b2.vy;

        const dvDotN = dvx * nx + dvy * ny;

        if (dvDotN > 0) return true;

        const totalMass = b1.mass + b2.mass;
        const impulse = (2 * dvDotN) / totalMass;

        b1.vx -= impulse * b2.mass * nx * RESTITUTION;
        b1.vy -= impulse * b2.mass * ny * RESTITUTION;
        b2.vx += impulse * b1.mass * nx * RESTITUTION;
        b2.vy += impulse * b1.mass * ny * RESTITUTION;

        return true;
    }

    static resolveWallCollision(ball, tableBounds) {
        if (ball.pocketed) return false;

        const { left, right, top, bottom, radius } = tableBounds;
        let collided = false;

        if (ball.x - radius < left) {
            ball.x = left + radius;
            ball.vx = Math.abs(ball.vx) * RESTITUTION;
            collided = true;
        } else if (ball.x + radius > right) {
            ball.x = right - radius;
            ball.vx = -Math.abs(ball.vx) * RESTITUTION;
            collided = true;
        }

        if (ball.y - radius < top) {
            ball.y = top + radius;
            ball.vy = Math.abs(ball.vy) * RESTITUTION;
            collided = true;
        } else if (ball.y + radius > bottom) {
            ball.y = bottom - radius;
            ball.vy = -Math.abs(ball.vy) * RESTITUTION;
            collided = true;
        }

        return collided;
    }

    static checkPocket(ball, pockets, pocketRadius) {
        if (ball.pocketed) return false;

        for (const pocket of pockets) {
            const dx = ball.x - pocket.x;
            const dy = ball.y - pocket.y;
            const dist = Math.sqrt(dx * dx + dy * dy);

            if (dist < pocketRadius) {
                ball.pocketed = true;
                ball.vx = 0;
                ball.vy = 0;
                return true;
            }
        }
        return false;
    }

    static predictTrajectory(whiteBall, angle, power, tableBounds, balls, maxBounces = 3) {
        const points = [];
        let x = whiteBall.x;
        let y = whiteBall.y;
        
        const vx = Math.cos(angle) * power;
        const vy = Math.sin(angle) * power;
        
        let dirX = vx > 0 ? 1 : -1;
        let dirY = vy > 0 ? 1 : -1;
        
        let currentAngle = angle;
        let bounces = 0;
        
        points.push({ x, y, isBounce: false });
        
        const step = 2;
        const maxSteps = 2000;
        let steps = 0;
        
        while (steps < maxSteps && bounces <= maxBounces) {
            steps++;
            
            const nextX = x + Math.cos(currentAngle) * step;
            const nextY = y + Math.sin(currentAngle) * step;
            
            let hitBall = null;
            for (const ball of balls) {
                if (ball.number === whiteBall.number || ball.pocketed) continue;
                
                const dx = nextX - ball.x;
                const dy = nextY - ball.y;
                const dist = Math.sqrt(dx * dx + dy * dy);
                
                if (dist < ball.radius + whiteBall.radius) {
                    hitBall = ball;
                    break;
                }
            }
            
            if (hitBall) {
                points.push({ x: nextX, y: nextY, isBounce: false, hitBall: hitBall.number });
                break;
            }
            
            const { left, right, top, bottom, radius } = tableBounds;
            
            let bounced = false;
            if (nextX - radius < left) {
                x = left + radius;
                currentAngle = Math.PI - currentAngle;
                bounces++;
                bounced = true;
            } else if (nextX + radius > right) {
                x = right - radius;
                currentAngle = Math.PI - currentAngle;
                bounces++;
                bounced = true;
            }
            
            if (nextY - radius < top) {
                y = top + radius;
                currentAngle = -currentAngle;
                bounces++;
                bounced = true;
            } else if (nextY + radius > bottom) {
                y = bottom - radius;
                currentAngle = -currentAngle;
                bounces++;
                bounced = true;
            }
            
            if (bounced) {
                points.push({ x, y, isBounce: true });
            } else {
                x = nextX;
                y = nextY;
            }
        }
        
        if (points.length === 1) {
            points.push({ x, y, isBounce: false });
        }
        
        return points;
    }
}
