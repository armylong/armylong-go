export function getWindowsContainer() {
    let container = document.getElementById('windowsContainer');
    if (!container) {
        container = document.createElement('div');
        container.id = 'windowsContainer';
        document.body.appendChild(container);
    }
    return container;
}
