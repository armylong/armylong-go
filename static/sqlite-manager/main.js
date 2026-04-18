const API_BASE = '/sqlite_long';
let currentTable = '';
let currentPage = 1;
const pageSize = 10;
let totalRows = 0;
let primaryKeyColumn = 'id';

document.addEventListener('DOMContentLoaded', () => {
    initEventListeners();
    loadOverview();
    loadTableList();
});

function initEventListeners() {
    document.querySelector('.overview-item').addEventListener('click', () => {
        showOverview();
    });

    document.getElementById('prevPage').addEventListener('click', () => {
        if (currentPage > 1) {
            currentPage--;
            loadTableData(currentTable, currentPage);
        }
    });

    document.getElementById('nextPage').addEventListener('click', () => {
        const totalPages = Math.ceil(totalRows / pageSize);
        if (currentPage < totalPages) {
            currentPage++;
            loadTableData(currentTable, currentPage);
        }
    });
}

function showLoading() {
    document.getElementById('loading').classList.add('show');
}

function hideLoading() {
    document.getElementById('loading').classList.remove('show');
}

function fetchApi(action, params = {}) {
    return Auth.fetchApi(API_BASE, action, params);
}

async function loadOverview() {
    showLoading();
    try {
        const data = await fetchApi('overview');
        
        document.getElementById('dbPath').textContent = data.database_path;
        document.getElementById('dbSize').textContent = formatSize(data.database_size);
        document.getElementById('tableCount').textContent = data.table_count;
        
        const grid = document.getElementById('tablesGrid');
        grid.innerHTML = data.tables.map(table => `
            <div class="table-card" onclick="showTable('${table.name}')">
                <div class="name">${table.name}</div>
                <div class="info">${table.row_count} 条记录 · ${table.column_count} 个字段</div>
            </div>
        `).join('');
    } catch (error) {
        console.error('加载概览失败:', error);
    } finally {
        hideLoading();
    }
}

async function loadTableList() {
    try {
        const data = await fetchApi('tableList', { page: 1, page_size: 100 });
        
        const list = document.getElementById('tablesList');
        list.innerHTML = data.tables.map(table => `
            <div class="table-item" data-table="${table.name}" onclick="showTable('${table.name}')">
                <span class="table-name">${table.name}</span>
                <span class="row-count">${table.row_count}</span>
            </div>
        `).join('');
    } catch (error) {
        console.error('加载表列表失败:', error);
    }
}

function showOverview() {
    document.querySelectorAll('.sidebar-item, .table-item').forEach(item => {
        item.classList.remove('active');
    });
    document.querySelector('.overview-item').classList.add('active');
    
    document.querySelectorAll('.panel').forEach(panel => {
        panel.classList.remove('active');
    });
    document.getElementById('overviewPanel').classList.add('active');
    
    loadOverview();
}

async function showTable(tableName) {
    currentTable = tableName;
    currentPage = 1;
    
    document.querySelectorAll('.sidebar-item, .table-item').forEach(item => {
        item.classList.remove('active');
    });
    
    const tableItem = document.querySelector(`.table-item[data-table="${tableName}"]`);
    if (tableItem) {
        tableItem.classList.add('active');
    }
    
    document.querySelectorAll('.panel').forEach(panel => {
        panel.classList.remove('active');
    });
    document.getElementById('tablePanel').classList.add('active');
    
    await loadTableSchema(tableName);
    loadTableData(tableName, currentPage);
}

async function loadTableSchema(tableName) {
    try {
        const data = await fetchApi('tableSchema', { table_name: tableName });
        primaryKeyColumn = 'id';
        
        if (data.columns) {
            for (const col of data.columns) {
                if (col.primary_key === 1) {
                    primaryKeyColumn = col.name;
                    break;
                }
            }
        }
    } catch (error) {
        console.error('加载表结构失败:', error);
    }
}

