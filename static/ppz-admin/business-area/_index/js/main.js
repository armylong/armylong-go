import { Auth, PERMISSION } from '/static/common/auth.js';
import { showLoading, hideLoading, showToast, escapeHtml } from '/static/common/ui.js';

const API_BASE = '/ppz_admin';
let currentPage = 1;
const pageSize = 20;
let totalItems = 0;
let currentStatusFilter = 0;
let currentKeyword = '';
let pendingConfirmCallback = null;

document.addEventListener('DOMContentLoaded', () => {
    if (!Auth.requirePermission(PERMISSION.ADMIN)) {
        return;
    }
    loadAreaList(1);
});

function filterByStatus() {
    currentStatusFilter = parseInt(document.getElementById('statusFilter').value);
    loadAreaList(1);
}

function searchByKeyword() {
    currentKeyword = document.getElementById('searchInput').value.trim();
    loadAreaList(1);
}

async function loadAreaList(page) {
    showLoading();
    try {
        currentPage = page;
        const result = await Auth.fetchApi(API_BASE, 'businessAreaList', {
            page: page,
            page_size: pageSize,
            status: currentStatusFilter,
            keyword: currentKeyword
        });
        const data = result.data;
        
        totalItems = data.total || 0;
        const areas = data.list || [];
        
        renderAreaTable(areas);
        renderAreaPagination(page, totalItems);
        
        document.getElementById('totalAreaCount').textContent = totalItems;
    } catch (error) {
        console.error('加载运营区域列表失败:', error);
        showToast('加载运营区域列表失败: ' + error.message, { type: 'error', closable: true });
    } finally {
        hideLoading();
    }
}

function getStatusText(status) {
    switch(status) {
        case 1: return '正常';
        case 2: return '停用';
        default: return '未知';
    }
}

function getStatusClass(status) {
    switch(status) {
        case 1: return 'status-active';
        case 2: return 'status-banned';
        default: return '';
    }
}

function getFenceJsonDisplay(fence) {
    if (!fence) {
        return '<span class="no-fence">暂无围栏数据</span>';
    }
    try {
        const jsonStr = JSON.stringify(fence);
        return `<span class="fence-json">${escapeHtml(jsonStr)}</span>`;
    } catch (e) {
        return '<span class="no-fence">数据格式错误</span>';
    }
}

function renderAreaTable(areas) {
    const tbody = document.getElementById('areaTableBody');
    
    if (areas.length === 0) {
        tbody.innerHTML = `
            <tr>
                <td colspan="5" class="empty-state">
                    <p>暂无运营区域数据</p>
                </td>
            </tr>
        `;
        return;
    }
    
    tbody.innerHTML = areas.map(area => {
        const isDisabled = area.status === 2;
        const fenceJson = area.area_fence ? JSON.stringify(area.area_fence) : 'null';
        
        return `
            <tr>
                <td>${area.area_id}</td>
                <td>${escapeHtml(area.area_name)}</td>
                <td>
                    <div class="fence-summary" onclick="viewFenceJson('${escapeHtml(fenceJson).replace(/'/g, "\\'")}')">
                        ${getFenceJsonDisplay(area.area_fence)}
                    </div>
                </td>
                <td>
                    <span class="status-badge ${getStatusClass(area.status)}">
                        ${getStatusText(area.status)}
                    </span>
                </td>
                <td>
                    <div class="action-buttons">
                        <button class="btn btn-primary btn-sm" onclick="goToEditArea(${area.area_id})">
                            查看/编辑
                        </button>
                        ${isDisabled 
                            ? `<button class="btn btn-success btn-sm" onclick="enableArea(${area.area_id})">启用</button>`
                            : `<button class="btn btn-warning btn-sm" onclick="disableArea(${area.area_id})">停用</button>`
                        }
                        <button class="btn btn-danger btn-sm" onclick="deleteArea(${area.area_id})">
                            删除
                        </button>
                    </div>
                </td>
            </tr>
        `;
    }).join('');
}

function renderAreaPagination(currentPage, totalCount) {
    const totalPages = Math.ceil(totalCount / pageSize) || 1;
    
    document.getElementById('prevAreaPage').disabled = currentPage <= 1;
    document.getElementById('nextAreaPage').disabled = currentPage >= totalPages;
    
    const pageNumbers = document.getElementById('areaPageNumbers');
    let html = '';
    
    const maxVisible = 5;
    let startPage = Math.max(1, currentPage - Math.floor(maxVisible / 2));
    let endPage = Math.min(totalPages, startPage + maxVisible - 1);
    
    if (endPage - startPage + 1 < maxVisible) {
        startPage = Math.max(1, endPage - maxVisible + 1);
    }
    
    if (startPage > 1) {
        html += `<div class="page-number" onclick="goToAreaPage(1)">1</div>`;
        if (startPage > 2) {
            html += `<div class="page-ellipsis">...</div>`;
        }
    }
    
    for (let i = startPage; i <= endPage; i++) {
        if (i === currentPage) {
            html += `<div class="page-number active">${i}</div>`;
        } else {
            html += `<div class="page-number" onclick="goToAreaPage(${i})">${i}</div>`;
        }
    }
    
    if (endPage < totalPages) {
        if (endPage < totalPages - 1) {
            html += `<div class="page-ellipsis">...</div>`;
        }
        html += `<div class="page-number" onclick="goToAreaPage(${totalPages})">${totalPages}</div>`;
    }
    
    pageNumbers.innerHTML = html;
}

