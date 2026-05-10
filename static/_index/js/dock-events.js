import { state, APP_ID_MAP } from './state.js';
import { openAppWindow, minimizeWindow, restoreWindow, bringWindowToFront } from './window-manager.js';

export function bindDockIconEvents() {
    document.querySelectorAll('.dock-icon').forEach(icon => {
        icon.addEventListener('click', handleDockIconClick);
    });
}

export function handleDockIconClick(e) {
    const dockIcon = e.currentTarget;
    const appId = parseInt(dockIcon.dataset.appId, 10);
    const app = APP_ID_MAP[appId];
    
    if (!app) return;
    
    const openWindows = state.windows.filter(w => w.appId === appId);
    
    if (openWindows.length === 0) {
        openAppWindow(appId, app);
    } else {
        const visibleWindow = openWindows.find(w => !w.isMinimized);
        const minimizedWindow = openWindows.find(w => w.isMinimized);
        
        if (visibleWindow) {
            if (state.activeWindowId === visibleWindow.id) {
                minimizeWindow(visibleWindow.id);
            } else {
                bringWindowToFront(visibleWindow.id);
            }
        } else if (minimizedWindow) {
            restoreWindow(minimizedWindow.id);
        }
    }
}
