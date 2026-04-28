import { Auth } from '/static/common/auth.js';
import { showLoading, hideLoading, showToast } from '/static/common/ui.js';
import { getUrlParam } from '/static/ppz-m/_index/js/utils.js';
import GaodeMap from '/static/ppz-m/_index/js/gaode-map.js';

let mapType = 1;
let initialAddress = null;
let currentSelectedAddress = null;
let gaodeMap = null;
let isEditMode = false;
let editingAddressId = null;
let editingAddressData = null;

function initPage() {
    mapType = parseInt(getUrlParam('type')) || 1;
    editingAddressId = parseInt(getUrlParam('address_id')) || null;
    isEditMode = editingAddressId !== null;
    
    initialAddress = parseAddressParams();

    const searchInput = document.getElementById('searchInput');
    if (isEditMode) {
        searchInput.placeholder = '搜索新地址';
    } else {
        searchInput.placeholder = mapType === 1 ? '搜索出发地地址' : '搜索目的地地址';
    }

    loadGaodeMapKey();
}

function parseAddressParams() {
    const params = {};

    const location = getUrlParam('location');
    if (location) {
        const parts = location.split(',');
        if (parts.length === 2) {
            params.lng = parseFloat(parts[0]);
            params.lat = parseFloat(parts[1]);
        }
    }

    const lng = getUrlParam('lng');
    const lat = getUrlParam('lat');
    if (lng && lat) {
        params.lng = parseFloat(lng);
        params.lat = parseFloat(lat);
    }

    const address = getUrlParam('address');
    if (address) {
        params.address = decodeURIComponent(address);
    }

    return Object.keys(params).length > 0 ? params : null;
}

async function loadGaodeMapKey() {
    showLoading();
    try {
        const result = await Auth.fetchApi('/ppz/ppz_map', 'getGaodeMapKey', {});
        const data = result.data;

        if (data && data.key) {
            loadGaodeMapScript(data.key);
        } else {
            throw new Error('获取地图Key失败');
        }
    } catch (error) {
        console.error('加载地图Key失败:', error);
        hideLoading();
        showToast(error.message || '加载地图失败', 'error');
    }
}

function loadGaodeMapScript(key) {
    if (window.AMap) {
        initMap();
        return;
    }

    const script = document.createElement('script');
    script.type = 'text/javascript';
    script.src = `https://webapi.amap.com/maps?v=2.0&key=${key}&plugin=AMap.Geocoder,AMap.Geolocation,AMap.Scale`;
    script.onload = () => {
        initMap();
    };
    script.onerror = () => {
        hideLoading();
        showToast('加载地图脚本失败', 'error');
    };
    document.head.appendChild(script);
}

async function initMap() {
    const mapOptions = {
        zoom: 15,
        pitch: 0,
        viewMode: '2D'
    };

    if (isEditMode) {
        showLoading();
        try {
            const result = await Auth.fetchApi('/ppz/ppz_map', 'getAddressDetail', {
                address_id: editingAddressId
            });
            editingAddressData = result.data;
            
            if (editingAddressData) {
                const gaodeData = parseGaodeData(editingAddressData.gaode_data);
                if (gaodeData && gaodeData.location) {
                    mapOptions.center = [gaodeData.location.lng, gaodeData.location.lat];
                    initialAddress = {
                        lng: gaodeData.location.lng,
                        lat: gaodeData.location.lat,
                        address: gaodeData.address
                    };
                }
                mapType = editingAddressData.map_type;
            }
        } catch (error) {
            console.error('加载地址详情失败:', error);
            showToast(error.message || '加载地址失败', 'error');
            hideLoading();
        }
    } else if (initialAddress && initialAddress.lng && initialAddress.lat) {
        mapOptions.center = [initialAddress.lng, initialAddress.lat];
    }

    gaodeMap = new GaodeMap('mapContainer', mapOptions);

    gaodeMap.on('addressSelected', function(addressInfo) {
        currentSelectedAddress = addressInfo;
        showAddressInfoPanel(addressInfo);
    });

    gaodeMap.on('mapMove', function() {
        hideAddressInfoPanel();
    });

    document.getElementById('zoomInBtn').addEventListener('click', function() {
        const currentZoom = gaodeMap.getZoom();
        if (currentZoom !== null && currentZoom < 18) {
            gaodeMap.setZoom(currentZoom + 1);
        }
    });

    document.getElementById('zoomOutBtn').addEventListener('click', function() {
        const currentZoom = gaodeMap.getZoom();
        if (currentZoom !== null && currentZoom > 3) {
            gaodeMap.setZoom(currentZoom - 1);
        }
    });

    const nativeMap = gaodeMap.getNativeMap();
    if (nativeMap) {
        nativeMap.on('click', function() {
            collapseAddressList();
        });
    }

    if (initialAddress && initialAddress.lng && initialAddress.lat) {
        gaodeMap.addMarker({
            position: [initialAddress.lng, initialAddress.lat],
            title: initialAddress.address || '初始位置'
        });

        showAddressInfoPanel({
            name: initialAddress.address || '',
            address: initialAddress.address || '',
            location: { lng: initialAddress.lng, lat: initialAddress.lat }
        });

        hideLoading();
        initSearch();
        return;
    }

    if (isEditMode && editingAddressData) {
        hideLoading();
        initSearch();
        return;
    }

    gaodeMap.on('location', function(result) {
        hideLoading();
        if (result.success) {
            showToast('已定位到当前位置', 'info');
        } else {
            showToast(result.message || '定位失败，请手动选择地址', 'error');
        }
    });

    await gaodeMap.locate();
    initSearch();
}

