import { Auth } from '/static/_common/auth.js';
import { SessionData } from '/static/_common/session-data.js';
import { showLoading, hideLoading, showToast } from '/static/_common/ui.js';
import { renderTabNav, checkIsDriver } from '/static/ppz-m/_common/tab-nav.js';
import { parseGaodeData } from '/static/ppz-m/_index/js/gaode-map.js';

let addresses = [];
let startAddress = null;
let destAddress = null;
let currentActiveInput = null;
let pendingMapPickerType = null;

const MY_LOCATION_DATA = {
    type: 'my-location',
    displayName: '我的位置',
    displayAddress: '使用当前GPS定位',
    gaodeData: null
};

async function initPage() {
    renderTabNav('ride', false);

    try {
        const data = await SessionData.fetch(['ppz_user']);
        const isDriver = checkIsDriver(data.ppz_user);
        renderTabNav('ride', isDriver);

        if (isDriver) {
            hideOrderForm();
        } else {
            showOrderForm();
            initAddressInputs();
            initEventListeners();
            window.addEventListener('message', handleMapPickerMessage);

            if (Auth.isAuthenticated()) {
                await loadAddressList();
            }

            updateNextButton();
        }
    } catch (e) {
        console.error('获取用户数据失败:', e);
        showOrderForm();
        initAddressInputs();
        initEventListeners();
        window.addEventListener('message', handleMapPickerMessage);

        if (Auth.isAuthenticated()) {
            await loadAddressList();
        }

        updateNextButton();
    }
}

function showOrderForm() {
    const orderCard = document.getElementById('orderCard');
    if (orderCard) {
        orderCard.style.display = 'block';
    }
}

function hideOrderForm() {
    const orderCard = document.getElementById('orderCard');
    if (orderCard) {
        orderCard.style.display = 'none';
    }
}

function initAddressInputs() {
    const startInput = document.getElementById('startAddressInput');
    const destInput = document.getElementById('destAddressInput');

    startAddress = MY_LOCATION_DATA;
    startInput.value = '我的位置';
}

async function loadAddressList() {
    if (!Auth.isAuthenticated()) {
        return;
    }

    try {
        const result = await Auth.fetchApi('/ppz/ppz_map', 'addressList', {});
        const data = result.data;
        if (data) {
            addresses = data.list || [];
            renderAddressDropdowns();
            bindDropdownEvents('start');
            bindDropdownEvents('dest');
        }
    } catch (error) {
        console.error('获取地址列表失败:', error);
    }
}

function renderAddressDropdowns() {
    const startList = document.getElementById('startAddressList');
    const destList = document.getElementById('destAddressList');

    const listHtml = addresses.length > 0
        ? addresses.map(function(addr) {
            const gaodeData = parseGaodeData(addr.gaode_data);
            const displayName = addr.remark || gaodeData.name || gaodeData.address || '未命名地址';
            const displayAddress = gaodeData.address || '';

            return '<div class="address-dropdown-item" data-address-id="' + addr.address_id + '">' +
                '<span class="address-dropdown-icon">🏠</span>' +
                '<div class="address-dropdown-content">' +
                    '<div class="address-dropdown-name">' + displayName + '</div>' +
                    '<div class="address-dropdown-detail">' + displayAddress + '</div>' +
                '</div>' +
            '</div>';
        }).join('')
        : '<div class="empty-addresses">' +
            '<div class="empty-icon">📍</div>' +
            '<p class="empty-text">暂无常用地址</p>' +
        '</div>';

    startList.innerHTML = listHtml;
    destList.innerHTML = listHtml;
}

function initEventListeners() {
    const startInput = document.getElementById('startAddressInput');
    const destInput = document.getElementById('destAddressInput');
    const btnNext = document.getElementById('btnNext');

    startInput.addEventListener('click', function(e) {
        handleInputClick('start');
    });

    destInput.addEventListener('click', function(e) {
        handleInputClick('dest');
    });

    btnNext.addEventListener('click', handleNextClick);

    document.addEventListener('click', function(e) {
        if (currentActiveInput) {
            const wrapper = document.getElementById(currentActiveInput + 'AddressWrapper');
            if (wrapper && !wrapper.contains(e.target)) {
                closeAllDropdowns();
            }
        }
    });
}

function handleInputClick(type) {
    const dropdown = document.getElementById(type + 'AddressDropdown');
    const input = document.getElementById(type + 'AddressInput');

    if (currentActiveInput === type && dropdown.classList.contains('show')) {
        closeAllDropdowns();
        return;
    } else {
        closeAllDropdowns();
        currentActiveInput = type;
        dropdown.classList.add('show');
        input.classList.add('active');
    }
}

