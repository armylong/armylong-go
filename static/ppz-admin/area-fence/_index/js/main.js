import { Auth, PERMISSION } from '/static/common/auth.js';
import { showLoading, hideLoading, showToast } from '/static/common/ui.js';
import AMapLoader from 'https://cdn.jsdelivr.net/npm/@amap/amap-jsapi-loader@1.0.1/+esm';

const API_BASE = '/gaode';

let map = null;
let geolocation = null;
let currentFencePolygons = [];
let provinceSelect = null;
let citySelect = null;
let districtSelect = null;
let currentProvinceAdcode = '';
let currentCityAdcode = '';

let editPoints = [];
let editMarkers = [];
let editPolylines = [];
let editPolygons = [];
let activeMarker = null;
let activeDeleteBtns = [];

let greenFencePolygons = [];
let greenFencePaths = [];

const PROVINCE_DATA = [
    { name: '北京市', code: '110000' },
    { name: '天津市', code: '120000' },
    { name: '河北省', code: '130000' },
    { name: '山西省', code: '140000' },
    { name: '内蒙古自治区', code: '150000' },
    { name: '辽宁省', code: '210000' },
    { name: '吉林省', code: '220000' },
    { name: '黑龙江省', code: '230000' },
    { name: '上海市', code: '310000' },
    { name: '江苏省', code: '320000' },
    { name: '浙江省', code: '330000' },
    { name: '安徽省', code: '340000' },
    { name: '福建省', code: '350000' },
    { name: '江西省', code: '360000' },
    { name: '山东省', code: '370000' },
    { name: '河南省', code: '410000' },
    { name: '湖北省', code: '420000' },
    { name: '湖南省', code: '430000' },
    { name: '广东省', code: '440000' },
    { name: '广西壮族自治区', code: '450000' },
    { name: '海南省', code: '460000' },
    { name: '重庆市', code: '500000' },
    { name: '四川省', code: '510000' },
    { name: '贵州省', code: '520000' },
    { name: '云南省', code: '530000' },
    { name: '西藏自治区', code: '540000' },
    { name: '陕西省', code: '610000' },
    { name: '甘肃省', code: '620000' },
    { name: '青海省', code: '630000' },
    { name: '宁夏回族自治区', code: '640000' },
    { name: '新疆维吾尔自治区', code: '650000' },
    { name: '台湾省', code: '710000' },
    { name: '香港特别行政区', code: '810000' },
    { name: '澳门特别行政区', code: '820000' }
];

let loadingCounter = 0;

function safeShowLoading() {
    loadingCounter++;
    if (loadingCounter === 1) showLoading();
}

function safeHideLoading() {
    loadingCounter--;
    if (loadingCounter <= 0) {
        loadingCounter = 0;
        hideLoading();
    }
}

async function fetchApi(action, params = {}) {
    return Auth.fetchApi(API_BASE, action, params);
}

document.addEventListener('DOMContentLoaded', () => {
    if (!Auth.requirePermission(PERMISSION.ADMIN)) return;
    initPage();
});

function initPage() {
    provinceSelect = document.getElementById('provinceSelect');
    citySelect = document.getElementById('citySelect');
    districtSelect = document.getElementById('districtSelect');
    bindEvents();
    loadGaodeMapKey();
}

function bindEvents() {
    document.getElementById('searchBtn').addEventListener('click', () => {
        const keyword = document.getElementById('searchInput').value.trim();
        console.log('搜索按钮被点击，关键词:', keyword, 'loadingCounter:', loadingCounter);
        if (keyword) {
            searchDistrict(keyword);
        } else {
            showToast('请输入搜索关键词', { type: 'error', closable: true });
        }
    });

    document.getElementById('searchInput').addEventListener('keypress', (e) => {
        if (e.key === 'Enter') document.getElementById('searchBtn').click();
    });

    provinceSelect.addEventListener('change', onProvinceChange);
    citySelect.addEventListener('change', onCityChange);
    districtSelect.addEventListener('change', onDistrictChange);

    document.addEventListener('click', (e) => {
        if (activeDeleteBtns.length > 0 && !e.target.closest('.point-delete-btn') && !e.target.closest('.amap-marker')) {
            hideDeleteButton();
        }
    });

    window.addEventListener('resize', () => {
        if (activeDeleteBtns.length > 0) {
            hideDeleteButton();
        }
    });

    document.getElementById('addFenceBtn').addEventListener('click', onAddFence);
    document.getElementById('removeFenceBtn').addEventListener('click', onRemoveFence);
    document.getElementById('clearAllBtn').addEventListener('click', onClearAllGreenFence);
    document.getElementById('submitBtn').addEventListener('click', openSubmitModal);

    document.getElementById('closeModalBtn').addEventListener('click', closeSubmitModal);
    document.getElementById('cancelModalBtn').addEventListener('click', closeSubmitModal);
    document.getElementById('confirmModalBtn').addEventListener('click', onConfirmSubmit);

    document.getElementById('remarkName').addEventListener('keypress', (e) => {
        if (e.key === 'Enter') document.getElementById('confirmModalBtn').click();
    });

    document.getElementById('submitModal').addEventListener('click', (e) => {
        if (e.target.classList.contains('modal')) {
            closeSubmitModal();
        }
    });
}