function parseGaodeData(gaodeData) {
    if (typeof gaodeData === 'string') {
        try {
            return JSON.parse(gaodeData);
        } catch (e) {
            return {};
        }
    }
    return gaodeData || {};
}

let searchDebounceTimer = null;
let currentSearchMarkers = [];
let currentSearchResults = [];
let currentLocation = null;

function initSearch() {
    const searchInput = document.getElementById('searchInput');
    const btnClearSearch = document.getElementById('btnClearSearch');

    searchInput.addEventListener('input', function(e) {
        const value = e.target.value.trim();
        btnClearSearch.style.display = value ? 'block' : 'none';

        if (searchDebounceTimer) {
            clearTimeout(searchDebounceTimer);
            searchDebounceTimer = null;
        }

        if (value.length > 0) {
            searchDebounceTimer = setTimeout(function() {
                searchAddress(value);
            }, 300);
        } else {
            clearSearch();
        }
    });

    searchInput.addEventListener('focus', function() {
        const value = this.value.trim();
        if (value.length > 0 && currentSearchResults.length > 0) {
            showAddressList();
        }
    });
}

function isValidLngLat(lng, lat) {
    if (typeof lng !== 'number' || typeof lat !== 'number') {
        return false;
    }
    if (isNaN(lng) || isNaN(lat)) {
        return false;
    }
    if (!isFinite(lng) || !isFinite(lat)) {
        return false;
    }
    return true;
}

function getSafeMapCenter() {
    if (!gaodeMap) {
        return null;
    }
    try {
        const center = gaodeMap.getCenter();
        if (center && isValidLngLat(center.lng, center.lat)) {
            return center;
        }
    } catch (e) {
        console.warn('获取地图中心点失败:', e);
    }
    return null;
}

async function searchAddress(keyword) {
    if (!keyword || keyword.length === 0) {
        return;
    }

    console.log('开始搜索:', keyword);

    const requestBody = {
        keyword: keyword,
        page: 1,
        page_size: 20
    };

    const mapCenter = getSafeMapCenter();
    if (mapCenter) {
        requestBody.lng = mapCenter.lng;
        requestBody.lat = mapCenter.lat;
    }

    try {
        const result = await Auth.fetchApi('/ppz/ppz_map', 'searchPoi', requestBody);
        const data = result.data;

        if (data && data.list) {
            currentSearchResults = data.list || [];
            console.log('搜索结果数量:', currentSearchResults.length);
            renderAddressList(currentSearchResults);
            showAddressMarkers(currentSearchResults);
        } else {
            showToast('搜索失败，请重试', 'error');
        }
    } catch (error) {
        console.error('搜索地址失败:', error);
        showToast('搜索失败，请重试', 'error');
    }
}

