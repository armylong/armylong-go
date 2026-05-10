import { handleDragStart, handleDragOver, handleDrop, handleDragEnd } from './drag-manager.js';
import { handleDoubleClick, handleContextMenu, handleGlobalClick } from './menu-events.js';

export function bindGlobalEvents() {
    document.addEventListener('click', handleGlobalClick);
    document.addEventListener('contextmenu', handleContextMenu);
    document.addEventListener('dblclick', handleDoubleClick);
    document.addEventListener('dragstart', handleDragStart);
    document.addEventListener('dragover', handleDragOver);
    document.addEventListener('drop', handleDrop);
    document.addEventListener('dragend', handleDragEnd);
}
