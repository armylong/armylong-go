import { state } from './state.js';
import { updateWindowElementPosition } from './window-element.js';
import { bringWindowToFront, toggleMaximize } from './window-actions.js';

export function handleWindowTitlebarMouseDown(e) {
    const windowId = parseInt(e.currentTarget.dataset.windowId, 10);
    const win = state.windows.find(w => w.id === windowId);
    
    if (!win || win.isMaximized) return;
    
    if (e.target.closest('.window-controls')) return;
    
    state.isDraggingWindow = true;
    state.dragWindowId = windowId;
    state.dragStartX = e.clientX;
    state.dragStartY = e.clientY;
    state.dragWindowStartX = win.x;
    state.dragWindowStartY = win.y;
    
    bringWindowToFront(windowId);
    e.preventDefault();
}

export function handleWindowTitlebarDoubleClick(e) {
    const windowId = parseInt(e.currentTarget.dataset.windowId, 10);
    if (e.target.closest('.window-controls')) return;
    toggleMaximize(windowId);
}

export function updateDraggingWindow(e) {
    if (state.isDraggingWindow) {
        const win = state.windows.find(w => w.id === state.dragWindowId);
        if (win) {
            const deltaX = e.clientX - state.dragStartX;
            const deltaY = e.clientY - state.dragStartY;
            win.x = state.dragWindowStartX + deltaX;
            win.y = state.dragWindowStartY + deltaY;
            updateWindowElementPosition(win.id, win.x, win.y);
        }
    }
}
