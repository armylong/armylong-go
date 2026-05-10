import { state } from './state.js';
import { updateWindowElementPosition } from './window-element.js';
import { bringWindowToFront, toggleMaximize } from './window-actions.js';

let rafId = null;
let pendingMouseMoveEvent = null;
let dragOverlay = null;
let pendingDragWindowId = null;
let hasMoved = false;
let mouseDownTime = 0;
let mouseDownX = 0;
let mouseDownY = 0;
const DOUBLE_CLICK_THRESHOLD = 300;
const MOVE_THRESHOLD = 3;

function ensureDragOverlay() {
    if (!dragOverlay) {
        dragOverlay = document.createElement('div');
        dragOverlay.style.cssText = `
            position: fixed;
            top: 0;
            left: 0;
            right: 0;
            bottom: 0;
            z-index: 999999;
            user-select: none;
            -webkit-user-select: none;
        `;
    }
}

function applyFrame() {
    if (!pendingMouseMoveEvent || !state.isDraggingWindow) {
        rafId = null;
        return;
    }
    
    const e = pendingMouseMoveEvent;
    pendingMouseMoveEvent = null;
    
    const win = state.windows.find(w => w.id === state.dragWindowId);
    if (win) {
        if (win.isMaximized) {
            const windowEl = document.querySelector(`.app-window[data-window-id="${win.id}"]`);
            if (windowEl) {
                windowEl.classList.remove('maximized');
                windowEl.style.right = '';
                windowEl.style.bottom = '';
            }
            
            const screenWidth = window.innerWidth;
            const screenHeight = window.innerHeight;
            const maximizedWidth = screenWidth;
            const maximizedHeight = screenHeight - 25;
            
            win.isMaximized = false;
            win.x = Math.max(0, Math.min(e.clientX - maximizedWidth / 2, screenWidth - maximizedWidth));
            win.y = 25;
            win.width = maximizedWidth;
            win.height = maximizedHeight;
            
            windowEl.style.width = `${maximizedWidth}px`;
            windowEl.style.height = `${maximizedHeight}px`;
            
            state.dragStartX = e.clientX;
            state.dragStartY = e.clientY;
            state.dragWindowStartX = win.x;
            state.dragWindowStartY = win.y;
            updateWindowElementPosition(win.id, win.x, win.y);
        } else {
            const deltaX = e.clientX - state.dragStartX;
            const deltaY = e.clientY - state.dragStartY;
            win.x = state.dragWindowStartX + deltaX;
            win.y = state.dragWindowStartY + deltaY;
            updateWindowElementPosition(win.id, win.x, win.y);
        }
    }
    
    rafId = null;
    if (pendingMouseMoveEvent && state.isDraggingWindow) {
        rafId = requestAnimationFrame(applyFrame);
    }
}

export function handleWindowTitlebarMouseDown(e) {
    const windowId = parseInt(e.currentTarget.dataset.windowId, 10);
    const win = state.windows.find(w => w.id === windowId);
    
    if (!win) return;
    
    if (e.target.closest('.window-controls')) return;
    
    const now = Date.now();
    const isPotentialDoubleClick = 
        (now - mouseDownTime < DOUBLE_CLICK_THRESHOLD) &&
        (Math.abs(e.clientX - mouseDownX) < MOVE_THRESHOLD) &&
        (Math.abs(e.clientY - mouseDownY) < MOVE_THRESHOLD);
    
    mouseDownTime = now;
    mouseDownX = e.clientX;
    mouseDownY = e.clientY;
    
    if (isPotentialDoubleClick) {
        return;
    }
    
    pendingDragWindowId = windowId;
    hasMoved = false;
    
    bringWindowToFront(windowId);
}

export function handleWindowTitlebarDoubleClick(e) {
    const windowId = parseInt(e.currentTarget.dataset.windowId, 10);
    if (e.target.closest('.window-controls')) return;
    pendingDragWindowId = null;
    hasMoved = false;
    toggleMaximize(windowId);
}

export function updateDraggingWindow(e) {
    if (pendingDragWindowId !== null && !hasMoved) {
        hasMoved = true;
        const win = state.windows.find(w => w.id === pendingDragWindowId);
        if (win) {
            ensureDragOverlay();
            document.body.appendChild(dragOverlay);
            
            state.isDraggingWindow = true;
            state.dragWindowId = pendingDragWindowId;
            state.dragStartX = e.clientX;
            state.dragStartY = e.clientY;
            state.dragWindowStartX = win.x;
            state.dragWindowStartY = win.y;
        }
    }
    
    if (!state.isDraggingWindow) return;
    
    pendingMouseMoveEvent = e;
    
    if (rafId === null) {
        rafId = requestAnimationFrame(applyFrame);
    }
}

export function endWindowDrag() {
    pendingDragWindowId = null;
    hasMoved = false;
    
    if (rafId !== null) {
        cancelAnimationFrame(rafId);
        rafId = null;
    }
    pendingMouseMoveEvent = null;
    
    if (dragOverlay && dragOverlay.parentNode) {
        dragOverlay.parentNode.removeChild(dragOverlay);
    }
    
    state.isDraggingWindow = false;
    state.dragWindowId = null;
}
