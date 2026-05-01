import { Auth } from '/static/common/auth.js';
import { showLoading, hideLoading, showToast } from '/static/common/ui.js';
import { parseGaodeData } from '/static/ppz-m/_index/js/gaode-map.js';
import { getUrlParam } from '/static/ppz-m/_index/js/utils.js';

let startAddresses = [];
let destAddresses = [];
let draggedItem = null;
let editingAddressId = null;
let touchDragItem = null;
let touchStartY = 0;
let touchClone = null;
let touchLongPress = false;
let touchLongPressTimer = null;

function onTouchStart(event) {
    const handleEl = event.target.closest('.drag-handle');
    if (!handleEl) return;
    const itemEl = handleEl.closest('.address-item');
    if (!itemEl) return;

    touchDragItem = itemEl;
    touchStartY = event.touches[0].clientY;
    touchLongPress = false;

    touchLongPressTimer = setTimeout(function() {
        touchLongPress = true;
        itemEl.classList.add('dragging');

        touchClone = itemEl.cloneNode(true);
        touchClone.style.position = 'fixed';
        touchClone.style.zIndex = '10000';
        touchClone.style.width = itemEl.offsetWidth + 'px';
        touchClone.style.opacity = '0.85';
        touchClone.style.pointerEvents = 'none';
        touchClone.style.boxShadow = '0 4px 16px rgba(0,0,0,0.15)';
        touchClone.style.borderRadius = '8px';
        const rect = itemEl.getBoundingClientRect();
        touchClone.style.left = rect.left + 'px';
        touchClone.style.top = rect.top + 'px';
        document.body.appendChild(touchClone);
    }, 300);
}

function onTouchMove(event) {
    if (!touchDragItem) return;

    if (touchLongPressTimer) {
        clearTimeout(touchLongPressTimer);
        touchLongPressTimer = null;
    }

    if (!touchLongPress) return;
    event.preventDefault();

    const touch = event.touches[0];
    if (touchClone) {
        touchClone.style.top = (touch.clientY - touchDragItem.offsetHeight / 2) + 'px';
    }

    document.querySelectorAll('.address-item').forEach(function(item) {
        item.classList.remove('drag-over');
    });

    const targetItem = document.elementFromPoint(touch.clientX, touch.clientY);
    if (targetItem) {
        const targetAddrItem = targetItem.closest('.address-item');
        if (targetAddrItem && targetAddrItem !== touchDragItem) {
            targetAddrItem.classList.add('drag-over');
        }
    }
}

function onTouchEnd(event) {
    if (touchLongPressTimer) {
        clearTimeout(touchLongPressTimer);
        touchLongPressTimer = null;
    }

    if (!touchDragItem) return;

    if (touchClone) {
        document.body.removeChild(touchClone);
        touchClone = null;
    }

    if (touchLongPress) {
        const touch = event.changedTouches[0];
        const targetEl = document.elementFromPoint(touch.clientX, touch.clientY);
        if (targetEl) {
            const targetItem = targetEl.closest('.address-item');
            if (targetItem && targetItem !== touchDragItem) {
                const fromMapType = parseInt(touchDragItem.dataset.mapType);
                const toMapType = parseInt(targetItem.dataset.mapType);
                if (fromMapType !== toMapType) {
                    showToast('只能在同一类型的地址间调整顺序', { type: 'error' });
                } else {
                    const fromIndex = parseInt(touchDragItem.dataset.index);
                    const toIndex = parseInt(targetItem.dataset.index);
                    moveAddress(fromMapType, fromIndex, toIndex);
                }
            }
        }
    }

    touchDragItem.classList.remove('dragging');
    document.querySelectorAll('.address-item').forEach(function(item) {
        item.classList.remove('drag-over');
    });
    touchDragItem = null;
    touchLongPress = false;
}

function initPage() {
    if (!Auth.isAuthenticated()) {
        window.location.href = '/static/ppz-m/index.html';
        return;
    }
    
    window.addEventListener('message', function(event) {
        if (event.origin !== window.location.origin) {
            return;
        }
        
        if (event.data && event.data.type === 'SAVE_ADDRESS') {
            handleMapPageMessage(event.data.data);
        }
    });
    
    const action = getUrlParam('action');
    if (action === 'save_address') {
        handleSaveAddressFromMapPage();
    } else {
        loadAddressList();
    }
}