function renderAddressList(list) {
    const addressList = document.getElementById('addressList');
    const resultCount = document.getElementById('searchResultCount');
    const listLength = list ? list.length : 0;

    resultCount.textContent = listLength > 0 ? `搜索结果 (${listLength})` : '未找到相关地址';

    if (!list || listLength === 0) {
        addressList.innerHTML = '<div class="empty-result">未找到相关地址</div>';
        showAddressList();
        return;
    }

    let html = '';
    list.forEach(function(item, index) {
        if (!item) return;

        const distanceText = item.distance ? formatDistance(item.distance) : '';
        const subtitle = item.address || item.type || '';

        html += `
            <div class="address-item" data-index="${index}" onclick="onAddressItemClick(${index})">
                <div class="address-item-icon">📍</div>
                <div class="address-item-content">
                    <div class="address-item-name">${item.name || '未知地点'}</div>
                    <div class="address-item-detail">${subtitle}</div>
                </div>
                ${distanceText ? `<div class="address-item-distance">${distanceText}</div>` : ''}
                <button class="btn-select-item" onclick="event.stopPropagation(); selectAddressByIndex(${index})">
                    选择
                </button>
            </div>
        `;
    });

    addressList.innerHTML = html;
    showAddressList();
}

function showAddressMarkers(list) {
    clearSearchMarkers();

    if (!list || list.length === 0 || !gaodeMap) {
        return;
    }

    const nativeMap = gaodeMap.getNativeMap();
    if (!nativeMap) {
        console.warn('无法获取原生地图实例');
        return;
    }

    console.log('开始添加标记, 数量:', list.length);

    list.forEach(function(item, index) {
        if (!item || !item.location) {
            console.log('跳过无效条目:', item);
            return;
        }

        const location = item.location;
        if (!isValidLngLat(location.lng, location.lat)) {
            console.log('跳过无效坐标:', location);
            return;
        }

        try {
            const lngLat = new AMap.LngLat(location.lng, location.lat);

            const marker = new AMap.Marker({
                position: lngLat,
                title: item.name || '',
                zIndex: 100 + index
            });

            const content = `
                <div style="padding: 8px 12px; min-width: 160px;">
                    <div style="font-weight: 600; font-size: 14px; color: #333; margin-bottom: 4px;">${item.name || '未知地点'}</div>
                    <div style="font-size: 12px; color: #666; margin-bottom: 8px;">${item.address || ''}</div>
                    <div style="text-align: right;">
                        <button onclick="window.__selectSearchAddress__(${index})" 
                                style="background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); 
                                       color: white; 
                                       border: none; 
                                       padding: 5px 14px; 
                                       border-radius: 4px; 
                                       font-size: 12px; 
                                       cursor: pointer;">
                            选择
                        </button>
                    </div>
                </div>
            `;

            const infoWindow = new AMap.InfoWindow({
                content: content,
                offset: new AMap.Pixel(0, -30)
            });

            marker.on('click', function() {
                infoWindow.open(nativeMap, lngLat);
            });

            nativeMap.add(marker);
            currentSearchMarkers.push({ 
                marker: marker, 
                infoWindow: infoWindow, 
                data: item,
                index: index,
                lngLat: lngLat
            });

            console.log('添加标记成功:', item.name);
        } catch (e) {
            console.error('添加标记失败:', e, item);
        }
    });

    console.log('标记添加完成, 总数:', currentSearchMarkers.length);
}

function clearSearchMarkers() {
    if (currentSearchMarkers.length > 0 && gaodeMap) {
        try {
            const nativeMap = gaodeMap.getNativeMap();
            if (nativeMap) {
                currentSearchMarkers.forEach(function(item) {
                    if (item.marker) {
                        nativeMap.remove(item.marker);
                    }
                    if (item.infoWindow) {
                        item.infoWindow.close();
                    }
                });
            }
        } catch (e) {
            console.error('清除标记失败:', e);
        }
        currentSearchMarkers = [];
    }
}

function showAddressList() {
    const panel = document.getElementById('addressListPanel');
    panel.classList.remove('hidden');
    panel.classList.remove('collapsed');
    hideAddressInfoPanel();
}

function closeAddressList() {
    const panel = document.getElementById('addressListPanel');
    panel.classList.add('hidden');
    panel.classList.remove('collapsed');
}

