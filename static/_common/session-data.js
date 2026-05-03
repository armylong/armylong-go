import { Auth } from '/static/_common/auth.js';

const STORAGE_KEY = 'session_data';

export const SessionData = {
    async fetch(keys) {
        if (!Auth.isAuthenticated()) {
            return {};
        }

        const cached = this._getCached();
        const missingKeys = keys.filter(key => !cached.hasOwnProperty(key));

        if (missingKeys.length === 0) {
            const result = {};
            keys.forEach(key => { result[key] = cached[key]; });
            return result;
        }

        try {
            const result = await Auth.fetchApi('/session_data', 'sessionData', { keys: missingKeys });
            const newData = result.data || {};

            const merged = { ...cached, ...newData };
            localStorage.setItem(STORAGE_KEY, JSON.stringify(merged));

            const finalResult = {};
            keys.forEach(key => { finalResult[key] = merged[key] || null; });
            return finalResult;
        } catch (e) {
            const result = {};
            keys.forEach(key => { result[key] = cached[key] || null; });
            return result;
        }
    },

    get(keys) {
        const cached = this._getCached();
        const result = {};
        keys.forEach(key => { result[key] = cached[key] || null; });
        return result;
    },

    clear() {
        localStorage.removeItem(STORAGE_KEY);
    },

    refresh(keys) {
        const cached = this._getCached();
        keys.forEach(key => { delete cached[key]; });
        localStorage.setItem(STORAGE_KEY, JSON.stringify(cached));
        return this.fetch(keys);
    },

    _getCached() {
        try {
            const raw = localStorage.getItem(STORAGE_KEY);
            return raw ? JSON.parse(raw) : {};
        } catch (e) {
            localStorage.removeItem(STORAGE_KEY);
            return {};
        }
    }
};