async function submitAddressData(data) {
    const mapType = data.map_type;
    const remark = data.remark;
    const gaodeData = data.gaode_data;
    const addressId = data.address_id;

    if (!mapType || !remark || !gaodeData) {
        showToast('参数不完整', { type: 'error' });
        return;
    }

    const requestData = {
        map_type: parseInt(mapType),
        remark: remark,
        gaode_data: gaodeData
    };

    if (addressId) {
        requestData.address_id = parseInt(addressId);
    }

    showLoading();

    try {
        await Auth.fetchApi('/ppz/ppz_map', 'uploadAddress', requestData);
        hideLoading();
        showToast(addressId ? '地址更新成功' : '地址保存成功', { type: 'success' });
        loadAddressList();
    } catch (error) {
        hideLoading();
        console.error('保存地址失败:', error);
        showToast(error.message || '保存地址失败', 'error');
    }
}

function handleMapPageMessage(data) {
    closeMapIframe();
    submitAddressData(data);
}

async function handleSaveAddressFromMapPage() {
    const mapType = getUrlParam('map_type');
    const remark = getUrlParam('remark');
    const gaodeDataStr = getUrlParam('gaode_data');
    const addressId = getUrlParam('address_id');

    if (!mapType || !remark || !gaodeDataStr) {
        showToast('参数不完整', { type: 'error' });
        loadAddressList();
        return;
    }

    let gaodeData;
    try {
        gaodeData = JSON.parse(gaodeDataStr);
    } catch (e) {
        try {
            gaodeData = JSON.parse(decodeURIComponent(gaodeDataStr));
        } catch (e2) {
            console.error('解析 gaode_data 失败:', e2);
            showToast('数据解析失败', { type: 'error' });
            loadAddressList();
            return;
        }
    }

    const data = {
        map_type: parseInt(mapType),
        remark: remark,
        gaode_data: gaodeData
    };

    if (addressId) {
        data.address_id = parseInt(addressId);
    }

    const url = new URL(window.location.href);
    url.searchParams.delete('action');
    url.searchParams.delete('map_type');
    url.searchParams.delete('remark');
    url.searchParams.delete('gaode_data');
    url.searchParams.delete('address_id');
    
    window.history.replaceState({}, '', url.toString());
    
    await submitAddressData(data);
}

async function loadAddressList() {
    if (!Auth.isAuthenticated()) {
        return;
    }
    
    showLoading();
    
    try {
        const result = await Auth.fetchApi('/ppz/ppz_map', 'addressList', { map_type: 0 });
        const data = result.data;
        if (data) {
            startAddresses = data.start_list || [];
            destAddresses = data.dest_list || [];
            renderAddressList();
        }
    } catch (error) {
        console.error('获取地址列表失败:', error);
        showToast(error.message || '获取地址列表失败', 'error');
    } finally {
        hideLoading();
    }
}

function renderAddressList() {
    renderAddressGroup('startAddressList', startAddresses, 1);
    renderAddressGroup('destAddressList', destAddresses, 2);
}

function renderAddressGroup(elementId, addresses, mapType) {
    const listElement = document.getElementById(elementId);
    
    if (addresses.length === 0) {
        listElement.innerHTML = `
            <div class="empty-address">
                <div class="empty-icon">${mapType === 1 ? '📍' : '🎯'}</div>
                <p class="empty-text">暂无地址</p>
                <p class="empty-text" style="font-size: 12px; margin-top: 8px;">点击右上角"添加"按钮开始添加</p>
            </div>
        `;
        return;
    }
    
    let html = '';
    addresses.forEach((addr, index) => {
        const gaodeData = parseGaodeData(addr.gaode_data);
        const isEditing = editingAddressId === addr.address_id;
        
        html += `
            <div class="address-item" 
                 data-address-id="${addr.address_id}" 
                 data-index="${index}"
                 data-map-type="${mapType}">
                <span class="drag-handle" 
                      draggable="true"
                      ondragstart="onDragStart(event)"
                      ondragend="onDragEnd(event)"
                      ondragover="onDragOver(event)"
                      ondragleave="onDragLeave(event)"
                      ondrop="onDrop(event)"
                      ontouchstart="onTouchStart(event)"
                      ontouchmove="onTouchMove(event)"
                      ontouchend="onTouchEnd(event)">⋮⋮</span>
                <div class="address-info" onclick="event.stopPropagation(); goToEditAddress(${addr.address_id})">
                    ${isEditing ? renderEditingName(addr) : renderDisplayName(addr, gaodeData)}
                    <div class="address-detail">${gaodeData.address || ''}</div>
                </div>
                <div class="address-actions">
                    <button class="btn-delete" onclick="event.stopPropagation(); deleteAddress(${addr.address_id})">删除</button>
                </div>
            </div>
        `;
    });
    
    listElement.innerHTML = html;
}