function isAddressListCollapsed() {
    const panel = document.getElementById('addressListPanel');
    return panel.classList.contains('collapsed');
}

function toggleAddressList() {
    const panel = document.getElementById('addressListPanel');
    if (panel.classList.contains('collapsed')) {
        panel.classList.remove('collapsed');
    } else {
        panel.classList.add('collapsed');
    }
}

function collapseAddressList() {
    const panel = document.getElementById('addressListPanel');
    if (!panel.classList.contains('hidden')) {
        panel.classList.add('collapsed');
    }
}

function clearSearch() {
    const searchInput = document.getElementById('searchInput');
    const btnClearSearch = document.getElementById('btnClearSearch');

    searchInput.value = '';
    btnClearSearch.style.display = 'none';
    closeAddressList();
    clearSearchMarkers();
    currentSearchResults = [];
}

function onAddressItemClick(index) {
    console.log('点击地址项:', index);

    if (index < 0 || index >= currentSearchResults.length) {
        console.warn('无效的地址索引:', index);
        return;
    }

    const item = currentSearchResults[index];
    if (!item || !item.location) {
        console.warn('地址数据无效:', item);
        return;
    }

    const location = item.location;
    if (!isValidLngLat(location.lng, location.lat)) {
        console.warn('无效的坐标:', location);
        return;
    }

    try {
        const lngLat = new AMap.LngLat(location.lng, location.lat);
        const nativeMap = gaodeMap ? gaodeMap.getNativeMap() : null;

        if (nativeMap) {
            nativeMap.setZoomAndCenter(18, lngLat);

            const markerItem = currentSearchMarkers.find(function(m) {
                return m.index === index;
            });

            nativeMap.on('moveend', function handler() {
                nativeMap.off('moveend', handler);
                nativeMap.setCenter(lngLat);
                if (markerItem && markerItem.infoWindow) {
                    markerItem.infoWindow.open(nativeMap, markerItem.lngLat);
                }
            });
        }

        collapseAddressList();
    } catch (e) {
        console.error('处理地址点击失败:', e);
        showToast('操作失败，请重试', 'error');
    }
}

function selectAddressByIndex(index) {
    console.log('选择地址:', index);

    if (index < 0 || index >= currentSearchResults.length) {
        showToast('地址数据无效', 'error');
        return;
    }

    const item = currentSearchResults[index];
    if (!item) {
        showToast('地址数据无效', 'error');
        return;
    }

    const addressInfo = {
        name: item.name || '',
        address: item.address || '',
        province: item.province || '',
        city: item.city || '',
        district: item.district || '',
        township: '',
        street: '',
        streetNumber: '',
        location: {
            lng: item.location?.lng || 0,
            lat: item.location?.lat || 0
        },
        adcode: item.adcode || '',
        citycode: item.citycode || ''
    };

    currentSelectedAddress = addressInfo;
    closeAddressList();
    clearSearchMarkers();
    
    if (isEditMode) {
        saveAddress(addressInfo);
    } else {
        showRemarkModal();
    }
}

window.__selectSearchAddress__ = function(index) {
    selectAddressByIndex(index);
};

function formatDistance(meters) {
    if (meters < 1000) {
        return meters + 'm';
    }
    return (meters / 1000).toFixed(1) + 'km';
}

function showAddressInfoPanel(addressInfo) {
    const panel = document.getElementById('addressInfoPanel');
    const nameEl = document.getElementById('selectedAddressName');
    const detailEl = document.getElementById('selectedAddressDetail');

    nameEl.textContent = addressInfo.name || addressInfo.address || '选择的位置';
    detailEl.textContent = addressInfo.address || '';

    currentSelectedAddress = addressInfo;
    panel.classList.remove('hidden');
}

function hideAddressInfoPanel() {
    const panel = document.getElementById('addressInfoPanel');
    panel.classList.add('hidden');
}

function confirmAddress() {
    if (!currentSelectedAddress) {
        showToast('请先选择一个地址', 'error');
        return;
    }

    if (isEditMode) {
        saveAddress(currentSelectedAddress);
    } else {
        showRemarkModal();
    }
}

