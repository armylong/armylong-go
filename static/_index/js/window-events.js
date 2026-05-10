import { handleWindowTitlebarMouseDown, handleWindowTitlebarDoubleClick } from './window-drag.js';
import { handleWindowButtonClick, bringWindowToFront } from './window-actions.js';
import { handleWindowResizeStart } from './window-resize.js';

export function bindSingleWindowEvents(windowEl, windowId) {
    const titlebar = windowEl.querySelector('.window-titlebar');
    if (titlebar) {
        titlebar.addEventListener('mousedown', handleWindowTitlebarMouseDown);
        titlebar.addEventListener('dblclick', handleWindowTitlebarDoubleClick);
    }
    
    windowEl.querySelectorAll('.window-btn').forEach(btn => {
        btn.addEventListener('click', handleWindowButtonClick);
    });
    
    windowEl.querySelectorAll('.window-resize-handle').forEach(handle => {
        handle.addEventListener('mousedown', handleWindowResizeStart);
    });
    
    const clickCapture = windowEl.querySelector('.window-click-capture');
    if (clickCapture) {
        clickCapture.addEventListener('mousedown', (e) => {
            e.preventDefault();
            e.stopPropagation();
            bringWindowToFront(windowId);
        });
    }
    
    windowEl.addEventListener('mousedown', (e) => {
        if (e.target.closest('.window-controls') || e.target.closest('.window-resize-handle')) return;
        if (e.target.classList.contains('window-click-capture')) return;
        bringWindowToFront(windowId);
    });
}
