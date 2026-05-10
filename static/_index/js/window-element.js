import { getWindowsContainer } from './window-container.js';

export function createWindowElement(win) {
    const container = getWindowsContainer();
    
    const windowEl = document.createElement('div');
    windowEl.className = 'app-window active';
    windowEl.dataset.windowId = win.id;
    windowEl.style.cssText = `
        position: fixed;
        left: ${win.x}px;
        top: ${win.y}px;
        width: ${win.width}px;
        height: ${win.height}px;
        z-index: ${win.zIndex};
    `;
    
    windowEl.innerHTML = `
        <div class="window-titlebar" data-window-id="${win.id}">
            <div class="window-controls">
                <button class="window-btn window-btn-close" data-action="close" data-window-id="${win.id}" title="关闭"></button>
                <button class="window-btn window-btn-minimize" data-action="minimize" data-window-id="${win.id}" title="最小化"></button>
                <button class="window-btn window-btn-fullscreen" data-action="fullscreen" data-window-id="${win.id}" title="全屏"></button>
            </div>
            <div class="window-title">${win.appIcon} ${win.appName}</div>
        </div>
        <div class="window-content">
            <iframe src="${win.url}" frameborder="0" sandbox="allow-same-origin allow-scripts allow-forms allow-popups"></iframe>
        </div>
        <div class="window-click-capture" data-window-id="${win.id}"></div>
        <div class="window-resize-handle resize-nw" data-direction="nw" data-window-id="${win.id}"></div>
        <div class="window-resize-handle resize-n" data-direction="n" data-window-id="${win.id}"></div>
        <div class="window-resize-handle resize-ne" data-direction="ne" data-window-id="${win.id}"></div>
        <div class="window-resize-handle resize-e" data-direction="e" data-window-id="${win.id}"></div>
        <div class="window-resize-handle resize-se" data-direction="se" data-window-id="${win.id}"></div>
        <div class="window-resize-handle resize-s" data-direction="s" data-window-id="${win.id}"></div>
        <div class="window-resize-handle resize-sw" data-direction="sw" data-window-id="${win.id}"></div>
        <div class="window-resize-handle resize-w" data-direction="w" data-window-id="${win.id}"></div>
    `;
    
    return windowEl;
}

export function updateWindowElementPosition(windowId, x, y) {
    const windowEl = document.querySelector(`.app-window[data-window-id="${windowId}"]`);
    if (windowEl) {
        windowEl.style.left = `${x}px`;
        windowEl.style.top = `${y}px`;
    }
}

export function updateWindowElementSize(windowId, width, height) {
    const windowEl = document.querySelector(`.app-window[data-window-id="${windowId}"]`);
    if (windowEl) {
        windowEl.style.width = `${width}px`;
        windowEl.style.height = `${height}px`;
    }
}

export function updateWindowElementZIndex(windowId, zIndex) {
    const windowEl = document.querySelector(`.app-window[data-window-id="${windowId}"]`);
    if (windowEl) {
        windowEl.style.zIndex = zIndex;
    }
}

export function removeWindowElement(windowId) {
    const windowEl = document.querySelector(`.app-window[data-window-id="${windowId}"]`);
    if (windowEl) {
        windowEl.remove();
    }
}

export function getWindowElement(windowId) {
    return document.querySelector(`.app-window[data-window-id="${windowId}"]`);
}
