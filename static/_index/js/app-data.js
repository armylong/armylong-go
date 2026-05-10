import { Auth } from '/static/_common/auth.js';
import { state, initAppMap } from './state.js';

export async function loadDesktopOs() {
    if (!Auth.isAuthenticated()) {
        initAppMap([]);
        state.desktopApps = [];
        state.dockApps = [];
        return;
    }

    try {
        const result = await Auth.fetchApi('/index', 'desktopOs');

        if (result.data) {
            const data = result.data;
            state.user = data.user;
            state.uid = data.user?.uid;
            initAppMap(data.apps || []);

            if (data.layout) {
                state.desktopApps = (data.layout.desktop_apps || []).map(app => ({
                    app_id: app.app_id,
                    app_name: app.app_name,
                    x: app.x,
                    y: app.y
                }));
                state.dockApps = (data.layout.dock_apps || []).map(app => ({
                    app_id: app.app_id,
                    app_name: app.app_name,
                    dock_index: app.dock_index
                }));
            }
        }
    } catch (e) {
        console.error('Failed to load desktop os:', e);
        initAppMap([]);
        state.desktopApps = [];
        state.dockApps = [];
    }
}

export async function saveDesktopApp(appId, x, y) {
    if (!state.uid || !appId) return;
    try {
        await Auth.fetchApi('/settings', 'setDesktopApp', {
            uid: state.uid,
            app_id: appId,
            x: x,
            y: y
        });
    } catch (e) {
        console.error('Failed to save desktop app:', e);
    }
}

export async function saveDockApp(appId, dockIndex) {
    if (!state.uid || !appId) return;
    try {
        await Auth.fetchApi('/settings', 'setDockApp', {
            uid: state.uid,
            app_id: appId,
            dock_index: dockIndex
        });
    } catch (e) {
        console.error('Failed to save dock app:', e);
    }
}

export async function reorderDockApps() {
    for (let i = 0; i < state.dockApps.length; i++) {
        state.dockApps[i].dock_index = i;
        await saveDockApp(state.dockApps[i].app_id, i);
    }
}

export async function handleUninstall(appId, appName) {
    if (!confirm(`确定要卸载应用"${appName}"吗？`)) {
        return false;
    }
    
    try {
        const result = await Auth.fetchApi('/long_store', 'uninstall', {
            app_id: appId
        });
        
        if (result.data && result.data.success) {
            return true;
        } else {
            alert(result.message || '卸载失败');
            return false;
        }
    } catch (e) {
        console.error('Uninstall failed:', e);
        alert('卸载失败: ' + e.message);
        return false;
    }
}
