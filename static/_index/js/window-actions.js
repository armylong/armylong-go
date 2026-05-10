import { state } from './state.js';
import { removeWindowElement, getWindowElement, updateWindowElementZIndex, updateWindowElementPosition, updateWindowElementSize } from './window-element.js';
import { toggleFullscreen } from './window-fullscreen.js';
import { renderDock } from './render-helper.js';

export function bringWindowToFront(windowId) {
    const win = state.windows.find(w => w.id === windowId);
    if (!win) return;
    
    state.activeWindowId = windowId;
    win.zIndex = ++state.windowZIndex;
    
    const windowEl = getWindowElement(windowId);
    if (windowEl) {
        document.querySelectorAll('.app-window').forEach(el => {
            el.classList.remove('active');
            const capture = el.querySelector('.window-click-capture');
            if (capture) {
                capture.style.display = 'block';
            }
        });
        windowEl.classList.add('active');
        updateWindowElementZIndex(windowId, win.zIndex);
        
        const activeCapture = windowEl.querySelector('.window-click-capture');
        if (activeCapture) {
            activeCapture.style.display = 'none';
        }
    }
}

export function closeWindow(windowId) {
    const winIndex = state.windows.findIndex(w => w.id === windowId);
    if (winIndex === -1) return;
    
    const win = state.windows[winIndex];
    const appId = win.appId;
    
    removeWindowElement(windowId);
    
    state.windows.splice(winIndex, 1);
    
    const otherWindowsWithSameApp = state.windows.filter(w => w.appId === appId);
    if (otherWindowsWithSameApp.length === 0) {
        const activeAppIndex = state.activeApps.findIndex(a => a.appId === appId);
        if (activeAppIndex !== -1) {
            state.activeApps.splice(activeAppIndex, 1);
        }
    }
    
    if (state.activeWindowId === windowId) {
        const remainingWindows = state.windows.filter(w => !w.isMinimized);
        if (remainingWindows.length > 0) {
            state.activeWindowId = remainingWindows[remainingWindows.length - 1].id;
            bringWindowToFront(state.activeWindowId);
        } else {
            state.activeWindowId = null;
        }
    }
    
    if (renderDock) {
        renderDock();
    }
}

export function minimizeWindow(windowId) {
    const win = state.windows.find(w => w.id === windowId);
    if (!win) return;
    
    win.isMinimized = true;
    
    const windowEl = getWindowElement(windowId);
    if (windowEl) {
        windowEl.classList.add('minimized');
    }
    
    if (state.activeWindowId === windowId) {
        const remainingWindows = state.windows.filter(w => !w.isMinimized);
        if (remainingWindows.length > 0) {
            state.activeWindowId = remainingWindows[remainingWindows.length - 1].id;
            bringWindowToFront(state.activeWindowId);
        } else {
            state.activeWindowId = null;
        }
    }
    
    if (renderDock) {
        renderDock();
    }
}

export function restoreWindow(windowId) {
    const win = state.windows.find(w => w.id === windowId);
    if (!win) return;
    
    win.isMinimized = false;
    state.activeWindowId = windowId;
    win.zIndex = ++state.windowZIndex;
    
    const windowEl = getWindowElement(windowId);
    if (windowEl) {
        windowEl.classList.remove('minimized');
    }
    
    if (renderDock) {
        renderDock();
    }
    bringWindowToFront(windowId);
}

export function toggleMaximize(windowId) {
    const win = state.windows.find(w => w.id === windowId);
    if (!win) return;
    
    const windowEl = getWindowElement(windowId);
    if (!windowEl) return;
    
    if (win.isMaximized) {
        win.isMaximized = false;
        win.x = win.prevX;
        win.y = win.prevY;
        win.width = win.prevWidth;
        win.height = win.prevHeight;
        
        windowEl.classList.remove('maximized');
        updateWindowElementPosition(windowId, win.x, win.y);
        updateWindowElementSize(windowId, win.width, win.height);
        windowEl.style.right = '';
        windowEl.style.bottom = '';
    } else {
        win.prevX = win.x;
        win.prevY = win.y;
        win.prevWidth = win.width;
        win.prevHeight = win.height;
        win.isMaximized = true;
        
        windowEl.classList.add('maximized');
        windowEl.style.left = '0';
        windowEl.style.top = '25px';
        windowEl.style.right = '0';
        windowEl.style.bottom = '0';
        windowEl.style.width = 'auto';
        windowEl.style.height = 'auto';
    }
    
    bringWindowToFront(windowId);
}

export function handleWindowButtonClick(e) {
    e.stopPropagation();
    const action = e.currentTarget.dataset.action;
    const windowId = parseInt(e.currentTarget.dataset.windowId, 10);
    
    switch (action) {
        case 'close':
            closeWindow(windowId);
            break;
        case 'minimize':
            minimizeWindow(windowId);
            break;
        case 'fullscreen':
            toggleFullscreen(windowId);
            break;
    }
}
