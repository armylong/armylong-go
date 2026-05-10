export function startClock() {
    function updateClock() {
        const now = new Date();
        const weekdays = ['周日', '周一', '周二', '周三', '周四', '周五', '周六'];
        const datetimeEl = document.getElementById('datetime');
        if (datetimeEl) {
            datetimeEl.textContent = `${now.getMonth() + 1}月${now.getDate()}日 ${weekdays[now.getDay()]} ${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}`;
        }
    }
    updateClock();
    setInterval(updateClock, 1000);
}

export function saveDockPosition(position) {
    try {
        localStorage.setItem('soloCoder_dockPosition', position);
    } catch (e) {
        console.error('Failed to save dock position:', e);
    }
}

export function loadDockPosition() {
    try {
        const savedPosition = localStorage.getItem('soloCoder_dockPosition');
        if (savedPosition && ['bottom', 'top', 'left', 'right'].includes(savedPosition)) {
            return savedPosition;
        }
    } catch (e) {
        console.error('Failed to load dock position:', e);
    }
    return 'bottom';
}
