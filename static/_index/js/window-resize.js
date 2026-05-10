import { state } from './state.js';
import { updateWindowElementPosition, updateWindowElementSize } from './window-element.js';

export function handleWindowResizeStart(e) {
    const direction = e.currentTarget.dataset.direction;
    const windowId = parseInt(e.currentTarget.dataset.windowId, 10);
    const win = state.windows.find(w => w.id === windowId);
    
    if (!win || win.isMaximized) return;
    
    state.isResizingWindow = true;
    state.resizeWindowId = windowId;
    state.resizeDirection = direction;
    state.resizeStartX = e.clientX;
    state.resizeStartY = e.clientY;
    state.resizeWindowStartX = win.x;
    state.resizeWindowStartY = win.y;
    state.resizeWindowStartWidth = win.width;
    state.resizeWindowStartHeight = win.height;
    
    e.preventDefault();
    e.stopPropagation();
}

export function updateResizingWindow(e) {
    if (state.isResizingWindow) {
        const win = state.windows.find(w => w.id === state.resizeWindowId);
        if (win) {
            const deltaX = e.clientX - state.resizeStartX;
            const deltaY = e.clientY - state.resizeStartY;
            const minWidth = 300;
            const minHeight = 200;
            
            switch (state.resizeDirection) {
                case 'e':
                    win.width = Math.max(minWidth, state.resizeWindowStartWidth + deltaX);
                    break;
                case 'se':
                    win.width = Math.max(minWidth, state.resizeWindowStartWidth + deltaX);
                    win.height = Math.max(minHeight, state.resizeWindowStartHeight + deltaY);
                    break;
                case 's':
                    win.height = Math.max(minHeight, state.resizeWindowStartHeight + deltaY);
                    break;
                case 'sw':
                    win.width = Math.max(minWidth, state.resizeWindowStartWidth - deltaX);
                    win.height = Math.max(minHeight, state.resizeWindowStartHeight + deltaY);
                    if (win.width > minWidth) {
                        win.x = state.resizeWindowStartX + deltaX;
                    }
                    break;
                case 'w':
                    win.width = Math.max(minWidth, state.resizeWindowStartWidth - deltaX);
                    if (win.width > minWidth) {
                        win.x = state.resizeWindowStartX + deltaX;
                    }
                    break;
                case 'nw':
                    win.width = Math.max(minWidth, state.resizeWindowStartWidth - deltaX);
                    win.height = Math.max(minHeight, state.resizeWindowStartHeight - deltaY);
                    if (win.width > minWidth) {
                        win.x = state.resizeWindowStartX + deltaX;
                    }
                    if (win.height > minHeight) {
                        win.y = state.resizeWindowStartY + deltaY;
                    }
                    break;
                case 'n':
                    win.height = Math.max(minHeight, state.resizeWindowStartHeight - deltaY);
                    if (win.height > minHeight) {
                        win.y = state.resizeWindowStartY + deltaY;
                    }
                    break;
                case 'ne':
                    win.width = Math.max(minWidth, state.resizeWindowStartWidth + deltaX);
                    win.height = Math.max(minHeight, state.resizeWindowStartHeight - deltaY);
                    if (win.height > minHeight) {
                        win.y = state.resizeWindowStartY + deltaY;
                    }
                    break;
            }
            
            updateWindowElementPosition(win.id, win.x, win.y);
            updateWindowElementSize(win.id, win.width, win.height);
        }
    }
}
