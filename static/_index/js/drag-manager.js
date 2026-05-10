import { state } from './state.js';
import { saveDesktopApp, saveDockApp, reorderDockApps } from './app-data.js';
import { renderDesktop, renderDock } from './render.js';

export function isMouseOverDock(clientX, clientY) {
    const dock = document.getElementById('dock');
    if (!dock) return false;
    
    const dockRect = dock.getBoundingClientRect();
    return clientX >= dockRect.left && clientX <= dockRect.right &&
           clientY >= dockRect.top && clientY <= dockRect.bottom;
}

export function handleDragStart(e) {
    const desktopIcon = e.target.closest('.desktop-icon');
    const dockIcon = e.target.closest('.dock-icon');
    if (desktopIcon) {
        desktopIcon.classList.add('dragging');
        state.dragData = {
            type: 'desktop',
            app_id: parseInt(desktopIcon.dataset.appId, 10),
            app_name: desktopIcon.dataset.appName,
            index: parseInt(desktopIcon.dataset.index, 10)
        };
        e.dataTransfer.effectAllowed = 'move';
    } else if (dockIcon) {
        dockIcon.classList.add('dragging');
        state.dragData = {
            type: 'dock',
            app_id: parseInt(dockIcon.dataset.appId, 10),
            app_name: dockIcon.dataset.appName,
            index: parseInt(dockIcon.dataset.index, 10)
        };
        e.dataTransfer.effectAllowed = 'move';
    }
}

export function handleDragOver(e) {
    e.preventDefault();
    const dockDropZone = document.getElementById('dockDropZone');
    
    if (isMouseOverDock(e.clientX, e.clientY)) {
        dockDropZone.classList.add('active');
        
        if (state.dragData && state.dragData.type === 'dock') {
            updateDragIndicator(e.clientX, e.clientY);
        }
    } else {
        dockDropZone.classList.remove('active');
        clearDragIndicator();
    }
}

export function updateDragIndicator(clientX, clientY) {
    clearDragIndicator();
    
    const dockIconsContainer = document.getElementById('dockIconsContainer');
    if (!dockIconsContainer) return;
    
    const icons = dockIconsContainer.querySelectorAll('.dock-icon[data-is-fixed="true"]');
    if (icons.length === 0) return;
    
    let insertIndex = icons.length;
    
    for (let i = 0; i < icons.length; i++) {
        const iconRect = icons[i].getBoundingClientRect();
        const isHorizontal = state.dockPosition === 'bottom' || state.dockPosition === 'top';
        
        if (isHorizontal) {
            const iconCenterX = iconRect.left + iconRect.width / 2;
            if (clientX < iconCenterX) {
                insertIndex = i;
                break;
            }
        } else {
            const iconCenterY = iconRect.top + iconRect.height / 2;
            if (clientY < iconCenterY) {
                insertIndex = i;
                break;
            }
        }
    }
    
    state.dragData.targetIndex = insertIndex;
    
    const indicator = document.createElement('div');
    indicator.className = 'dock-drag-indicator';
    indicator.id = 'dockDragIndicator';
    
    if (insertIndex < icons.length) {
        const targetIcon = icons[insertIndex];
        const targetRect = targetIcon.getBoundingClientRect();
        const isHorizontal = state.dockPosition === 'bottom' || state.dockPosition === 'top';
        
        if (isHorizontal) {
            indicator.style.left = `${targetRect.left}px`;
            indicator.style.top = `${targetRect.top}px`;
            indicator.style.height = `${targetRect.height}px`;
        } else {
            indicator.style.left = `${targetRect.left}px`;
            indicator.style.top = `${targetRect.top}px`;
            indicator.style.width = `${targetRect.width}px`;
        }
    } else if (icons.length > 0) {
        const lastIcon = icons[icons.length - 1];
        const lastRect = lastIcon.getBoundingClientRect();
        const isHorizontal = state.dockPosition === 'bottom' || state.dockPosition === 'top';
        
        if (isHorizontal) {
            indicator.style.left = `${lastRect.right}px`;
            indicator.style.top = `${lastRect.top}px`;
            indicator.style.height = `${lastRect.height}px`;
        } else {
            indicator.style.left = `${lastRect.left}px`;
            indicator.style.top = `${lastRect.bottom}px`;
            indicator.style.width = `${lastRect.width}px`;
        }
    }
    
    document.body.appendChild(indicator);
}

export function clearDragIndicator() {
    const indicator = document.getElementById('dockDragIndicator');
    if (indicator) {
        indicator.remove();
    }
}

export async function handleDrop(e) {
    e.preventDefault();
    if (!state.dragData) return;

    const dockDropZone = document.getElementById('dockDropZone');
    dockDropZone.classList.remove('active');
    clearDragIndicator();

    const isDroppingToDock = isMouseOverDock(e.clientX, e.clientY);
    const desktop = document.getElementById('desktop');
    const desktopRect = desktop.getBoundingClientRect();

    if (state.dragData.type === 'desktop' && isDroppingToDock) {
        const appData = state.desktopApps[state.dragData.index];
        state.desktopApps.splice(state.dragData.index, 1);
        const newDockIndex = state.dockApps.length;
        state.dockApps.push({
            app_id: appData.app_id,
            app_name: appData.app_name,
            dock_index: newDockIndex
        });
        await saveDockApp(appData.app_id, newDockIndex);
        renderDesktop();
        renderDock();
    } else if (state.dragData.type === 'dock' && !isDroppingToDock) {
        const appData = state.dockApps[state.dragData.index];
        state.dockApps.splice(state.dragData.index, 1);
        const newX = Math.round(((e.clientX - desktopRect.left) / desktopRect.width) * 100);
        const newY = Math.round(((e.clientY - desktopRect.top - 25) / (desktopRect.height - 80)) * 100);
        state.desktopApps.push({
            app_id: appData.app_id,
            app_name: appData.app_name,
            x: newX,
            y: newY
        });
        await saveDesktopApp(appData.app_id, newX, newY);
        
        await reorderDockApps();
        
        renderDesktop();
        renderDock();
    } else if (state.dragData.type === 'desktop' && !isDroppingToDock) {
        const appData = state.desktopApps[state.dragData.index];
        const newX = Math.round(((e.clientX - desktopRect.left) / desktopRect.width) * 100);
        const newY = Math.round(((e.clientY - desktopRect.top - 25) / (desktopRect.height - 80)) * 100);
        appData.x = newX;
        appData.y = newY;
        await saveDesktopApp(appData.app_id, newX, newY);
        renderDesktop();
    } else if (state.dragData.type === 'dock' && isDroppingToDock) {
        const fromIndex = state.dragData.index;
        const toIndex = state.dragData.targetIndex !== undefined ? state.dragData.targetIndex : fromIndex;
        
        if (fromIndex !== toIndex) {
            const appData = state.dockApps[fromIndex];
            
            state.dockApps.splice(fromIndex, 1);
            
            const adjustedToIndex = toIndex > fromIndex ? toIndex - 1 : toIndex;
            state.dockApps.splice(adjustedToIndex, 0, appData);
            
            await reorderDockApps();
            
            renderDock();
        }
    }
}

export function handleDragEnd(e) {
    document.querySelectorAll('.desktop-icon.dragging, .dock-icon.dragging').forEach(el => {
        el.classList.remove('dragging');
    });
    document.getElementById('dockDropZone').classList.remove('active');
    state.dragData = null;
}
