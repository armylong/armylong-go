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
        if (keyword) {
            searchDistrict(keyword);
        } else {
            showToast('请输入搜索关键词', 'error');
        }
    });

    document.getElementById('searchInput').addEventListener('keypress', (e) => {
        if (e.key === 'Enter') document.getElementById('searchBtn').click();
    });

    provinceSelect.addEventListener('change', onProvinceChange);
    citySelect.addEventListener('change', onCityChange);
    districtSelect.addEventListener('change', onDistrictChange);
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
        showToast(error.message || '加载地图失败', 'error');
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
        showToast('加载地图脚本失败', 'error');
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
            showToast('获取行政区数据失败', 'error');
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
        showToast(error.message || '获取行政区数据失败', 'error');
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
            showToast('未找到该行政区域', 'error');
            return;
        }

        let district = data.districts[0];

        if (adcode) {
            const found = findDistrictByAdcode(data.districts, adcode);
            if (found) district = found;
        }

        if (district.center) {
            const center = parseCenter(district.center);
            if (center) {
                const level = district.level || '';
                let zoom = 12;
                if (level === 'province') zoom = 7;
                else if (level === 'city') zoom = 10;
                else if (level === 'district') zoom = 12;
                map.setZoomAndCenter(zoom, center);
            }
        }

        if (district.polyline && district.polyline.length > 0) {
            drawFencePolygon(district);
        } else {
            console.warn('未找到边界数据, district:', district);
            const level = district.level || '';
            if (level === 'street') {
                showToast('街道/乡镇级别不支持绘制围栏（高德API不提供该级别边界数据）', 'error');
            } else {
                showToast('未找到该区域的边界数据', 'error');
            }
        }
    } catch (error) {
        safeHideLoading();
        showToast(error.message || '获取行政区数据失败', 'error');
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
        showToast('请输入搜索关键词', 'error');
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
            showToast('未找到该行政区域', 'error');
            return;
        }

        const district = data.districts[0];

        if (district.center) {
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
        }

        if (district.polyline && district.polyline.length > 0) {
            drawFencePolygon(district);
        } else {
            console.warn('未找到边界数据, district:', district);
            const level = district.level || '';
            if (level === 'street') {
                showToast('街道/乡镇级别不支持绘制围栏（高德API不提供该级别边界数据）', 'error');
            } else {
                showToast('未找到该区域的边界数据', 'error');
            }
        }
    } catch (error) {
        safeHideLoading();
        showToast(error.message || '搜索失败', 'error');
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

function drawFencePolygon(district) {
    clearFence();

    const polylineData = district.polyline;
    if (!polylineData || polylineData.length === 0) {
        showToast('没有边界数据可绘制', 'error');
        return;
    }

    const allPaths = [];

    const polylineStr = Array.isArray(polylineData) ? polylineData.join('|') : polylineData;
    const paths = parsePolyline(polylineStr);
    if (paths.length > 0) {
        allPaths.push(...paths);
    }

    if (allPaths.length === 0) {
        showToast('边界数据解析失败', 'error');
        return;
    }

    const polygons = [];
    const allCoordinates = [];

    allPaths.forEach((path) => {
        if (path.length < 3) return;

        allCoordinates.push(...path);

        const polygon = new AMap.Polygon({
            path: path,
            strokeColor: '#1890ff',
            strokeWeight: 3,
            strokeOpacity: 0.8,
            fillColor: '#1890ff',
            fillOpacity: 0.15,
            zIndex: 50
        });

        polygon.on('click', (e) => {
            showFenceInfo(e.lnglat, district);
        });

        polygons.push(polygon);
    });

    if (polygons.length > 0) {
        map.add(polygons);
        currentFencePolygons = polygons;
        map.setFitView(polygons, false, [60, 60, 60, 60]);
        printFenceCoordinates(district, allPaths);
        showToast(`已显示 "${district.name}" 围栏`, 'success');
    } else {
        showToast('围栏绘制失败', 'error');
    }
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

function showFenceInfo(lnglat, district) {
    const infoWindow = new AMap.InfoWindow({
        content: `<div class="info-window-content">
            <div class="info-window-title">${district.name || '未知区域'}</div>
            <div class="info-window-detail">
                <div>行政区编码: ${district.adcode || '-'}</div>
                <div>区域级别: ${district.level || '-'}</div>
                <div>边界数量: ${district.polyline ? district.polyline.length : 0} 个</div>
            </div>
            <div style="margin-top:8px;font-size:11px;color:#999;">坐标已输出到控制台</div>
        </div>`,
        offset: new AMap.Pixel(0, -30)
    });
    infoWindow.open(map, lnglat);
}

function printFenceCoordinates(district, allPaths) {
    const boundaries = allPaths.map((path, index) => ({
        boundaryIndex: index + 1,
        pointCount: path.length,
        coordinates: path
    }));

    console.log('电子围栏:', district.name, `(${district.adcode}, ${district.level})`, `共${boundaries.length}个边界,`, `总计${boundaries.reduce((s, b) => s + b.pointCount, 0)}个坐标点`);
    console.log('围栏坐标数据:', {
        name: district.name,
        adcode: district.adcode,
        level: district.level,
        center: district.center,
        boundaries: boundaries
    });
}
