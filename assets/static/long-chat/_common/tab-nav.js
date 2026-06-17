import { Auth } from '/static/_common/auth.js';
import { requireLogin } from '/static/_common/login-modal.js';

// 底部Tab导航配置
const ALL_TABS = [
    { id: 'chats', icon: '💬', label: '聊天', href: '/static/long-chat/' },
    { id: 'contacts', icon: '👤', label: '通讯录', href: '/static/long-chat/contacts/', needAuth: true }
];

// 渲染底部Tab导航
export function renderTabNav(activeTab) {
    const nav = document.getElementById('tabNav');
    if (!nav) return;

    nav.innerHTML = ALL_TABS.map(function(tab) {
        const cls = tab.id === activeTab ? 'tab-item active' : 'tab-item';
        return '<a class="' + cls + '" data-tab="' + tab.id + '" href="' + tab.href + '">' +
            '<span class="tab-icon">' + tab.icon + '</span>' +
            '<span class="tab-label">' + tab.label + '</span>' +
        '</a>';
    }).join('');

    nav.querySelectorAll('.tab-item').forEach(function(item) {
        item.addEventListener('click', function(e) {
            var tabId = item.getAttribute('data-tab');
            var tab = ALL_TABS.find(function(t) { return t.id === tabId; });
            if (tab && tab.needAuth) {
                e.preventDefault();
                requireLogin(function() {
                    window.location.href = tab.href;
                });
            }
        });
    });
}