async function loadGaodeMapKey() {
    safeShowLoading();
    try {
        const result = await fetchApi('getGaodeMapKey', {});
        const data = result.data;
        if (data && data.key) {
            await loadGaodeMapScript(data.key);
        } else {
            throw new Error('获取地图Key失败');
        }
    } catch (error) {
        safeHideLoading();
        showToast(error.message || '加载地图失败', { type: 'error', closable: true });
    }
}

async function loadGaodeMapScript(key) {
    if (window.AMap) {
        initMap();
        return;
    }
    try {
        await AMapLoader.load({
            key: key,
            version: '2.0',
            plugins: ['AMap.Geolocation', 'AMap.Scale', 'AMap.Geocoder']
        });
        initMap();
    } catch (error) {
        safeHideLoading();
        showToast('加载地图脚本失败', { type: 'error', closable: true });
    }
}

function initMap() {
    map = new AMap.Map('mapContainer', {
        zoom: 12,
        pitch: 0,
        viewMode: '2D',
        zoomEnable: true,
        dragEnable: true
    });

    map.addControl(new AMap.Scale({ position: 'LB' }));

    geolocation = new AMap.Geolocation({
        enableHighAccuracy: true,
        timeout: 10000,
        buttonPosition: 'RB',
        buttonOffset: new AMap.Pixel(10, 20),
        zoomToAccuracy: false,
        showCircle: false,
        showMarker: true,
        markerOptions: {
            content: '<div style="width:12px;height:12px;background:#3b82f6;border:2px solid #fff;border-radius:50%;box-shadow:0 0 6px rgba(59,130,246,0.6);"></div>',
            offset: new AMap.Pixel(-6, -6)
        }
    });
    map.addControl(geolocation);

    initProvinceSelect();

    map.on('complete', () => {
        safeHideLoading();
        locateCurrentPosition();
    });

    map.on('click', onMapClick);
}

function initProvinceSelect() {
    provinceSelect.innerHTML = '<option value="">请选择省份</option>';
    PROVINCE_DATA.forEach(province => {
        const option = document.createElement('option');
        option.value = province.code;
        option.textContent = province.name;
        option.dataset.name = province.name;
        provinceSelect.appendChild(option);
    });
    provinceSelect.disabled = false;
}

function onProvinceChange() {
    const provinceCode = provinceSelect.value;
    const provinceName = provinceSelect.options[provinceSelect.selectedIndex]?.dataset?.name || '';

    resetSelect(citySelect, '请选择城市');
    resetSelect(districtSelect, '请选择区县');

    currentProvinceAdcode = provinceCode;
    currentCityAdcode = '';

    if (!provinceCode) {
        citySelect.disabled = true;
        districtSelect.disabled = true;
        return;
    }

    citySelect.disabled = false;
    loadSubDistricts(provinceName, provinceCode, citySelect);
}

function onCityChange() {
    const cityCode = citySelect.value;
    const cityName = citySelect.options[citySelect.selectedIndex]?.dataset?.name || '';

    resetSelect(districtSelect, '请选择区县');

    currentCityAdcode = cityCode;

    if (!cityCode) {
        districtSelect.disabled = true;
        return;
    }

    districtSelect.disabled = false;
    loadSubDistricts(cityName, cityCode, districtSelect);
}

function onDistrictChange() {
    const districtCode = districtSelect.value;
    const districtName = districtSelect.options[districtSelect.selectedIndex]?.dataset?.name || '';

    if (!districtCode) return;

    navigateAndDrawFence(districtName, districtCode);
}

function resetSelect(select, placeholder) {
    select.innerHTML = `<option value="">${placeholder}</option>`;
    select.disabled = true;
}

async function loadSubDistricts(keyword, adcode, selectElement) {
    safeShowLoading();
    try {
        const result = await fetchApi('gaodeProxy', {
            api: 'searchDistrict',
            query: {
                keywords: keyword,
                subdistrict: '1',
                extensions: 'base'
            }
        });

        const data = result.data;
        if (!data || !data.districts || data.districts.length === 0) {
            safeHideLoading();
            showToast('获取行政区数据失败', { type: 'error', closable: true });
            return;
        }

        const district = data.districts[0];
        const subDistricts = district.districts || [];

        if (subDistricts.length > 0) {
            subDistricts.forEach(sub => {
                const option = document.createElement('option');
                option.value = sub.adcode;
                option.textContent = sub.name;
                option.dataset.name = sub.name;
                option.dataset.center = sub.center || '';
                selectElement.appendChild(option);
            });
            selectElement.disabled = false;
        }

        await navigateAndDrawFence(keyword, adcode);
        safeHideLoading();
    } catch (error) {
        safeHideLoading();
        showToast(error.message || '获取行政区数据失败', { type: 'error', closable: true });
    }
}

