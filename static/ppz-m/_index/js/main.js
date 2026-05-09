import { SessionData } from '/static/_common/session-data.js';
import { Auth } from '/static/_common/auth.js';
import { showLoading, hideLoading, showToast } from '/static/_common/ui.js';
import { renderTabNav, checkIsDriver } from '/static/ppz-m/_common/tab-nav.js';
import { parseGaodeData } from '/static/ppz-m/_index/js/gaode-map.js';

let selectedStart = null;
let selectedDest = null;
let pickerMode = 'start';
let pickerData = null;
let currentLocation = null;
let searchDebounceTimer = null;
let searchResults = [];

async function initPage() {
    const data = await SessionData.fetch(['ppz_user']);
    renderTabNav('ride', checkIsDriver(data.ppz_user));

    document.getElementById('startRow').addEventListener('click', function() {
        openAddressPicker('start');
    });
    document.getElementById('destRow').addEventListener('click', function() {
        openAddressPicker('dest');
    });
    document.getElementById('btnNext').addEventListener('click', function() {
        showToast('下一步开发中', { type: 'info' });
    });
    document.getElementById('addressPickerOverlay').addEventListener('click', function(e) {
        if (e.target === this) closeAddressPicker();
    });
    document.getElementById('mapSelectBtn').addEventListener('click', function() {
        openMapPicker();
    });

    var searchInput = document.getElementById('addressSearchInput');
    var searchClearBtn = document.getElementById('searchClearBtn');

    searchInput.addEventListener('input', function(e) {
        var value = e.target.value.trim();
        searchClearBtn.classList.toggle('hidden', !value);

        if (searchDebounceTimer) {
            clearTimeout(searchDebounceTimer);
            searchDebounceTimer = null;
        }

        if (value.length > 0) {
            searchDebounceTimer = setTimeout(function() {
                searchAddress(value);
            }, 300);
        } else {
            renderPickerList();
        }
    });

    searchClearBtn.addEventListener('click', function() {
        searchInput.value = '';
        searchClearBtn.classList.add('hidden');
        searchResults = [];
        renderPickerList();
        searchInput.focus();
    });

    window.addEventListener('message', handleMapPickerMessage);

    window.addEventListener('pageshow', handlePageShow);

    tryGetCurrentLocation();
}

function handlePageShow() {
    var pendingKey = 'ppz_pending_address';
    var pending = localStorage.getItem(pendingKey);
    if (!pending) return;

    localStorage.removeItem(pendingKey);

    try {
        var data = JSON.parse(pending);
        var gaodeInfo = parseGaodeData(data.gaode_data);
        var selected = {
            remark: data.remark || gaodeInfo.name || '',
            name: gaodeInfo.name || '',
            gaode_data: data.gaode_data
        };

        if (data.picker_mode === 'start') {
            selectedStart = selected;
        } else {
            selectedDest = selected;
        }

        updateCard();
    } catch (e) {
        console.error('解析待选地址失败:', e);
    }
}

function tryGetCurrentLocation() {
    if (!navigator.geolocation) return;
    navigator.geolocation.getCurrentPosition(function(pos) {
        currentLocation = {
            lng: pos.coords.longitude,
            lat: pos.coords.latitude
        };
    }, function() {
        currentLocation = null;
    }, { enableHighAccuracy: true, timeout: 5000 });
}

function updateCard() {
    var startText = document.getElementById('startText');
    var startClear = document.getElementById('startClear');
    var destText = document.getElementById('destText');
    var destClear = document.getElementById('destClear');
    var btnNext = document.getElementById('btnNext');

    if (selectedStart) {
        startText.textContent = selectedStart.remark || selectedStart.name;
        startText.classList.add('selected');
        startClear.classList.remove('hidden');
        document.getElementById('startRow').querySelector('.location-arrow').classList.add('hidden');
    } else {
        startText.textContent = '从哪出发？';
        startText.classList.remove('selected');
        startClear.classList.add('hidden');
        document.getElementById('startRow').querySelector('.location-arrow').classList.remove('hidden');
    }

    if (selectedDest) {
        destText.textContent = selectedDest.remark || selectedDest.name;
        destText.classList.add('selected');
        destClear.classList.remove('hidden');
        document.getElementById('destRow').querySelector('.location-arrow').classList.add('hidden');
    } else {
        destText.textContent = '要去哪？';
        destText.classList.remove('selected');
        destClear.classList.add('hidden');
        document.getElementById('destRow').querySelector('.location-arrow').classList.remove('hidden');
    }

    btnNext.disabled = !(selectedStart && selectedDest);
}

window.clearStart = function() {
    selectedStart = null;
    updateCard();
};