function renderDisplayName(addr, gaodeData) {
    const displayName = addr.remark || gaodeData.name || '未命名地址';
    return `
        <div class="address-name">
            <span>${displayName}</span>
            <span class="edit-btn" onclick="event.stopPropagation(); startEditAddress(${addr.address_id})">
                <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
                    <path d="M9.5 1.5L12.5 4.5L4 13H1V10L9.5 1.5Z" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round"/>
                </svg>
            </span>
        </div>
    `;
}

function renderEditingName(addr) {
    return `
        <div class="address-name">
            <input type="text" class="edit-input" id="editInput_${addr.address_id}" 
                   value="${addr.remark || ''}" 
                   placeholder="输入地址名称"
                   onclick="event.stopPropagation()"
                   onkeydown="onEditKeydown(event, ${addr.address_id})">
            <div class="edit-actions">
                <button class="btn-confirm" onclick="event.stopPropagation(); confirmEditAddress(${addr.address_id})">确定</button>
                <button class="btn-cancel" onclick="event.stopPropagation(); cancelEditAddress()">取消</button>
            </div>
        </div>
    `;
}

function goBackToProfile() {
    window.location.href = '/static/ppz-m/index.html';
}

function openMapIframe(url) {
    const container = document.getElementById('mapIframeContainer');
    const iframe = document.getElementById('mapIframe');
    
    iframe.src = url;
    container.classList.add('show');
}

function closeMapIframe() {
    const container = document.getElementById('mapIframeContainer');
    const iframe = document.getElementById('mapIframe');
    
    container.classList.remove('show');
    iframe.src = 'about:blank';
}

function goToAddAddress(mapType) {
    openMapIframe(`/static/ppz-m/address-map/index.html?type=${mapType}`);
}

function goToEditAddress(addressId) {
    openMapIframe(`/static/ppz-m/address-map/index.html?address_id=${addressId}`);
}

function startEditAddress(addressId) {
    editingAddressId = addressId;
    renderAddressList();
    
    setTimeout(function() {
        const input = document.getElementById('editInput_' + addressId);
        if (input) {
            input.focus();
            input.select();
        }
    }, 50);
}

function cancelEditAddress() {
    editingAddressId = null;
    renderAddressList();
}

function onEditKeydown(event, addressId) {
    if (event.key === 'Enter') {
        confirmEditAddress(addressId);
    } else if (event.key === 'Escape') {
        cancelEditAddress();
    }
}

async function confirmEditAddress(addressId) {
    const input = document.getElementById('editInput_' + addressId);
    if (!input) {
        return;
    }

    const newRemark = input.value.trim();
    if (!newRemark) {
        showToast('请输入地址名称', { type: 'error' });
        input.focus();
        return;
    }

    const addresses = startAddresses.concat(destAddresses);
    const addr = addresses.find(a => a.address_id === addressId);
    if (!addr) {
        return;
    }

    showLoading();
    
    try {
        await Auth.fetchApi('/ppz/ppz_map', 'uploadAddress', {
            address_id: addressId,
            map_type: addr.map_type,
            remark: newRemark,
            gaode_data: addr.gaode_data
        });
        
        editingAddressId = null;
        hideLoading();
        showToast('修改成功', { type: 'success' });
        loadAddressList();
    } catch (error) {
        hideLoading();
        console.error('修改备注失败:', error);
        showToast(error.message || '修改失败', 'error');
    }
}

