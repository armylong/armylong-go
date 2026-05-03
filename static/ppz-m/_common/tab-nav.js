import { requireLogin } from '/static/_common/login-modal.js';

const TABS = [
    { id: 'ride', icon: '🚗', label: '拼车', href: '/static/ppz-m/' },
    { id: 'profile', icon: '👤', label: '我的', href: '/static/ppz-m/profile/', needAuth: true }
];

export function renderTabNav(activeTab) {
    const nav = document.getElementById('tabNav');
    if (!nav) return;

    nav.innerHTML = TABS.map(function(tab) {
        const cls = tab.id === activeTab ? 'tab-item active' : 'tab-item';
        return '<a class="' + cls + '" data-tab="' + tab.id + '" href="' + tab.href + '">' +
            '<span class="tab-icon">' + tab.icon + '</span>' +
            '<span class="tab-label">' + tab.label + '</span>' +
        '</a>';
    }).join('');

    nav.querySelectorAll('.tab-item').forEach(function(item) {
        item.addEventListener('click', function(e) {
            var tabId = item.getAttribute('data-tab');
            var tab = TABS.find(function(t) { return t.id === tabId; });
            if (tab && tab.needAuth) {
                e.preventDefault();
                requireLogin(function() {
                    window.location.href = tab.href;
                });
            }
        });
    });
}