window.clearDest = function() {
    selectedDest = null;
    updateCard();
};

async function openAddressPicker(mode) {
    pickerMode = mode;

    var title = document.getElementById('addressPickerTitle');
    title.textContent = mode === 'start' ? '选择出发地' : '选择目的地';

    var searchInput = document.getElementById('addressSearchInput');
    searchInput.value = '';
    document.getElementById('searchClearBtn').classList.add('hidden');
    searchResults = [];

    document.getElementById('addressPickerOverlay').classList.add('show');

    if (!pickerData) {
        await loadPickerData();
    } else {
        renderPickerList();
    }
}

function closeAddressPicker() {
    document.getElementById('addressPickerOverlay').classList.remove('show');
}

async function loadPickerData() {
    showLoading();
    try {
        var result = await Auth.fetchApi('/ppz', 'getAddressPickerData', {});
        pickerData = result.data;
        renderPickerList();
    } catch (error) {
        console.error('获取地址数据失败:', error);
        showToast('获取地址数据失败', { type: 'error' });
    } finally {
        hideLoading();
    }
}

function renderPickerList() {
    var listEl = document.getElementById('addressPickerList');

    if (searchResults.length > 0) {
        renderSearchResults(listEl);
        return;
    }

    if (!pickerData) {
        listEl.innerHTML = '<div class="address-item-empty">加载中...</div>';
        return;
    }

    var html = '';

    if (pickerMode === 'start') {
        html += renderMyLocation();
    }

    var recentList = pickerMode === 'start' ? pickerData.recent_start : pickerData.recent_dest;
    if (recentList && recentList.length > 0) {
        html += '<div class="address-section-title">最近使用</div>';
        recentList.forEach(function(item, index) {
            var gaodeInfo = parseGaodeData(item.gaode_data);
            var name = item.remark || gaodeInfo.name || '未知地点';
            var detail = gaodeInfo.address || '';
            var distance = calcDistance(gaodeInfo);
            html += renderAddressItem('📍', name, detail, distance, 'recent_' + index, item);
        });
    }

    if (pickerData.saved_list && pickerData.saved_list.length > 0) {
        html += '<div class="address-section-title">常用地址</div>';
        pickerData.saved_list.forEach(function(item, index) {
            var gaodeInfo = parseGaodeData(item.gaode_data);
            var name = item.remark || gaodeInfo.name || '未命名地址';
            var detail = gaodeInfo.address || '';
            var distance = calcDistance(gaodeInfo);
            html += renderAddressItem('📍', name, detail, distance, 'saved_' + index, item);
        });
    }

    if (!recentList?.length && !pickerData.saved_list?.length && pickerMode !== 'start') {
        html += '<div class="address-item-empty">暂无地址，请搜索或从地图选择</div>';
    }

    listEl.innerHTML = html;
    bindAddressItemEvents();
}

function renderMyLocation() {
    if (!currentLocation) return '';
    var distance = formatDistance(0);
    return renderAddressItem('📍', '我的当前位置', '', distance, 'my_location', null);
}

function renderAddressItem(icon, name, detail, distance, id, data) {
    var dataAttr = data ? ' data-has-data="true"' : '';
    return '<div class="address-item" data-id="' + id + '"' + dataAttr + '>' +
        '<span class="address-item-icon">' + icon + '</span>' +
        '<div class="address-item-content">' +
            '<div class="address-item-name">' + escapeHtml(name) + '</div>' +
            (detail ? '<div class="address-item-detail">' + escapeHtml(detail) + '</div>' : '') +
        '</div>' +
        (distance ? '<span class="address-item-distance">' + distance + '</span>' : '') +
    '</div>';
}

function bindAddressItemEvents() {
    var items = document.querySelectorAll('.address-item');
    items.forEach(function(item) {
        item.addEventListener('click', function() {
            var id = this.dataset.id;
            onAddressItemSelect(id);
        });
    });
}

function onAddressItemSelect(id) {
    if (id === 'my_location') {
        selectMyLocation();
        return;
    }

    var data = null;
    if (id.startsWith('recent_')) {
        var recentList = pickerMode === 'start' ? pickerData.recent_start : pickerData.recent_dest;
        var index = parseInt(id.replace('recent_', ''));
        data = recentList[index];
    } else if (id.startsWith('saved_')) {
        var index = parseInt(id.replace('saved_', ''));
        data = pickerData.saved_list[index];
    } else if (id.startsWith('search_')) {
        var index = parseInt(id.replace('search_', ''));
        data = searchResults[index];
    }

    if (!data) return;

    var gaodeInfo = parseGaodeData(data.gaode_data);
    var selected = {
        remark: data.remark || gaodeInfo.name || '',
        name: gaodeInfo.name || '',
        gaode_data: data.gaode_data
    };

    if (pickerMode === 'start') {
        selectedStart = selected;
    } else {
        selectedDest = selected;
    }

    closeAddressPicker();
    updateCard();
}