async function navigateAndDrawFence(keyword, adcode) {
    safeShowLoading();
    try {
        const result = await fetchApi('gaodeProxy', {
            api: 'searchDistrict',
            query: {
                keywords: keyword,
                subdistrict: '0',
                extensions: 'all'
            }
        });

        safeHideLoading();

        const data = result.data;
        if (!data || !data.districts || data.districts.length === 0) {
            showToast('未找到该行政区域', { type: 'error', closable: true });
            return;
        }

        let district = data.districts[0];

        if (adcode) {
            const found = findDistrictByAdcode(data.districts, adcode);
            if (found) district = found;
        }

        if (district.polyline && district.polyline.length > 0) {
            drawFenceAsEditablePoints(district);
        } else if (district.center) {
            const center = parseCenter(district.center);
            if (center) {
                const level = district.level || '';
                let zoom = 12;
                if (level === 'province') zoom = 7;
                else if (level === 'city') zoom = 10;
                else if (level === 'district') zoom = 12;
                map.setZoomAndCenter(zoom, center);
            }
        } else {
            console.warn('未找到边界数据, district:', district);
            const level = district.level || '';
            if (level === 'street') {
                showToast('街道/乡镇级别不支持绘制围栏（高德API不提供该级别边界数据）', { type: 'error', closable: true });
            } else {
                showToast('未找到该区域的边界数据', { type: 'error', closable: true });
            }
        }
    } catch (error) {
        safeHideLoading();
        showToast(error.message || '获取行政区数据失败', { type: 'error', closable: true });
    }
}

function findDistrictByAdcode(districts, adcode) {
    for (const d of districts) {
        if (d.adcode === adcode) return d;
        if (d.districts && d.districts.length > 0) {
            const found = findDistrictByAdcode(d.districts, adcode);
            if (found) return found;
        }
    }
    return null;
}

async function searchDistrict(keyword) {
    if (!keyword) {
        showToast('请输入搜索关键词', { type: 'error', closable: true });
        return;
    }

    safeShowLoading();
    try {
        const query = {
            keywords: keyword,
            subdistrict: '0',
            extensions: 'all'
        };

        const filterCode = getCurrentFilterCode();
        if (filterCode) {
            query.filter = filterCode;
        }

        const result = await fetchApi('gaodeProxy', {
            api: 'searchDistrict',
            query: query
        });
        safeHideLoading();

        const data = result.data;
        if (!data || !data.districts || data.districts.length === 0) {
            showToast('未找到该行政区域', { type: 'error', closable: true });
            return;
        }

        const district = data.districts[0];

        if (district.polyline && district.polyline.length > 0) {
            drawFenceAsEditablePoints(district);
        } else if (district.center) {
            const center = parseCenter(district.center);
            if (center) {
                const level = district.level || '';
                let zoom = 12;
                if (level === 'province') zoom = 7;
                else if (level === 'city') zoom = 10;
                else if (level === 'district') zoom = 12;
                else if (level === 'street') zoom = 14;
                map.setZoomAndCenter(zoom, center);
            }
        } else {
            console.warn('未找到边界数据, district:', district);
            const level = district.level || '';
            if (level === 'street') {
                showToast('街道/乡镇级别不支持绘制围栏（高德API不提供该级别边界数据）', { type: 'error', closable: true });
            } else {
                showToast('未找到该区域的边界数据', { type: 'error', closable: true });
            }
        }
    } catch (error) {
        safeHideLoading();
        showToast(error.message || '搜索失败', { type: 'error', closable: true });
    }
}

function getCurrentFilterCode() {
    if (currentCityAdcode) return currentCityAdcode;
    if (currentProvinceAdcode) return currentProvinceAdcode;
    return '';
}

function parseCenter(center) {
    if (!center) return null;
    if (Array.isArray(center)) return center;
    if (typeof center === 'string') {
        const parts = center.split(',');
        if (parts.length === 2) {
            const lng = parseFloat(parts[0]);
            const lat = parseFloat(parts[1]);
            if (!isNaN(lng) && !isNaN(lat)) return [lng, lat];
        }
    }
    return null;
}

function drawFenceAsEditablePoints(district) {
    editPoints = [];
    clearEditGraphics();
    clearFence();

    const polylineData = district.polyline;
    if (!polylineData || polylineData.length === 0) {
        showToast('没有边界数据可绘制', { type: 'error', closable: true });
        return;
    }

    const polylineStr = Array.isArray(polylineData) ? polylineData.join('|') : polylineData;
    const paths = parsePolyline(polylineStr);

    if (paths.length === 0) {
        showToast('边界数据解析失败', { type: 'error', closable: true });
        return;
    }

    paths.forEach((path, pathIndex) => {
        if (path.length < 3) return;

        let points;
        if (path.length > 100) {
            const step = Math.floor(path.length / 100);
            const simplified = [];
            for (let i = 0; i < path.length; i += step) {
                simplified.push(path[i].slice());
            }
            const lastS = simplified[simplified.length - 1];
            const lastP = path[path.length - 1];
            if (lastS[0] !== lastP[0] || lastS[1] !== lastP[1]) {
                simplified.push(lastP.slice());
            }
            points = simplified;
        } else {
            points = path.map(p => p.slice());
        }

        editPoints.push(points);
    });

    if (editPoints.length === 0) {
        showToast('边界数据点不足', { type: 'error', closable: true });
        return;
    }

    let totalPoints = editPoints.reduce((sum, poly) => sum + poly.length, 0);
    renderEditGraphics();

    if (editPolygons.length > 0) {
        map.setFitView(editPolygons, false, [60, 60, 60, 60]);
    } else if (editPolylines.length > 0) {
        map.setFitView(editPolylines, false, [60, 60, 60, 60]);
    } else if (editMarkers.length > 0) {
        map.setFitView(editMarkers, false, [60, 60, 60, 60]);
    }

    let msg = `已显示 "${district.name}" 围栏`;
    if (editPoints.length > 1) {
        msg += `，共 ${editPoints.length} 块区域、${totalPoints} 个顶点`;
    } else {
        msg += `，共 ${totalPoints} 个顶点`;
    }
    msg += '，点击地图可添加新顶点';
    showToast(msg, { type: 'success', closable: true });
}

