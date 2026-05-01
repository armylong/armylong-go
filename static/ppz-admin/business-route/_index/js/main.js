import { Auth, PERMISSION } from '/static/common/auth.js';
import { showLoading, hideLoading, showToast, escapeHtml } from '/static/common/ui.js';
import { renderSidebar } from '/static/common/sidebar.js';

const API_BASE = '/business_route';
let currentPage = 1;
const pageSize = 20;
let totalCount = 0;
let currentStatusFilter = 0;
let currentKeyword = '';
let areaOptions = [];

document.addEventListener('DOMContentLoaded', () => {
    if (!Auth.requirePermission(PERMISSION.ADMIN)) return;
    renderSidebar();
    loadAreaOptions();
    loadRouteList(1);
});

async function loadAreaOptions() {
    try {
        const result = await Auth.fetchApi(API_BASE, 'options', {});
        areaOptions = result.data.list || [];
    } catch (error) {
        console.error('加载区域选项失败:', error);
    }
}

function populateAreaSelects() {
    const aSelect = document.getElementById('formAAreaId');
    const bSelect = document.getElementById('formBAreaId');
    
    const defaultOption = '<option value="0">请选择</option>';
    const optionsHtml = areaOptions.map(area => 
        `<option value="${area.area_id}">${escapeHtml(area.area_name)}</option>`
    ).join('');
    
    aSelect.innerHTML = defaultOption + optionsHtml;
    bSelect.innerHTML = defaultOption + optionsHtml;
}