async function loadTableData(tableName, page) {
    showLoading();
    try {
        const data = await fetchApi('tableData', {
            table_name: tableName,
            page: page,
            page_size: pageSize
        });
        
        totalRows = data.total || 0;
        const columns = data.columns || [];
        const rows = data.rows || [];
        
        document.getElementById('currentTableName').textContent = tableName;
        document.getElementById('tableRowCount').textContent = `总条数: ${totalRows}`;
        document.getElementById('totalRows').textContent = totalRows;
        
        const thead = document.getElementById('tableHead');
        if (columns.length === 0) {
            thead.innerHTML = '<tr><th>无字段</th></tr>';
        } else {
            let headerHtml = '<tr>';
            headerHtml += '<th class="action-col">操作</th>';
            headerHtml += columns.map(col => `<th>${col}</th>`).join('');
            headerHtml += '</tr>';
            thead.innerHTML = headerHtml;
        }
        
        const tbody = document.getElementById('tableBody');
        if (rows.length === 0) {
            tbody.innerHTML = `<tr><td colspan="${columns.length + 1 || 1}" style="text-align: center; color: #999;">暂无数据</td></tr>`;
        } else {
            tbody.innerHTML = rows.map(row => {
                let rowId = row[primaryKeyColumn];
                if (rowId === undefined || rowId === null) {
                    rowId = row['id'];
                }
                
                let trHtml = '<tr>';
                trHtml += `<td class="action-col"><button class="btn-delete-row" onclick="deleteRow(${rowId})" title="删除">🗑</button></td>`;
                trHtml += columns.map(col => {
                    let value = row[col];
                    let displayValue = value;
                    let rawValue = '';
                    if (value === null || value === undefined) {
                        displayValue = '<span style="color: #999;">NULL</span>';
                        rawValue = '';
                    } else if (typeof value === 'object') {
                        displayValue = JSON.stringify(value);
                        rawValue = JSON.stringify(value);
                    } else {
                        rawValue = String(value).replace(/"/g, '&quot;').replace(/'/g, '&#39;');
                    }
                    return `<td data-col="${col}" data-value="${rawValue}">${displayValue}</td>`;
                }).join('');
                trHtml += '</tr>';
                return trHtml;
            }).join('');
            
            tbody.querySelectorAll('td[data-col]').forEach(td => {
                td.addEventListener('click', function() {
                    const col = this.getAttribute('data-col');
                    const value = this.getAttribute('data-value');
                    showCellModal(col, value || null);
                });
            });
        }
        
        const totalPages = Math.ceil(totalRows / pageSize) || 1;
        renderPagination(page, totalPages);
        
    } catch (error) {
        console.error('加载表数据失败:', error);
        alert('加载表数据失败: ' + error.message);
    } finally {
        hideLoading();
    }
}

function renderPagination(currentPage, totalPages) {
    document.getElementById('prevPage').disabled = currentPage <= 1;
    document.getElementById('nextPage').disabled = currentPage >= totalPages;
    
    const pageNumbers = document.getElementById('pageNumbers');
    let html = '';
    
    const maxVisible = 5;
    let startPage = Math.max(1, currentPage - Math.floor(maxVisible / 2));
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
        if (i === currentPage) {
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
    currentPage = page;
    loadTableData(currentTable, currentPage);
}

async function clearTable() {
    if (!currentTable) {
        alert('请先选择一个表');
        return;
    }
    
    if (!confirm(`确定要清空表 "${currentTable}" 的所有数据吗？此操作不可恢复！`)) {
        return;
    }
    
    showLoading();
    try {
        const result = await fetchApi('clearTable', { table_name: currentTable });
        
        if (result.success) {
            alert(result.message);
            loadTableData(currentTable, 1);
            loadTableList();
        } else {
            alert(result.message);
        }
    } catch (error) {
        console.error('清空表失败:', error);
        alert('清空表失败: ' + error.message);
    } finally {
        hideLoading();
    }
}

async function deleteRow(rowId) {
    if (!currentTable) {
        alert('请先选择一个表');
        return;
    }
    
    if (!confirm(`确定要删除这条记录吗？(ID: ${rowId})`)) {
        return;
    }
    
    showLoading();
    try {
        const result = await fetchApi('deleteRow', {
            table_name: currentTable,
            row_id: rowId,
            primary_key: primaryKeyColumn
        });
        
        if (result.success) {
            alert(result.message);
            loadTableData(currentTable, currentPage);
            loadTableList();
        } else {
            alert(result.message);
        }
    } catch (error) {
        console.error('删除行失败:', error);
        alert('删除行失败: ' + error.message);
    } finally {
        hideLoading();
    }
}

function formatSize(bytes) {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

function showCellModal(columnName, value) {
    const modal = document.getElementById('cellModal');
    const title = document.getElementById('cellModalTitle');
    const body = document.getElementById('cellModalBody');
    
    title.textContent = `字段: ${columnName}`;
    
    if (value === null || value === undefined || value === '') {
        body.innerHTML = '<div class="raw-text" style="color: #999;">NULL</div>';
    } else {
        const strValue = String(value);
        try {
            const jsonObj = JSON.parse(strValue);
            body.innerHTML = `<pre>${JSON.stringify(jsonObj, null, 2)}</pre>`;
        } catch (e) {
            body.innerHTML = `<div class="raw-text">${escapeHtml(strValue)}</div>`;
        }
    }
    
    modal.classList.add('show');
}

function closeCellModal() {
    document.getElementById('cellModal').classList.remove('show');
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

document.addEventListener('click', function(e) {
    if (e.target.classList.contains('cell-modal')) {
        closeCellModal();
    }
});