function parsePolyline(polylineStr) {
    if (!polylineStr) return [];

    if (typeof polylineStr !== 'string') return [];

    const result = [];

    const segments = polylineStr.split('|');

    segments.forEach(segment => {
        const path = [];
        const points = segment.split(';');

        points.forEach(point => {
            const parts = point.split(',');
            if (parts.length >= 2) {
                const lng = parseFloat(parts[0]);
                const lat = parseFloat(parts[1]);
                if (!isNaN(lng) && !isNaN(lat)) {
                    path.push([lng, lat]);
                }
            }
        });

        if (path.length >= 3) {
            result.push(path);
        }
    });

    return result;
}

function clearFence() {
    if (currentFencePolygons.length > 0) {
        map.remove(currentFencePolygons);
        currentFencePolygons = [];
    }
}

function locateCurrentPosition() {
    if (!geolocation) return;

    geolocation.getCurrentPosition((status, result) => {
        if (status === 'complete') {
            const position = result.position;
            map.setZoomAndCenter(12, position);
        } else {
            console.warn('定位失败:', result.message);
            map.setZoomAndCenter(10, [116.397428, 39.90923]);
        }
    });
}

function distanceSquared(a, b) {
    return (a[0] - b[0]) * (a[0] - b[0]) + (a[1] - b[1]) * (a[1] - b[1]);
}

function pointToSegmentDistSq(p, a, b) {
    const dx = b[0] - a[0];
    const dy = b[1] - a[1];
    const lenSq = dx * dx + dy * dy;
    if (lenSq === 0) return distanceSquared(p, a);
    let t = ((p[0] - a[0]) * dx + (p[1] - a[1]) * dy) / lenSq;
    t = Math.max(0, Math.min(1, t));
    const projX = a[0] + t * dx;
    const projY = a[1] + t * dy;
    return (p[0] - projX) * (p[0] - projX) + (p[1] - projY) * (p[1] - projY);
}

function findNearestEdge(newPoint) {
    let bestDistSq = Infinity;
    let bestPolyIndex = -1;
    let bestEdgeIndex = -1;

    for (let pi = 0; pi < editPoints.length; pi++) {
        const poly = editPoints[pi];
        if (poly.length < 2) continue;
        for (let ei = 0; ei < poly.length; ei++) {
            const nextEi = (ei + 1) % poly.length;
            const distSq = pointToSegmentDistSq(newPoint, poly[ei], poly[nextEi]);
            if (distSq < bestDistSq) {
                bestDistSq = distSq;
                bestPolyIndex = pi;
                bestEdgeIndex = ei;
            }
        }
    }

    return { polyIndex: bestPolyIndex, edgeIndex: bestEdgeIndex, distSq: bestDistSq };
}

function onMapClick(e) {
    hideDeleteButton();
    const newPoint = [e.lnglat.lng, e.lnglat.lat];
    addEditPoint(newPoint);
}

function addEditPoint(newPoint) {
    if (editPoints.length === 0) {
        editPoints.push([newPoint.slice()]);
        renderEditGraphics();
        return;
    }

    const nearest = findNearestEdge(newPoint);

    if (nearest.polyIndex === -1) {
        let targetPoly = -1;
        for (let pi = 0; pi < editPoints.length; pi++) {
            if (editPoints[pi].length < 2) {
                targetPoly = pi;
                break;
            }
        }
        if (targetPoly === -1) {
            editPoints.push([newPoint.slice()]);
        } else {
            editPoints[targetPoly].push(newPoint.slice());
        }
        renderEditGraphics();
        return;
    }

    editPoints[nearest.polyIndex].splice(nearest.edgeIndex + 1, 0, newPoint.slice());
    renderEditGraphics();
}

function removeEditPoint(polyIndex, pointIndex) {
    if (polyIndex < 0 || polyIndex >= editPoints.length) return;
    const poly = editPoints[polyIndex];
    if (pointIndex < 0 || pointIndex >= poly.length) return;

    poly.splice(pointIndex, 1);
    hideDeleteButton();
    renderEditGraphics();
}

function removePolygon(polyIndex) {
    if (polyIndex < 0 || polyIndex >= editPoints.length) return;

    editPoints.splice(polyIndex, 1);
    hideDeleteButton();
    renderEditGraphics();
}

function renderEditGraphics() {
    clearEditMarkers();
    clearEditLines();
    clearEditPolygons();

    if (editPoints.length === 0) return;

    editPoints.forEach((poly, polyIndex) => {
        poly.forEach((point, pointIndex) => {
            createEditMarker(point, polyIndex, pointIndex);
        });

        if (poly.length === 2) {
            const line = new AMap.Polyline({
                path: poly,
                strokeColor: '#1890ff',
                strokeWeight: 3,
                strokeOpacity: 0.8,
                zIndex: 50,
                clickable: false
            });
            map.add(line);
            editPolylines.push(line);
        }

        if (poly.length > 2) {
            const polygon = new AMap.Polygon({
                path: poly,
                strokeColor: '#1890ff',
                strokeWeight: 3,
                strokeOpacity: 0.8,
                fillColor: '#1890ff',
                fillOpacity: 0.15,
                zIndex: 50,
                clickable: false
            });
            map.add(polygon);
            editPolygons.push(polygon);
        }
    });
}

