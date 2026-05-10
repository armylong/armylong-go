import { state } from './state.js';
import { loadDesktopOs } from './app-data.js';
import { render, closeAboutModal, closeLoginModal, switchLoginTab } from './render.js';
import { bindEvents } from './events.js';
import { bindGlobalEvents } from './global-events.js';
import { startClock, loadDockPosition } from './utils.js';
import { handleLoginSubmit } from './auth-module.js';

async function init() {
    state.dockPosition = loadDockPosition();
    bindGlobalEvents();
    await loadDesktopOs();
    render();
    bindEvents();
    startClock();
}

window.closeAboutModal = closeAboutModal;
window.closeLoginModal = closeLoginModal;
window.handleLoginSubmit = handleLoginSubmit;
window.switchLoginTab = switchLoginTab;

init();
