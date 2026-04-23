import { Game } from './game.js';
import { Renderer } from './renderer.js';
import { GAME_STATES, MAX_POWER, MIN_POWER } from './config.js';

document.addEventListener('DOMContentLoaded', () => {
    const canvas = document.getElementById('gameCanvas');
    const shootButton = document.getElementById('shootButton');
    const restartButton = document.getElementById('restartButton');

    const game = new Game();
    const renderer = new Renderer(canvas);

    let isMouseDown = false;
    
    let lockedAngle = 0;
    let lockedPower = 0;
    let lockedMouseX = 0;
    let lockedMouseY = 0;

    function getGameCoords(e) {
        const rect = canvas.getBoundingClientRect();
        const scale = renderer.getScale();
        const screenX = e.clientX - rect.left;
        const screenY = e.clientY - rect.top;
        return {
            x: screenX / scale,
            y: screenY / scale
        };
    }

    function updateAim(e) {
        if (game.getState() !== GAME_STATES.AIMING) return;

        const coords = getGameCoords(e);
        const whiteBall = game.getWhiteBall();
        
        const dx = coords.x - whiteBall.x;
        const dy = coords.y - whiteBall.y;

        if (!isMouseDown) {
            const angle = Math.atan2(dy, dx);
            const dist = Math.sqrt(dx * dx + dy * dy);
            const powerRange = MAX_POWER - MIN_POWER;
            const power = MIN_POWER + Math.min(dist / 50, 1) * powerRange;
            
            game.setCueAngleAndPower(angle, power);
        } else {
            const cueDirX = -Math.cos(lockedAngle);
            const cueDirY = -Math.sin(lockedAngle);
            
            const moveX = coords.x - lockedMouseX;
            const moveY = coords.y - lockedMouseY;
            
            const moveAlongCue = moveX * cueDirX + moveY * cueDirY;
            
            const powerRange = MAX_POWER - MIN_POWER;
            const powerDelta = (moveAlongCue / 150) * powerRange;
            const newPower = Math.max(MIN_POWER, Math.min(MAX_POWER, lockedPower + powerDelta));
            
            game.setCueAngleAndPower(lockedAngle, newPower);
        }
    }

    function handleMouseDown(e) {
        if (game.getState() !== GAME_STATES.AIMING) return;

        isMouseDown = true;
        
        lockedAngle = game.getCueAngle();
        lockedPower = game.getCuePower();
        
        const coords = getGameCoords(e);
        lockedMouseX = coords.x;
        lockedMouseY = coords.y;
    }

    function handleMouseUp(e) {
        if (isMouseDown && game.getState() === GAME_STATES.AIMING) {
            game.shoot();
        }
        isMouseDown = false;
    }

    canvas.addEventListener('mousemove', updateAim);
    canvas.addEventListener('mousedown', handleMouseDown);
    canvas.addEventListener('mouseup', handleMouseUp);
    canvas.addEventListener('mouseleave', () => {
        isMouseDown = false;
    });

    shootButton.addEventListener('click', () => {
        if (game.getState() === GAME_STATES.AIMING) {
            game.shoot();
        }
    });

    restartButton.addEventListener('click', () => {
        game.restart();
        isMouseDown = false;
    });

    document.addEventListener('keydown', (event) => {
        if (event.code === 'KeyR') {
            game.restart();
            isMouseDown = false;
        }
        if (event.code === 'Space') {
            event.preventDefault();
            if (game.getState() === GAME_STATES.AIMING) {
                game.shoot();
            }
        }
    });

    function gameLoop() {
        game.update();
        renderer.render(game, isMouseDown);
        requestAnimationFrame(gameLoop);
    }

    game.updateTrajectory();
    gameLoop();
});