function createEditMarker(point, polyIndex, pointIndex) {
    const markerContent = document.createElement('div');
    markerContent.style.width = '22px';
    markerContent.style.height = '22px';
    markerContent.style.position = 'relative';
    markerContent.style.cursor = 'pointer';
    markerContent.innerHTML = `
        <div style="
            width: 16px;
            height: 16px;
            background: #3b82f6;
            border: 3px solid white;
            border-radius: 50%;
            box-shadow: 0 2px 6px rgba(59, 130, 246, 0.4);
            position: absolute;
            top: 3px;
            left: 3px;
            pointer-events: none;
        "></div>
    `;

    const marker = new AMap.Marker({
        position: point,
        content: markerContent,
        offset: new AMap.Pixel(-11, -11),
        zIndex: 100,
        clickable: true
    });

    marker.editPolyIndex = polyIndex;
    marker.editPointIndex = pointIndex;
    marker.editPoint = point.slice();

    markerContent.addEventListener('click', (e) => {
        e.stopPropagation();
        e.preventDefault();
        showDeleteButton(marker, polyIndex, pointIndex, point);
    });

    marker.on('click', (e) => {
        if (e.domEvent) {
            e.domEvent.stopPropagation();
        }
        showDeleteButton(marker, polyIndex, pointIndex, point);
    });

    map.add(marker);
    editMarkers.push(marker);
}

function getMapContainerOffset() {
    const mapContainer = document.getElementById('mapContainer');
    if (!mapContainer) return { left: 0, top: 0 };
    const rect = mapContainer.getBoundingClientRect();
    return { left: rect.left, top: rect.top };
}

function showDeleteButton(marker, polyIndex, pointIndex, point) {
    hideDeleteButton();

    activeMarker = marker;

    const pixel = map.lngLatToContainer(point);
    const mapOffset = getMapContainerOffset();
    const baseLeft = mapOffset.left + pixel.getX() + 8;
    const baseTop = mapOffset.top + pixel.getY() - 16;

    const btnDeletePoint = document.createElement('div');
    btnDeletePoint.className = 'point-delete-btn';
    btnDeletePoint.textContent = '删除点';
    btnDeletePoint.style.left = baseLeft + 'px';
    btnDeletePoint.style.top = baseTop + 'px';
    btnDeletePoint.addEventListener('click', (e) => {
        e.stopPropagation();
        e.preventDefault();
        removeEditPoint(polyIndex, pointIndex);
    });

    const btnDeletePoly = document.createElement('div');
    btnDeletePoly.className = 'point-delete-btn point-delete-poly-btn';
    btnDeletePoly.textContent = '删除整块';
    btnDeletePoly.style.left = baseLeft + 'px';
    btnDeletePoly.style.top = (baseTop + 28) + 'px';
    btnDeletePoly.addEventListener('click', (e) => {
        e.stopPropagation();
        e.preventDefault();
        removePolygon(polyIndex);
    });

    document.body.appendChild(btnDeletePoint);
    document.body.appendChild(btnDeletePoly);
    activeDeleteBtns = [btnDeletePoint, btnDeletePoly];
}

function hideDeleteButton() {
    activeDeleteBtns.forEach(btn => {
        if (btn && btn.parentNode) btn.parentNode.removeChild(btn);
    });
    activeDeleteBtns = [];
    activeMarker = null;
}

function clearEditMarkers() {
    if (editMarkers.length > 0) {
        map.remove(editMarkers);
        editMarkers = [];
    }
}

function clearEditLines() {
    if (editPolylines.length > 0) {
        map.remove(editPolylines);
        editPolylines = [];
    }
}

function clearEditPolygons() {
    if (editPolygons.length > 0) {
        map.remove(editPolygons);
        editPolygons = [];
    }
}

function clearEditGraphics() {
    clearEditMarkers();
    clearEditLines();
    clearEditPolygons();
    hideDeleteButton();
}

function hasValidBlueFence() {
    if (editPoints.length === 0) return false;
    for (let i = 0; i < editPoints.length; i++) {
        if (editPoints[i].length >= 3) {
            return true;
        }
    }
    return false;
}

function getValidBlueFencePaths() {
    const validPaths = [];
    for (let i = 0; i < editPoints.length; i++) {
        if (editPoints[i].length >= 3) {
            validPaths.push(editPoints[i].map(p => [p[0], p[1]]));
        }
    }
    return validPaths;
}

function renderGreenFence() {
    clearGreenFence();
    
    if (greenFencePaths.length === 0) return;

    greenFencePaths.forEach(path => {
        if (path.length < 3) return;
        
        const polygon = new AMap.Polygon({
            path: path,
            strokeColor: '#10b981',
            strokeWeight: 3,
            strokeOpacity: 0.8,
            fillColor: '#10b981',
            fillOpacity: 0.15,
            zIndex: 10,
            clickable: false,
            bubble: true
        });
        map.add(polygon);
        greenFencePolygons.push(polygon);
    });
}

