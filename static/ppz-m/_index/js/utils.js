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

export function escapeHtml(text) {
    if (text === null || text === undefined) {
        return '';
    }
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

export const CAR_PLATE_PROVINCES = [
    { code: '京', name: '北京' },
    { code: '津', name: '天津' },
    { code: '沪', name: '上海' },
    { code: '渝', name: '重庆' },
    { code: '冀', name: '河北' },
    { code: '豫', name: '河南' },
    { code: '云', name: '云南' },
    { code: '辽', name: '辽宁' },
    { code: '黑', name: '黑龙江' },
    { code: '湘', name: '湖南' },
    { code: '皖', name: '安徽' },
    { code: '鲁', name: '山东' },
    { code: '新', name: '新疆' },
    { code: '苏', name: '江苏' },
    { code: '浙', name: '浙江' },
    { code: '赣', name: '江西' },
    { code: '鄂', name: '湖北' },
    { code: '桂', name: '广西' },
    { code: '甘', name: '甘肃' },
    { code: '晋', name: '山西' },
    { code: '蒙', name: '内蒙古' },
    { code: '陕', name: '陕西' },
    { code: '吉', name: '吉林' },
    { code: '闽', name: '福建' },
    { code: '贵', name: '贵州' },
    { code: '粤', name: '广东' },
    { code: '青', name: '青海' },
    { code: '藏', name: '西藏' },
    { code: '川', name: '四川' },
    { code: '宁', name: '宁夏' },
    { code: '琼', name: '海南' }
];

export const CAR_PLATE_CITIES = [
    'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'J', 'K', 'L', 'M',
    'N', 'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z'
];

export const CAR_COLORS = [
    '白色', '黑色', '银色', '灰色', '红色', '蓝色',
    '绿色', '黄色', '橙色', '棕色', '紫色', '粉色',
    '金色', '其他'
];

export const CAR_PLATE_TYPES = [
    { value: 'blue', label: '普通蓝牌 (7位)', length: 5 },
    { value: 'green', label: '新能源绿牌 (8位)', length: 6 }
];

export function getCarStatusConfig(status) {
    const configs = {
        0: { text: '待审核', class: 'status-pending' },
        1: { text: '已认证', class: 'status-approved' },
        2: { text: '已拒绝', class: 'status-rejected' }
    };
    return configs[status] || { text: '未知', class: '' };
}
