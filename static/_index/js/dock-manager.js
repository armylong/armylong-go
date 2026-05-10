import { state } from './state.js';
import { saveDockPosition } from './utils.js';
import { updateDockPosition } from './render.js';

export function handleDockDragStart(e) {
    state.isDraggingDock = true;
    state.dockDragStartX = e.clientX;
    state.dockDragStartY = e.clientY;
    e.preventDefault();
    e.stopPropagation();
}

export function handleDockDrag(e) {
    if (!state.isDraggingDock) return;
    
    const screenWidth = window.innerWidth;
    const screenHeight = window.innerHeight;
    const mouseX = e.clientX;
    const mouseY = e.clientY;
    
    const edgeThreshold = 60;
    let newPosition = state.dockPosition;
    
    if (mouseY < edgeThreshold) {
        newPosition = 'top';
    } else if (mouseY > screenHeight - edgeThreshold) {
        newPosition = 'bottom';
    } else if (mouseX < edgeThreshold) {
        newPosition = 'left';
    } else if (mouseX > screenWidth - edgeThreshold) {
        newPosition = 'right';
    }
    
    if (newPosition !== state.dockPosition) {
        state.dockPosition = newPosition;
        updateDockPosition();
    }
}

export function handleDockDragEnd(e) {
    if (state.isDraggingDock) {
        state.isDraggingDock = false;
        saveDockPosition(state.dockPosition);
    }
}