function showRemarkModal() {
    const modal = document.getElementById('addressRemarkModal');
    const titleEl = document.getElementById('remarkModalTitle');
    const nameInput = document.getElementById('addressName');
    const remarkInput = document.getElementById('addressRemark');

    const typeTitle = mapType === 1 ? '出发地' : '目的地';
    titleEl.textContent = `添加${typeTitle}备注`;

    nameInput.value = currentSelectedAddress.name || '';
    remarkInput.value = currentSelectedAddress.address || '';

    modal.classList.add('show');
    nameInput.focus();
}

function closeRemarkModal() {
    const modal = document.getElementById('addressRemarkModal');
    modal.classList.remove('show');
}

async function submitRemark() {
    const nameInput = document.getElementById('addressName');
    const remark = nameInput.value.trim();

    if (!remark) {
        showToast('请输入地址名称', 'error');
        nameInput.focus();
        return;
    }

    closeRemarkModal();

    const gaodeData = {
        name: currentSelectedAddress.name || '',
        address: currentSelectedAddress.address || '',
        province: currentSelectedAddress.province || '',
        city: currentSelectedAddress.city || '',
        district: currentSelectedAddress.district || '',
        township: currentSelectedAddress.township || '',
        street: currentSelectedAddress.street || '',
        streetNumber: currentSelectedAddress.streetNumber || '',
        location: {
            lng: currentSelectedAddress.location?.lng || 0,
            lat: currentSelectedAddress.location?.lat || 0
        },
        adcode: currentSelectedAddress.adcode || '',
        citycode: currentSelectedAddress.citycode || ''
    };

    console.log('选择的地址信息:', {
        map_type: mapType,
        remark: remark,
        gaode_data: gaodeData
    });

    showLoading();
    
    try {
        await Auth.fetchApi('/ppz/ppz_map', 'uploadAddress', {
            map_type: mapType,
            remark: remark,
            gaode_data: gaodeData
        });
        
        hideLoading();
        showToast('地址保存成功', 'success');
        
        setTimeout(function() {
            window.location.href = '/static/ppz-m/address/index.html';
        }, 500);
    } catch (error) {
        hideLoading();
        console.error('保存地址失败:', error);
        showToast(error.message || '保存地址失败', 'error');
    }
}

async function saveAddress(addressInfo) {
    const gaodeData = {
        name: addressInfo.name || '',
        address: addressInfo.address || '',
        province: addressInfo.province || '',
        city: addressInfo.city || '',
        district: addressInfo.district || '',
        township: addressInfo.township || '',
        street: addressInfo.street || '',
        streetNumber: addressInfo.streetNumber || '',
        location: {
            lng: addressInfo.location?.lng || 0,
            lat: addressInfo.location?.lat || 0
        },
        adcode: addressInfo.adcode || '',
        citycode: addressInfo.citycode || ''
    };

    console.log('更新地址信息:', {
        address_id: editingAddressId,
        map_type: mapType,
        remark: editingAddressData.remark,
        gaode_data: gaodeData
    });

    showLoading();
    
    try {
        await Auth.fetchApi('/ppz/ppz_map', 'uploadAddress', {
            address_id: editingAddressId,
            map_type: mapType,
            remark: editingAddressData.remark,
            gaode_data: gaodeData
        });
        
        hideLoading();
        showToast('地址更新成功', 'success');
        
        setTimeout(function() {
            window.location.href = '/static/ppz-m/address/index.html';
        }, 500);
    } catch (error) {
        hideLoading();
        console.error('更新地址失败:', error);
        showToast(error.message || '更新地址失败', 'error');
    }
}

function goBack() {
    if (document.referrer) {
        window.history.back();
    } else {
        window.location.href = '/static/ppz-m/index.html';
    }
}

window.__gaodeMapSelectAddress__ = function() {
    confirmAddress();
};

document.addEventListener('DOMContentLoaded', initPage);

window.clearSearch = clearSearch;
window.toggleAddressList = toggleAddressList;
window.onAddressItemClick = onAddressItemClick;
window.selectAddressByIndex = selectAddressByIndex;
window.confirmAddress = confirmAddress;
window.closeRemarkModal = closeRemarkModal;
window.submitRemark = submitRemark;
window.goBack = goBack;