function clearGreenFence() {
    if (greenFencePolygons.length > 0) {
        map.remove(greenFencePolygons);
        greenFencePolygons = [];
    }
}

function pointInPolygon(point, polygon) {
    let inside = false;
    const x = point[0];
    const y = point[1];
    
    for (let i = 0, j = polygon.length - 1; i < polygon.length; j = i++) {
        const xi = polygon[i][0];
        const yi = polygon[i][1];
        const xj = polygon[j][0];
        const yj = polygon[j][1];
        
        const intersect = ((yi > y) !== (yj > y) &&
            (x < (xj - xi) * (y - yi) / (yj - yi) + xi));
        if (intersect) inside = !inside;
    }
    
    return inside;
}

function pointsEqual(p1, p2) {
    return Math.abs(p1[0] - p2[0]) < 1e-10 && Math.abs(p1[1] - p2[1]) < 1e-10;
}

function getIntersectionPoint(p1, p2, p3, p4) {
    const x1 = p1[0], y1 = p1[1];
    const x2 = p2[0], y2 = p2[1];
    const x3 = p3[0], y3 = p3[1];
    const x4 = p4[0], y4 = p4[1];
    
    const denom = (x1 - x2) * (y3 - y4) - (y1 - y2) * (x3 - x4);
    if (Math.abs(denom) < 1e-10) return null;
    
    const t = ((x1 - x3) * (y3 - y4) - (y1 - y3) * (x3 - x4)) / denom;
    const u = -((x1 - x2) * (y1 - y3) - (y1 - y2) * (x1 - x3)) / denom;
    
    if (t >= 0 && t <= 1 && u >= 0 && u <= 1) {
        const x = x1 + t * (x2 - x1);
        const y = y1 + t * (y2 - y1);
        return [x, y];
    }
    
    return null;
}

function isPointOnSegment(p, a, b) {
    if (pointsEqual(p, a) || pointsEqual(p, b)) return true;
    
    const minX = Math.min(a[0], b[0]) - 1e-10;
    const maxX = Math.max(a[0], b[0]) + 1e-10;
    const minY = Math.min(a[1], b[1]) - 1e-10;
    const maxY = Math.max(a[1], b[1]) + 1e-10;
    
    if (p[0] < minX || p[0] > maxX) return false;
    if (p[1] < minY || p[1] > maxY) return false;
    
    const cross = (b[0] - a[0]) * (p[1] - a[1]) - (b[1] - a[1]) * (p[0] - a[0]);
    return Math.abs(cross) < 1e-10;
}

function isPointStrictlyInside(point, polygon) {
    let inside = false;
    const x = point[0];
    const y = point[1];
    
    for (let i = 0, j = polygon.length - 1; i < polygon.length; j = i++) {
        const xi = polygon[i][0];
        const yi = polygon[i][1];
        const xj = polygon[j][0];
        const yj = polygon[j][1];
        
        if (isPointOnSegment(point, polygon[i], polygon[j])) {
            return false;
        }
        
        if (((yi > y) !== (yj > y)) &&
            (x < (xj - xi) * (y - yi) / (yj - yi) + xi)) {
            inside = !inside;
        }
    }
    
    return inside;
}

function isPointInPolygonOrOnEdge(point, polygon) {
    if (isPointStrictlyInside(point, polygon)) return true;
    
    for (let i = 0; i < polygon.length; i++) {
        const j = (i + 1) % polygon.length;
        if (isPointOnSegment(point, polygon[i], polygon[j])) {
            return true;
        }
    }
    
    return false;
}

function isPolygonCompletelyOutside(poly1, poly2) {
    for (let i = 0; i < poly1.length; i++) {
        if (isPointInPolygonOrOnEdge(poly1[i], poly2)) {
            return false;
        }
    }
    
    for (let i = 0; i < poly2.length; i++) {
        if (isPointInPolygonOrOnEdge(poly2[i], poly1)) {
            return false;
        }
    }
    
    for (let i = 0; i < poly1.length; i++) {
        const j = (i + 1) % poly1.length;
        for (let k = 0; k < poly2.length; k++) {
            const l = (k + 1) % poly2.length;
            const intersection = getIntersectionPoint(poly1[i], poly1[j], poly2[k], poly2[l]);
            if (intersection) {
                return false;
            }
        }
    }
    
    return true;
}

function isPolygonCompletelyInside(innerPoly, outerPoly) {
    for (let i = 0; i < innerPoly.length; i++) {
        if (!isPointInPolygonOrOnEdge(innerPoly[i], outerPoly)) {
            return false;
        }
    }
    
    const midIdx = Math.floor(innerPoly.length / 2);
    const testPoint = innerPoly[midIdx];
    if (!isPointStrictlyInside(testPoint, outerPoly)) {
        if (!isPointOnSegment(testPoint, outerPoly[0], outerPoly[0])) {
        }
    }
    
    for (let i = 0; i < outerPoly.length; i++) {
        if (isPointStrictlyInside(outerPoly[i], innerPoly)) {
            return false;
        }
    }
    
    return true;
}