async function deleteAddress(addressId) {
    if (!confirm('确定要删除这个地址吗？')) {
        return;
    }
    
    showLoading();
    
    try {
        await Auth.fetchApi('/ppz/ppz_map', 'deleteAddress', {
            address_id: addressId
        });
        
        showToast('删除成功', { type: 'success' });
        loadAddressList();
    } catch (error) {
        console.error('删除地址失败:', error);
        showToast(error.message || '删除失败', 'error');
    } finally {
        hideLoading();
    }
}

async function moveAddress(mapType, fromIndex, toIndex) {
    const addresses = mapType === 1 ? startAddresses : destAddresses;
    
    if (fromIndex < 0 || fromIndex >= addresses.length || 
        toIndex < 0 || toIndex >= addresses.length) {
        return;
    }

    const fromAddr = addresses[fromIndex];
    const toAddr = addresses[toIndex];

    const fromSort = fromAddr.sort;
    const toSort = toAddr.sort;

    showLoading();
    
    try {
        await Auth.fetchApi('/ppz/ppz_map', 'updateAddressSort', {
            address_id: fromAddr.address_id,
            new_sort: toSort
        });

        await Auth.fetchApi('/ppz/ppz_map', 'updateAddressSort', {
            address_id: toAddr.address_id,
            new_sort: fromSort
        });
        
        showToast('排序已更新', { type: 'success' });
        loadAddressList();
    } catch (error) {
        console.error('更新排序失败:', error);
        showToast(error.message || '更新排序失败', 'error');
    } finally {
        hideLoading();
    }
}

function onDragStart(event) {
    const handleEl = event.target;
    const itemEl = handleEl.closest('.address-item');
    if (!itemEl) return;
    
    draggedItem = itemEl;
    itemEl.classList.add('dragging');
    event.dataTransfer.effectAllowed = 'move';
    event.dataTransfer.setData('text/plain', itemEl.dataset.addressId);
}

function onDragEnd(event) {
    if (draggedItem) {
        draggedItem.classList.remove('dragging');
    }
    document.querySelectorAll('.address-item').forEach(item => {
        item.classList.remove('drag-over');
    });
    draggedItem = null;
}

function onDragOver(event) {
    event.preventDefault();
    event.dataTransfer.dropEffect = 'move';
    
    const targetItem = event.target.closest('.address-item');
    if (targetItem && targetItem !== draggedItem) {
        document.querySelectorAll('.address-item').forEach(item => {
            item.classList.remove('drag-over');
        });
        targetItem.classList.add('drag-over');
    }
}

function onDragLeave(event) {
    const targetItem = event.target.closest('.address-item');
    if (targetItem) {
        targetItem.classList.remove('drag-over');
    }
}

async function onDrop(event) {
    event.preventDefault();
    
    const targetItem = event.target.closest('.address-item');
    if (!targetItem || targetItem === draggedItem) {
        return;
    }

    const fromMapType = parseInt(draggedItem.dataset.mapType);
    const toMapType = parseInt(targetItem.dataset.mapType);
    
    if (fromMapType !== toMapType) {
        showToast('只能在同一类型的地址间调整顺序', { type: 'error' });
        return;
    }

    const fromIndex = parseInt(draggedItem.dataset.index);
    const toIndex = parseInt(targetItem.dataset.index);

    await moveAddress(fromMapType, fromIndex, toIndex);
}

document.addEventListener('DOMContentLoaded', initPage);

window.goBackToProfile = goBackToProfile;
window.goToAddAddress = goToAddAddress;
window.goToEditAddress = goToEditAddress;
window.startEditAddress = startEditAddress;
window.cancelEditAddress = cancelEditAddress;
window.onEditKeydown = onEditKeydown;
window.confirmEditAddress = confirmEditAddress;
window.deleteAddress = deleteAddress;
window.onDragStart = onDragStart;
window.onDragEnd = onDragEnd;
window.onDragOver = onDragOver;
window.onDragLeave = onDragLeave;
window.onDrop = onDrop;