function bindDropdownEvents(type) {
    const wrapper = document.getElementById(type + 'AddressWrapper');
    if (!wrapper) return;

    const myLocationItems = wrapper.querySelectorAll('.my-location-item');
    myLocationItems.forEach(function(item) {
        item.addEventListener('click', function(e) {
            e.stopPropagation();
            selectMyLocation(type);
        });
    });

    const mapPickItems = wrapper.querySelectorAll('.map-pick-item');
    mapPickItems.forEach(function(item) {
        item.addEventListener('click', function(e) {
            e.stopPropagation();
            openMapPicker(type);
        });
    });

    const addressItems = wrapper.querySelectorAll('.address-dropdown-item');
    addressItems.forEach(function(item) {
        item.addEventListener('click', function(e) {
            e.stopPropagation();
            const addressId = parseInt(item.getAttribute('data-address-id'));
            selectSavedAddress(type, addressId);
        });
    });
}

function closeAllDropdowns() {
    const dropdowns = document.querySelectorAll('.address-dropdown');
    const inputs = document.querySelectorAll('.address-input');

    dropdowns.forEach(function(dropdown) {
        dropdown.classList.remove('show');
    });

    inputs.forEach(function(input) {
        input.classList.remove('active');
    });

    currentActiveInput = null;
}

function selectMyLocation(type) {
    const input = document.getElementById(type + 'AddressInput');

    if (type === 'start') {
        startAddress = MY_LOCATION_DATA;
        input.value = '我的位置';
    } else {
        destAddress = MY_LOCATION_DATA;
        input.value = '我的位置';
    }

    closeAllDropdowns();
    updateNextButton();
    showToast('已选择我的位置', { type: 'info' });
}

function selectSavedAddress(type, addressId) {
    const addr = addresses.find(function(a) { return a.address_id === addressId; });
    if (!addr) return;

    const gaodeData = parseGaodeData(addr.gaode_data);
    const displayName = addr.remark || gaodeData.name || gaodeData.address || '未命名地址';
    const displayAddress = gaodeData.address || '';
    const inputValue = addr.remark || gaodeData.aoi_name || gaodeData.township || displayName;

    const addressData = {
        type: 'saved',
        addressId: addr.address_id,
        displayName: displayName,
        displayAddress: displayAddress,
        gaodeData: addr.gaode_data
    };

    const input = document.getElementById(type + 'AddressInput');

    if (type === 'start') {
        startAddress = addressData;
        input.value = inputValue;
    } else {
        destAddress = addressData;
        input.value = inputValue;
    }

    closeAllDropdowns();
    updateNextButton();
}

function openMapPicker(type) {
    pendingMapPickerType = type;
    closeAllDropdowns();

    const overlay = document.getElementById('mapPickerOverlay');
    const iframe = document.getElementById('mapPickerFrame');

    iframe.src = '/static/ppz-m/address-map/index.html?mode=quick';
    overlay.classList.add('show');

    requestAnimationFrame(function() {
        requestAnimationFrame(function() {
            overlay.classList.add('show-active');
        });
    });
}

function closeMapPicker() {
    const overlay = document.getElementById('mapPickerOverlay');
    overlay.classList.remove('show-active');

    overlay.addEventListener('transitionend', function handler() {
        overlay.removeEventListener('transitionend', handler);
        overlay.classList.remove('show');
        document.getElementById('mapPickerFrame').src = '';
    });
}

function handleMapPickerMessage(event) {
    if (event.data.type === 'addressSelected') {
        closeMapPicker();

        const result = event.data.data;
        const gaodeDataParsed = parseGaodeData(result.gaode_data);
        const inputValue = gaodeDataParsed.aoi_name || gaodeDataParsed.township || gaodeDataParsed.address || '选择的位置';

        const addressData = {
            type: 'map-pick',
            displayName: inputValue,
            displayAddress: gaodeDataParsed.address || '',
            gaodeData: result.gaode_data
        };

        const input = document.getElementById(pendingMapPickerType + 'AddressInput');

        if (pendingMapPickerType === 'start') {
            startAddress = addressData;
            input.value = inputValue;
        } else if (pendingMapPickerType === 'dest') {
            destAddress = addressData;
            input.value = inputValue;
        }

        pendingMapPickerType = null;
        updateNextButton();
        showToast('已选择位置', { type: 'success' });
    } else if (event.data.type === 'addressCancel') {
        closeMapPicker();
        pendingMapPickerType = null;
    }
}

function updateNextButton() {
    const btnNext = document.getElementById('btnNext');
    const hasStart = startAddress !== null;
    const hasDest = destAddress !== null;

    btnNext.disabled = !(hasStart && hasDest);
}

function handleNextClick() {
    if (!startAddress || !destAddress) {
        showToast('请选择出发地和目的地', { type: 'warning' });
        return;
    }

    console.log('下一步:', {
        startAddress: startAddress,
        destAddress: destAddress
    });

    showToast('时间选择功能开发中...', { type: 'info' });
}

document.addEventListener('DOMContentLoaded', initPage);

window.closeAllDropdowns = closeAllDropdowns;