function collectAllIntersections(subjectPoly, clipPoly) {
    const intersections = [];
    
    for (let i = 0; i < subjectPoly.length; i++) {
        const j = (i + 1) % subjectPoly.length;
        const s1 = subjectPoly[i];
        const s2 = subjectPoly[j];
        
        for (let k = 0; k < clipPoly.length; k++) {
            const l = (k + 1) % clipPoly.length;
            const c1 = clipPoly[k];
            const c2 = clipPoly[l];
            
            const intersection = getIntersectionPoint(s1, s2, c1, c2);
            if (intersection) {
                intersections.push({
                    point: intersection,
                    subjectEdge: { from: i, to: j },
                    clipEdge: { from: k, to: l }
                });
            }
        }
    }
    
    return intersections;
}

function polygonDifference(subjectPoly, clipPoly) {
    console.log('>>> polygonDifference 开始计算差集');
    console.log('Subject (绿色) 顶点数:', subjectPoly.length);
    console.log('Clip (蓝色) 顶点数:', clipPoly.length);
    
    if (isPolygonCompletelyOutside(subjectPoly, clipPoly)) {
        console.log('>>> 没有交集，返回原多边形');
        return [subjectPoly.slice()];
    }
    
    if (isPolygonCompletelyInside(subjectPoly, clipPoly)) {
        console.log('>>> 绿色完全在蓝色内部，返回空');
        return [];
    }
    
    if (isPolygonCompletelyInside(clipPoly, subjectPoly)) {
        console.log('>>> 蓝色完全在绿色内部（掏洞场景）');
        console.log('>>> 注意：简单多边形不支持孔洞，返回原绿色多边形');
        return [subjectPoly.slice()];
    }
    
    const intersections = collectAllIntersections(subjectPoly, clipPoly);
    console.log('>>> 交点数量:', intersections.length);
    
    if (intersections.length === 0) {
        console.log('>>> 没有找到交点，但检测到包含关系');
        if (isPointStrictlyInside(subjectPoly[0], clipPoly)) {
            console.log('>>> 绿色在蓝色内部，返回空');
            return [];
        }
        console.log('>>> 绿色在蓝色外部，返回原多边形');
        return [subjectPoly.slice()];
    }
    
    const resultPolygon = [];
    let currentIndex = 0;
    let enteringSubject = true;
    
    for (let i = 0; i < subjectPoly.length; i++) {
        const currentPoint = subjectPoly[i];
        const nextPoint = subjectPoly[(i + 1) % subjectPoly.length];
        
        const currentInsideClip = isPointInPolygonOrOnEdge(currentPoint, clipPoly);
        
        resultPolygon.push(currentPoint);
        
        for (const inter of intersections) {
            if (inter.subjectEdge.from === i) {
                const nextInsideClip = isPointInPolygonOrOnEdge(nextPoint, clipPoly);
                
                if (!currentInsideClip && nextInsideClip) {
                    console.log('>>> 从绿色外部进入蓝色内部，添加交点，停止追踪');
                    resultPolygon.push(inter.point);
                    break;
                } else if (currentInsideClip && !nextInsideClip) {
                    console.log('>>> 从蓝色内部进入绿色外部，添加交点，继续追踪');
                    resultPolygon.push(inter.point);
                }
            }
        }
    }
    
    const finalResult = [];
    for (const p of resultPolygon) {
        if (!isPointInPolygonOrOnEdge(p, clipPoly)) {
            finalResult.push(p);
        }
    }
    
    console.log('>>> 结果多边形顶点数:', finalResult.length);
    
    if (finalResult.length >= 3) {
        return [finalResult];
    }
    
    console.log('>>> 结果顶点不足3个，检查是否完全被包含');
    const subjectCenter = subjectPoly[Math.floor(subjectPoly.length / 2)];
    if (isPointInPolygonOrOnEdge(subjectCenter, clipPoly)) {
        console.log('>>> 中心点在蓝色内部，返回空');
        return [];
    }
    
    console.log('>>> 中心点在蓝色外部，返回原多边形');
    return [subjectPoly.slice()];
}

function polygonUnion(poly1, poly2) {
    if (isPolygonCompletelyOutside(poly1, poly2)) {
        return [poly1.slice(), poly2.slice()];
    }
    
    if (isPolygonCompletelyInside(poly1, poly2)) {
        return [poly2.slice()];
    }
    
    if (isPolygonCompletelyInside(poly2, poly1)) {
        return [poly1.slice()];
    }
    
    return [poly1.slice(), poly2.slice()];
}

function combinePolygons(existingPolys, newPolys) {
    let result = existingPolys.map(p => p.slice());
    
    for (const newPoly of newPolys) {
        if (newPoly.length < 3) continue;
        
        let merged = false;
        for (let i = 0; i < result.length; i++) {
            const existing = result[i];
            const unionResult = polygonUnion(existing, newPoly);
            
            if (unionResult.length === 1) {
                result[i] = unionResult[0];
                merged = true;
                break;
            }
        }
        
        if (!merged) {
            result.push(newPoly.slice());
        }
    }
    
    return result.filter(p => p.length >= 3);
}

