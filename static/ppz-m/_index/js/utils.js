export let currentUser = null;
export let isCertifiedDriver = false;

export function setCurrentUser(user) {
    currentUser = user;
}

export function setIsCertifiedDriver(val) {
    isCertifiedDriver = val;
}

export function getReviewStatusConfig(status) {
    const configs = {
        1: { text: '审核中', class: 'status-pending' },
        2: { text: '审核通过', class: 'status-approved' },
        3: { text: '审核拒绝', class: 'status-rejected' }
    };
    return configs[status] || { text: '未知', class: '' };
}

export function getUrlParam(name) {
    const urlParams = new URLSearchParams(window.location.search);
    return urlParams.get(name);
}
