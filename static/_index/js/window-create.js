import { state, APP_ID_MAP } from './state.js';
import { createWindowElement } from './window-element.js';
import { bindSingleWindowEvents } from './window-events.js';
import { bringWindowToFront, minimizeWindow, restoreWindow, closeWindow } from './window-actions.js';
import { renderDock } from './render-helper.js';

export function openAppWindow(appId, app) {
    const existingWindows = state.windows.filter(w => w.appId === appId);
    
    if (existingWindows.length > 0) {
        const visibleWindow = existingWindows.find(w => !w.isMinimized);
        const minimizedWindow = existingWindows.find(w => w.isMinimized);
        
        if (visibleWindow) {
            bringWindowToFront(visibleWindow.id);
            return;
        } else if (minimizedWindow) {
            restoreWindow(minimizedWindow.id);
            return;
        }
    }
    
    const windowId = Date.now();
    const screenWidth = window.innerWidth;
    const screenHeight = window.innerHeight;
    const windowWidth = Math.min(900, screenWidth - 100);
    const windowHeight = Math.min(600, screenHeight - 150);
    const windowX = (screenWidth - windowWidth) / 2;
    const windowY = (screenHeight - windowHeight) / 2 - 25;
    
    const newWindow = {
        id: windowId,
        appId: appId,
        appName: app.app_name,
        appIcon: app.icon,
        url: app.url,
        x: windowX,
        y: windowY,
        width: windowWidth,
        height: windowHeight,
        isMinimized: false,
        isMaximized: false,
        prevX: windowX,
        prevY: windowY,
        prevWidth: windowWidth,
        prevHeight: windowHeight,
        zIndex: ++state.windowZIndex
    };
    
    state.windows.push(newWindow);
    state.activeWindowId = windowId;
    
    const isFixedApp = state.dockApps.some(dockApp => dockApp.app_id === appId);
    if (!isFixedApp) {
        const existingActiveApp = state.activeApps.find(a => a.appId === appId);
        if (!existingActiveApp) {
            state.activeApps.push({
                appId: appId,
                appName: app.app_name,
                appIcon: app.icon,
                windowId: windowId
            });
        }
    }
    
    const windowEl = createWindowElement(newWindow);
    bindSingleWindowEvents(windowEl, windowId);
    
    const container = document.getElementById('windowsContainer');
    if (container) {
        container.appendChild(windowEl);
    }
    
    if (renderDock) {
        renderDock();
    }
    bringWindowToFront(windowId);
}