function subtractPolygons(existingPolys, subtractPolys) {
    let result = [];
    
    for (const existing of existingPolys) {
        let currentPolys = [existing.slice()];
        
        for (const subtract of subtractPolys) {
            if (subtract.length < 3) continue;
            
            const newCurrentPolys = [];
            
            for (const current of currentPolys) {
                const diffResult = polygonDifference(current, subtract);
                if (diffResult.length > 0) {
                    newCurrentPolys.push(...diffResult);
                }
            }
            
            currentPolys = newCurrentPolys;
            if (currentPolys.length === 0) break;
        }
        
        result = result.concat(currentPolys);
    }
    
    return result.filter(p => p.length >= 3);
}

function simplifyPolygon(polygon, tolerance = 0.0001) {
    if (polygon.length <= 3) return polygon.slice();
    
    const result = [];
    const n = polygon.length;
    
    result.push(polygon[0]);
    
    for (let i = 1; i < n - 1; i++) {
        const prev = result[result.length - 1];
        const curr = polygon[i];
        const next = polygon[i + 1];
        
        const dist = Math.abs(
            (next[0] - prev[0]) * (prev[1] - curr[1]) - 
            (prev[0] - curr[0]) * (next[1] - prev[1]));
        
        if (dist > tolerance) {
            result.push(curr);
        }
    }
    
    result.push(polygon[n - 1]);
    
    if (result.length < 3) {
        return polygon.slice();
    }
    
    return result;
}

function printFenceData(operation) {
    const blueData = {
        paths: editPoints.map(path => 
            path.map(point => [parseFloat(point[0].toFixed(6)), parseFloat(point[1].toFixed(6))])
        ),
        count: editPoints.length,
        validCount: editPoints.filter(p => p.length >= 3).length
    };
    
    const greenData = {
        paths: greenFencePaths.map(path => 
            path.map(point => [parseFloat(point[0].toFixed(6)), parseFloat(point[1].toFixed(6))])
        ),
        count: greenFencePaths.length
    };
    
    console.log('========================================');
    console.log(`【操作: ${operation}】`);
    console.log('--- 蓝色围栏数据 ---');
    console.log(JSON.stringify(blueData, null, 2));
    console.log('--- 绿色围栏数据 ---');
    console.log(JSON.stringify(greenData, null, 2));
    console.log('========================================');
}

function onAddFence() {
    if (!hasValidBlueFence()) {
        showToast('请先划定蓝色围栏', { type: 'error', closable: true });
        return;
    }
    
    printFenceData('加入围栏(操作前)');
    
    const bluePaths = getValidBlueFencePaths();
    
    if (greenFencePaths.length === 0) {
        greenFencePaths = bluePaths.map(p => simplifyPolygon(p));
    } else {
        greenFencePaths = combinePolygons(greenFencePaths, bluePaths);
        greenFencePaths = greenFencePaths.map(p => simplifyPolygon(p));
    }
    
    renderGreenFence();
    
    editPoints = [];
    clearEditGraphics();
    
    printFenceData('加入围栏(操作后)');
    showToast('已将蓝色围栏加入绿色围栏', { type: 'success', closable: true });
}

function onRemoveFence() {
    if (!hasValidBlueFence()) {
        showToast('请先划定蓝色围栏', { type: 'error', closable: true });
        return;
    }
    
    if (greenFencePaths.length === 0) {
        showToast('暂无绿色围栏可删除', { type: 'warning', closable: true });
        return;
    }
    
    printFenceData('删除围栏(操作前)');
    
    const bluePaths = getValidBlueFencePaths();
    
    greenFencePaths = subtractPolygons(greenFencePaths, bluePaths);
    greenFencePaths = greenFencePaths.map(p => simplifyPolygon(p));
    
    renderGreenFence();
    
    editPoints = [];
    clearEditGraphics();
    
    printFenceData('删除围栏(操作后)');
    showToast('已删除与蓝色围栏交集部分', { type: 'success', closable: true });
}

function onClearAllGreenFence() {
    if (greenFencePaths.length === 0) {
        showToast('暂无绿色围栏可清除', { type: 'warning', closable: true });
        return;
    }
    
    printFenceData('清除所有(操作前)');
    
    greenFencePaths = [];
    clearGreenFence();
    
    printFenceData('清除所有(操作后)');
    showToast('已清除所有绿色围栏', { type: 'success', closable: true });
}

function openSubmitModal() {
    if (greenFencePaths.length === 0) {
        showToast('请先创建绿色围栏', { type: 'error', closable: true });
        return;
    }
    
    document.getElementById('remarkName').value = '';
    document.getElementById('submitModal').classList.add('show');
    document.getElementById('remarkName').focus();
}

function closeSubmitModal() {
    document.getElementById('submitModal').classList.remove('show');
}

function onConfirmSubmit() {
    const remarkName = document.getElementById('remarkName').value.trim();
    
    if (!remarkName) {
        showToast('请输入备注名称', { type: 'error', closable: true });
        document.getElementById('remarkName').focus();
        return;
    }
    
    const fenceData = {
        remark_name: remarkName,
        created_at: new Date().toISOString(),
        paths: greenFencePaths.map(path => 
            path.map(point => [parseFloat(point[0].toFixed(6)), parseFloat(point[1].toFixed(6))])
        )
    };
    
    console.log('========================================');
    console.log('围栏数据 JSON:');
    console.log(JSON.stringify(fenceData, null, 2));
    console.log('========================================');
    
    closeSubmitModal();
    showToast('围栏数据已打印到控制台', { type: 'success', closable: true });
}
