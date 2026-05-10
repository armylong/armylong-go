import { state } from './state.js';
import { handleDockDragStart, handleDockDrag, handleDockDragEnd } from './dock-manager.js';
import { updateDraggingWindow, updateResizingWindow, clearDragResizeState } from './window-manager.js';

export function bindEvents() {
    bindAppleLogoEvent();
    bindDockEvents();
}

export function bindAppleLogoEvent() {
    const appleLogo = document.querySelector('.apple-logo');
    if (appleLogo) {
        appleLogo.onclick = (e) => {
            e.stopPropagation();
            toggleAppleMenu();
        };
    }
}

export function bindDockEvents() {
    const dockHandle = document.getElementById('dockHandle');
    const dock = document.getElementById('dock');
    
    if (dockHandle && dock) {
        dockHandle.addEventListener('mousedown', handleDockDragStart);
        document.addEventListener('mousemove', handleDockDrag);
        document.addEventListener('mouseup', handleDockDragEnd);
    }
}

document.addEventListener('mousemove', (e) => {
    updateDraggingWindow(e);
    updateResizingWindow(e);
});

document.addEventListener('mouseup', () => {
    clearDragResizeState();
});