function selectMyLocation() {
    if (!currentLocation) {
        showToast('无法获取当前位置', { type: 'error' });
        return;
    }

    selectedStart = {
        remark: '我的当前位置',
        name: '我的当前位置',
        gaode_data: {
            formatted_address: '',
            lng: currentLocation.lng,
            lat: currentLocation.lat,
            province: '',
            city: '',
            district: '',
            township: '',
            adcode: '',
            aoi_name: ''
        }
    };

    closeAddressPicker();
    updateCard();
}

async function searchAddress(keyword) {
    if (!keyword) return;

    try {
        var query = {
            keywords: keyword,
            offset: '20',
            page: '1'
        };

        if (currentLocation) {
            query.location = currentLocation.lng + ',' + currentLocation.lat;
            query.sortrule = 'distance';
        }

        var result = await Auth.fetchApi('/gaode', 'gaodeProxy', {
            api: 'searchPoi',
            query: query
        });

        var data = result.data;
        if (data && data.status === '1' && data.pois) {
            searchResults = data.pois.map(function(poi) {
                var loc = poi.location ? poi.location.split(',') : [];
                return {
                    remark: poi.name || '',
                    gaode_data: {
                        formatted_address: (poi.pname || '') + (poi.cityname || '') + (poi.adname || '') + (poi.address || ''),
                        lng: loc.length === 2 ? parseFloat(loc[0]) : 0,
                        lat: loc.length === 2 ? parseFloat(loc[1]) : 0,
                        province: poi.pname || '',
                        city: poi.cityname || '',
                        district: poi.adname || '',
                        township: '',
                        adcode: poi.adcode || '',
                        aoi_name: poi.name || ''
                    }
                };
            });
            renderSearchResults(document.getElementById('addressPickerList'));
        }
    } catch (error) {
        console.error('搜索失败:', error);
        showToast('搜索失败', { type: 'error' });
    }
}

function renderSearchResults(listEl) {
    if (searchResults.length === 0) {
        listEl.innerHTML = '<div class="address-item-empty">未找到相关地址</div>';
        return;
    }

    var html = '<div class="address-section-title">搜索结果 (' + searchResults.length + ')</div>';
    searchResults.forEach(function(item, index) {
        var gaodeInfo = parseGaodeData(item.gaode_data);
        var name = item.remark || gaodeInfo.name || '未知地点';
        var detail = gaodeInfo.address || '';
        var distance = calcDistance(gaodeInfo);
        html += renderAddressItem('📍', name, detail, distance, 'search_' + index, item);
    });

    listEl.innerHTML = html;
    bindAddressItemEvents();
}

function openMapPicker() {
    closeAddressPicker();

    setTimeout(function() {
        window.location.href = '/static/ppz-m/address-map/index.html?picker_mode=' + pickerMode;
    }, 300);
}

function handleMapPickerMessage(event) {
    if (event.data.type === 'addressSelected') {
        var result = event.data.data;
        var gaodeInfo = parseGaodeData(result.gaode_data);
        var selected = {
            remark: result.remark || gaodeInfo.name || '',
            name: gaodeInfo.name || '',
            gaode_data: result.gaode_data
        };

        if (pickerMode === 'start') {
            selectedStart = selected;
        } else {
            selectedDest = selected;
        }

        updateCard();
    }
}

function calcDistance(gaodeInfo) {
    if (!currentLocation || !gaodeInfo || !gaodeInfo.location) return '';
    var lng = gaodeInfo.location.lng;
    var lat = gaodeInfo.location.lat;
    var d = getDistance(currentLocation.lat, currentLocation.lng, lat, lng);
    return formatDistance(d);
}

function getDistance(lat1, lng1, lat2, lng2) {
    var R = 6371000;
    var dLat = (lat2 - lat1) * Math.PI / 180;
    var dLng = (lng2 - lng1) * Math.PI / 180;
    var a = Math.sin(dLat / 2) * Math.sin(dLat / 2) +
        Math.cos(lat1 * Math.PI / 180) * Math.cos(lat2 * Math.PI / 180) *
        Math.sin(dLng / 2) * Math.sin(dLng / 2);
    var c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
    return R * c;
}

function formatDistance(meters) {
    if (meters < 1000) {
        return Math.round(meters) + 'm';
    }
    return (meters / 1000).toFixed(1) + 'km';
}

function escapeHtml(text) {
    var div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

document.addEventListener('DOMContentLoaded', initPage);
