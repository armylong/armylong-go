import { renderTabNav } from '/static/common/tab-nav.js';

function initPage() {
    renderTabNav('ride');
}

document.addEventListener('DOMContentLoaded', initPage);