function goToAreaPage(page) {
    loadAreaList(page);
}

function prevAreaPage() {
    if (currentPage > 1) {
        loadAreaList(currentPage - 1);
    }
}

function nextAreaPage() {
    const totalPages = Math.ceil(totalItems / pageSize);
    if (currentPage < totalPages) {
        loadAreaList(currentPage + 1);
    }
}

function refreshAreaList() {
    loadAreaList(currentPage);
}

function goToAddArea() {
    openAreaFenceModal(0);
}

function goToEditArea(areaId) {
    openAreaFenceModal(areaId);
}

function openAreaFenceModal(areaId) {
    const modal = document.getElementById('areaFenceModal');
    const iframe = document.getElementById('areaFenceIframe');
    const title = document.getElementById('areaFenceModalTitle');
    
    if (areaId > 0) {
        title.textContent = '编辑运营区域';
    } else {
        title.textContent = '新建运营区域';
    }
    
    iframe.src = `./area-fence/?area_id=${areaId}`;
    modal.classList.add('show');
}

function closeAreaFenceModal() {
    const modal = document.getElementById('areaFenceModal');
    const iframe = document.getElementById('areaFenceIframe');
    modal.classList.remove('show');
    setTimeout(() => {
        iframe.src = '';
    }, 300);
}

window.addEventListener('message', (event) => {
    if (event.data && event.data.type === 'closeAreaFenceModal') {
        closeAreaFenceModal();
    }
    if (event.data && event.data.type === 'areaFenceSaved') {
        refreshAreaList();
    }
});

function viewFenceJson(jsonStr) {
    let fenceData;
    try {
        fenceData = JSON.parse(jsonStr);
    } catch (e) {
        fenceData = null;
    }
    
    const jsonDisplay = document.getElementById('jsonDisplay');
    if (fenceData) {
        jsonDisplay.textContent = JSON.stringify(fenceData, null, 2);
    } else {
        jsonDisplay.textContent = '暂无围栏数据';
    }
    document.getElementById('jsonViewModal').classList.add('show');
}

function closeJsonViewModal() {
    document.getElementById('jsonViewModal').classList.remove('show');
}

function showConfirmModal(message, callback) {
    document.getElementById('confirmMessage').textContent = message;
    pendingConfirmCallback = callback;
    document.getElementById('confirmBtn').onclick = () => {
        closeConfirmModal();
        if (pendingConfirmCallback) {
            pendingConfirmCallback();
        }
    };
    document.getElementById('confirmModal').classList.add('show');
}

function closeConfirmModal() {
    document.getElementById('confirmModal').classList.remove('show');
    pendingConfirmCallback = null;
}

async function enableArea(areaId) {
    showConfirmModal('确定要启用该运营区域吗？', async () => {
        showLoading();
        try {
            await Auth.fetchApi(API_BASE, 'businessAreaUpdateStatus', {
                area_id: areaId,
                status: 1
            });
            showToast('启用成功', { type: 'success', closable: true });
            refreshAreaList();
        } catch (error) {
            console.error('启用运营区域失败:', error);
            showToast('启用失败: ' + error.message, { type: 'error', closable: true });
        } finally {
            hideLoading();
        }
    });
}

async function disableArea(areaId) {
    showConfirmModal('确定要停用该运营区域吗？', async () => {
        showLoading();
        try {
            await Auth.fetchApi(API_BASE, 'businessAreaUpdateStatus', {
                area_id: areaId,
                status: 2
            });
            showToast('停用成功', { type: 'success', closable: true });
            refreshAreaList();
        } catch (error) {
            console.error('停用运营区域失败:', error);
            showToast('停用失败: ' + error.message, { type: 'error', closable: true });
        } finally {
            hideLoading();
        }
    });
}

async function deleteArea(areaId) {
    showConfirmModal('确定要删除该运营区域吗？此操作不可恢复。', async () => {
        showLoading();
        try {
            await Auth.fetchApi(API_BASE, 'businessAreaDelete', {
                area_id: areaId
            });
            showToast('删除成功', { type: 'success', closable: true });
            refreshAreaList();
        } catch (error) {
            console.error('删除运营区域失败:', error);
            showToast('删除失败: ' + error.message, { type: 'error', closable: true });
        } finally {
            hideLoading();
        }
    });
}

document.addEventListener('click', function(e) {
    if (e.target.classList.contains('modal')) {
        closeJsonViewModal();
        closeConfirmModal();
    }
});

document.getElementById('searchInput').addEventListener('keypress', (e) => {
    if (e.key === 'Enter') searchByKeyword();
});

window.filterByStatus = filterByStatus;
window.searchByKeyword = searchByKeyword;
window.goToAreaPage = goToAreaPage;
window.prevAreaPage = prevAreaPage;
window.nextAreaPage = nextAreaPage;
window.refreshAreaList = refreshAreaList;
window.goToAddArea = goToAddArea;
window.goToEditArea = goToEditArea;
window.openAreaFenceModal = openAreaFenceModal;
window.closeAreaFenceModal = closeAreaFenceModal;
window.viewFenceJson = viewFenceJson;
window.closeJsonViewModal = closeJsonViewModal;
window.closeConfirmModal = closeConfirmModal;
window.enableArea = enableArea;
window.disableArea = disableArea;
window.deleteArea = deleteArea;