async function loadRouteList(page) {
    showLoading();
    try {
        currentPage = page;
        const result = await Auth.fetchApi(API_BASE, 'list', {
            page: page,
            page_size: pageSize,
            status: currentStatusFilter,
            keyword: currentKeyword
        });
        const data = result.data;

        totalCount = data.total || 0;
        const list = data.list || [];

        renderRouteTable(list);
        renderPagination(page, totalCount);

        document.getElementById('totalCount').textContent = totalCount;
    } catch (error) {
        console.error('加载运营路线列表失败:', error);
        showToast('加载运营路线列表失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

function renderRouteTable(list) {
    const tbody = document.getElementById('routeTableBody');

    if (list.length === 0) {
        tbody.innerHTML = `
            <tr>
                <td colspan="6" class="empty-state">
                    <p>暂无运营路线数据</p>
                </td>
            </tr>
        `;
        return;
    }

    tbody.innerHTML = list.map(route => {
        const statusText = route.status === 1 ? '正常' : '停用';
        const statusClass = route.status === 1 ? 'status-normal' : 'status-disabled';

        return `
            <tr>
                <td>${route.route_id}</td>
                <td>${escapeHtml(route.route_name)}</td>
                <td>
                    <span class="area-link" onclick="openAreaPage(${route.a_area_id})">
                        ${escapeHtml(route.a_area_name || '-')}
                    </span>
                </td>
                <td>
                    <span class="area-link" onclick="openAreaPage(${route.b_area_id})">
                        ${escapeHtml(route.b_area_name || '-')}
                    </span>
                </td>
                <td>
                    <span class="status-badge ${statusClass}">
                        ${statusText}
                    </span>
                </td>
                <td>
                    <div class="action-buttons">
                        <button class="btn btn-primary btn-sm" onclick="openEditModal(${route.route_id})">编辑</button>
                        ${route.status === 1
                            ? `<button class="btn btn-secondary btn-sm" onclick="disableRoute(${route.route_id})">停用</button>`
                            : `<button class="btn btn-success btn-sm" onclick="enableRoute(${route.route_id})">启用</button>`
                        }
                        <button class="btn btn-danger btn-sm" onclick="deleteRoute(${route.route_id}, '${escapeHtml(route.route_name)}')">删除</button>
                    </div>
                </td>
            </tr>
        `;
    }).join('');
}

function renderPagination(current, total) {
    const totalPages = Math.ceil(total / pageSize) || 1;

    document.getElementById('prevPage').disabled = current <= 1;
    document.getElementById('nextPage').disabled = current >= totalPages;

    const pageNumbers = document.getElementById('pageNumbers');
    let html = '';

    const maxVisible = 5;
    let startPage = Math.max(1, current - Math.floor(maxVisible / 2));
    let endPage = Math.min(totalPages, startPage + maxVisible - 1);

    if (endPage - startPage + 1 < maxVisible) {
        startPage = Math.max(1, endPage - maxVisible + 1);
    }

    if (startPage > 1) {
        html += `<div class="page-number" onclick="goToPage(1)">1</div>`;
        if (startPage > 2) {
            html += `<div class="page-ellipsis">...</div>`;
        }
    }

    for (let i = startPage; i <= endPage; i++) {
        if (i === current) {
            html += `<div class="page-number active">${i}</div>`;
        } else {
            html += `<div class="page-number" onclick="goToPage(${i})">${i}</div>`;
        }
    }

    if (endPage < totalPages) {
        if (endPage < totalPages - 1) {
            html += `<div class="page-ellipsis">...</div>`;
        }
        html += `<div class="page-number" onclick="goToPage(${totalPages})">${totalPages}</div>`;
    }

    pageNumbers.innerHTML = html;
}

function goToPage(page) {
    loadRouteList(page);
}

function prevPage() {
    if (currentPage > 1) {
        loadRouteList(currentPage - 1);
    }
}

function nextPage() {
    const totalPages = Math.ceil(totalCount / pageSize);
    if (currentPage < totalPages) {
        loadRouteList(currentPage + 1);
    }
}

function filterByStatus() {
    currentStatusFilter = parseInt(document.getElementById('statusFilter').value);
    loadRouteList(1);
}

function searchRoute() {
    currentKeyword = document.getElementById('searchInput').value.trim();
    loadRouteList(1);
}

function refreshList() {
    loadRouteList(currentPage);
}

function openAddModal() {
    document.getElementById('modalTitle').textContent = '添加运营路线';
    document.getElementById('formRouteId').value = '0';
    document.getElementById('formRouteName').value = '';
    
    populateAreaSelects();
    document.getElementById('formAAreaId').value = '0';
    document.getElementById('formBAreaId').value = '0';
    
    document.querySelector('input[name="formStatus"][value="1"]').checked = true;
    document.getElementById('routeModal').classList.add('show');
}

async function openEditModal(routeId) {
    showLoading();
    try {
        const result = await Auth.fetchApi(API_BASE, 'get', { route_id: routeId });
        const route = result.data.route;
        
        document.getElementById('modalTitle').textContent = '编辑运营路线';
        document.getElementById('formRouteId').value = route.route_id;
        document.getElementById('formRouteName').value = route.route_name;
        
        populateAreaSelects();
        document.getElementById('formAAreaId').value = route.a_area_id;
        document.getElementById('formBAreaId').value = route.b_area_id;
        
        const statusRadio = document.querySelector(`input[name="formStatus"][value="${route.status}"]`);
        if (statusRadio) {
            statusRadio.checked = true;
        }
        
        document.getElementById('routeModal').classList.add('show');
    } catch (error) {
        showToast('获取路线信息失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

function closeRouteModal() {
    document.getElementById('routeModal').classList.remove('show');
}

async function saveRoute() {
    const routeId = parseInt(document.getElementById('formRouteId').value);
    const routeName = document.getElementById('formRouteName').value.trim();
    const aAreaId = parseInt(document.getElementById('formAAreaId').value);
    const bAreaId = parseInt(document.getElementById('formBAreaId').value);
    const status = parseInt(document.querySelector('input[name="formStatus"]:checked').value);

    if (!routeName) {
        showToast('请输入路线名称', 'error');
        return;
    }
    if (aAreaId === 0) {
        showToast('请选择A点', 'error');
        return;
    }
    if (bAreaId === 0) {
        showToast('请选择B点', 'error');
        return;
    }
    if (aAreaId === bAreaId) {
        showToast('A点和B点不能相同', 'error');
        return;
    }

    showLoading();
    try {
        if (routeId === 0) {
            await Auth.fetchApi(API_BASE, 'create', {
                route_name: routeName,
                a_area_id: aAreaId,
                b_area_id: bAreaId,
                status: status
            });
            showToast('添加成功', { type: 'success', closable: true });
        } else {
            await Auth.fetchApi(API_BASE, 'update', {
                route_id: routeId,
                route_name: routeName,
                a_area_id: aAreaId,
                b_area_id: bAreaId,
                status: status
            });
            showToast('更新成功', { type: 'success', closable: true });
        }

        closeRouteModal();
        refreshList();
    } catch (error) {
        showToast('保存失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

function openAreaPage(areaId) {
    if (areaId === 0) return;
    
    const overlay = document.getElementById('areaOverlay');
    const iframe = document.getElementById('areaIframe');
    iframe.src = '../business-area/area-fence/?area_id=' + areaId + '&only_view=1';
    overlay.classList.add('show');
    requestAnimationFrame(() => {
        overlay.classList.add('show-active');
    });
}

function closeAreaOverlay() {
    const overlay = document.getElementById('areaOverlay');
    const iframe = document.getElementById('areaIframe');
    overlay.classList.remove('show-active');
    overlay.addEventListener('transitionend', function handler() {
        overlay.removeEventListener('transitionend', handler);
        overlay.classList.remove('show');
        iframe.src = '';
    }, { once: true });
}

async function disableRoute(routeId) {
    if (!confirm('确定要停用该运营路线吗？')) return;

    showLoading();
    try {
        await Auth.fetchApi(API_BASE, 'disable', { route_id: routeId });
        showToast('停用成功', { type: 'success', closable: true });
        refreshList();
    } catch (error) {
        showToast('停用失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

async function enableRoute(routeId) {
    if (!confirm('确定要启用该运营路线吗？')) return;

    showLoading();
    try {
        await Auth.fetchApi(API_BASE, 'enable', { route_id: routeId });
        showToast('启用成功', { type: 'success', closable: true });
        refreshList();
    } catch (error) {
        showToast('启用失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

async function deleteRoute(routeId, routeName) {
    if (!confirm(`确定要删除运营路线"${routeName}"吗？删除后不可恢复！`)) return;

    showLoading();
    try {
        await Auth.fetchApi(API_BASE, 'delete', { route_id: routeId });
        showToast('删除成功', { type: 'success', closable: true });
        refreshList();
    } catch (error) {
        showToast('删除失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

document.getElementById('searchInput').addEventListener('keypress', (e) => {
    if (e.key === 'Enter') searchRoute();
});

document.addEventListener('click', function(e) {
    if (e.target.classList.contains('modal')) {
        closeRouteModal();
    }
    if (e.target.classList.contains('area-overlay')) {
        closeAreaOverlay();
    }
});

window.goToPage = goToPage;
window.prevPage = prevPage;
window.nextPage = nextPage;
window.filterByStatus = filterByStatus;
window.searchRoute = searchRoute;
window.refreshList = refreshList;
window.openAddModal = openAddModal;
window.openEditModal = openEditModal;
window.closeRouteModal = closeRouteModal;
window.saveRoute = saveRoute;
window.openAreaPage = openAreaPage;
window.closeAreaOverlay = closeAreaOverlay;
window.disableRoute = disableRoute;
window.enableRoute = enableRoute;
window.deleteRoute = deleteRoute;
