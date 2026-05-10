import { state } from './state.js';
import { getWindowElement } from './window-element.js';

let currentFullscreenWindowId = null;

export function toggleFullscreen(windowId) {
    const win = state.windows.find(w => w.id === windowId);
    if (!win) return;
    
    const windowEl = getWindowElement(windowId);
    if (!windowEl) return;
    
    if (document.fullscreenElement) {
        document.exitFullscreen();
        currentFullscreenWindowId = null;
    } else {
        currentFullscreenWindowId = windowId;
        windowEl.requestFullscreen().catch(err => {
            console.error('Fullscreen error:', err);
        });
    }
}

export function clearDragResizeState() {
    state.isDraggingWindow = false;
    state.dragWindowId = null;
    state.isResizingWindow = false;
    state.resizeWindowId = null;
    state.resizeDirection = null;
}

document.addEventListener('fullscreenchange', () => {
    if (!document.fullscreenElement && currentFullscreenWindowId) {
        currentFullscreenWindowId = null;
    }
});
