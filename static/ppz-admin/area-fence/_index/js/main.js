import { Auth, PERMISSION } from '/static/common/auth.js';
import { showLoading, hideLoading, showToast } from '/static/common/ui.js';
import AMapLoader from 'https://cdn.jsdelivr.net/npm/@amap/amap-jsapi-loader@1.0.1/+esm';

let map = null;
let geolocation = null;
let currentFencePolygon = null;
let currentFenceData = null;

let provinceSelect = null;
let citySelect = null;
let districtSelect = null;

let currentProvinceCode = '';
let currentCityCode = '';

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
    if (loadingCounter === 1) {
        showLoading();
    }
}

function safeHideLoading() {
    loadingCounter--;
    if (loadingCounter <= 0) {
        loadingCounter = 0;
        hideLoading();
    }
}

document.addEventListener('DOMContentLoaded', () => {
    if (!Auth.requirePermission(PERMISSION.ADMIN)) {
        return;
    }
    initPage();
});

function initPage() {
    provinceSelect = document.getElementById('provinceSelect');
    citySelect = document.getElementById('citySelect');
    districtSelect = document.getElementById('districtSelect');

    loadGaodeMapKey();
    bindEvents();
}

function bindEvents() {
    const searchBtn = document.getElementById('searchBtn');
    const searchInput = document.getElementById('searchInput');

    searchBtn.addEventListener('click', () => {
        const keyword = searchInput.value.trim();
        if (keyword) {
            searchDistrictByBackend(keyword);
        } else {
            showToast('请输入搜索关键词', 'error');
        }
    });

    searchInput.addEventListener('keypress', (e) => {
        if (e.key === 'Enter') {
            searchBtn.click();
        }
    });

    provinceSelect.addEventListener('change', onProvinceChange);
    citySelect.addEventListener('change', onCityChange);
    districtSelect.addEventListener('change', onDistrictChange);
}

async function loadGaodeMapKey() {
    safeShowLoading();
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
            plugins: ['AMap.Geolocation', 'AMap.Scale']
        });
        initMap();
    } catch (error) {
        safeHideLoading();
        showToast('加载地图脚本失败', 'error');
        console.error('加载地图脚本失败:', error);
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

    geolocation = new AMap.Geolocation({
        enableHighAccuracy: true,
        timeout: 10000,
        buttonPosition: 'RB',
        buttonOffset: new AMap.Pixel(10, 20),
        zoomToAccuracy: false,
        showCircle: true,
        showMarker: true
    });

    const scale = new AMap.Scale({
        position: 'LB'
    });
    map.addControl(scale);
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

    currentProvinceCode = provinceCode;
    currentCityCode = '';

    if (!provinceCode) {
        citySelect.disabled = true;
        districtSelect.disabled = true;
        return;
    }

    citySelect.disabled = false;
    loadSubDistrictsByBackend(provinceName, 'city', citySelect, 'province');
}

function onCityChange() {
    const cityCode = citySelect.value;
    const cityName = citySelect.options[citySelect.selectedIndex]?.dataset?.name || '';

    resetSelect(districtSelect, '请选择区县');

    currentCityCode = cityCode;

    if (!cityCode) {
        districtSelect.disabled = true;
        return;
    }

    districtSelect.disabled = false;
    loadSubDistrictsByBackend(cityName, 'district', districtSelect, 'city');
}

function onDistrictChange() {
    const districtCode = districtSelect.value;
    const districtName = districtSelect.options[districtSelect.selectedIndex]?.dataset?.name || '';

    if (!districtCode) {
        return;
    }

    searchDistrictByBackend(districtName);
}

function resetSelect(select, placeholder) {
    select.innerHTML = `<option value="">${placeholder}</option>`;
    select.disabled = true;
}

function getCurrentFilterCode() {
    if (currentCityCode) {
        return currentCityCode;
    }
    if (currentProvinceCode) {
        return currentProvinceCode;
    }
    return '';
}

async function loadSubDistrictsByBackend(keyword, level, selectElement, currentLevel) {
    safeShowLoading();
    
    try {
        const result = await Auth.fetchApi('/ppz/ppz_map', 'searchDistrict', {
            keyword: keyword,
            level: level,
            subdistrict: 1,
            extensions: 'all'
        });
        
        safeHideLoading();
        
        console.log('选择行政区响应:', result);
        
        const data = result.data;
        if (data && data.districts && data.districts.length > 0) {
            const district = data.districts[0];
            const subDistricts = district.districts || [];

            if (district.center) {
                const center = parseCenter(district.center);
                if (center) {
                    let zoom = 10;
                    if (currentLevel === 'province') {
                        zoom = 7;
                    } else if (currentLevel === 'city') {
                        zoom = 10;
                    }
                    map.setZoomAndCenter(zoom, center);
                }
            }

            if (district.boundaries && district.boundaries.length > 0) {
                console.log('找到边界数据，数量:', district.boundaries.length);
                drawFencePolygon(district);
            } else {
                console.warn('未找到边界数据，district.boundaries:', district.boundaries);
            }

            if (subDistricts.length > 0) {
                subDistricts.forEach(sub => {
                    const option = document.createElement('option');
                    option.value = sub.adcode;
                    option.textContent = sub.name;
                    option.dataset.name = sub.name;
                    option.dataset.center = sub.center;
                    selectElement.appendChild(option);
                });
                selectElement.disabled = false;
            } else {
                const option = document.createElement('option');
                option.value = district.adcode;
                option.textContent = district.name;
                option.dataset.name = district.name;
                option.dataset.center = district.center;
                selectElement.appendChild(option);
                selectElement.disabled = false;
            }
        } else {
            console.warn('获取下级行政区失败: 无数据');
            showToast('获取行政区数据失败', 'error');
        }
    } catch (error) {
        safeHideLoading();
        console.error('获取下级行政区失败:', error);
        showToast(error.message || '获取行政区数据失败', 'error');
    }
}

function locateCurrentPosition() {
    if (!geolocation) {
        return;
    }

    geolocation.getCurrentPosition((status, result) => {
        if (status === 'complete') {
            const position = result.position;
            
            console.log('定位成功:', {
                lng: position.lng,
                lat: position.lat
            });

            map.setZoomAndCenter(12, position);
            showToast('已定位到当前位置', 'info');
        } else {
            console.warn('定位失败:', result.message);
            showToast('定位失败，将使用默认位置', 'error');
            map.setZoomAndCenter(10, [116.397428, 39.90923]);
        }
    });
}

async function searchDistrictByBackend(keyword) {
    if (!keyword) {
        showToast('请输入搜索关键词', 'error');
        return;
    }

    safeShowLoading();
    
    try {
        const requestBody = {
            keyword: keyword,
            level: 'district',
            subdistrict: 0,
            extensions: 'all'
        };

        const filterCode = getCurrentFilterCode();
        if (filterCode) {
            requestBody.filter = filterCode;
        }
        
        console.log('搜索行政区请求:', requestBody);
        
        const result = await Auth.fetchApi('/ppz/ppz_map', 'searchDistrict', requestBody);
        
        safeHideLoading();
        
        console.log('搜索行政区响应:', result);
        
        const data = result.data;
        if (data && data.districts && data.districts.length > 0) {
            const district = data.districts[0];
            
            console.log('搜索到行政区域:', district);
            
            if (district.center) {
                const center = parseCenter(district.center);
                const level = district.level || 'district';
                let zoom = 10;
                
                switch (level) {
                    case 'country':
                        zoom = 4;
                        break;
                    case 'province':
                        zoom = 7;
                        break;
                    case 'city':
                        zoom = 10;
                        break;
                    case 'district':
                        zoom = 12;
                        break;
                    case 'street':
                        zoom = 14;
                        break;
                }
                
                if (center) {
                    map.setZoomAndCenter(zoom, center);
                }
            }
            
            if (district.boundaries && district.boundaries.length > 0) {
                console.log('找到边界数据，数量:', district.boundaries.length);
                drawFencePolygon(district);
            } else {
                console.warn('未找到边界数据，district.boundaries:', district.boundaries);
                showToast('未找到该区域的边界数据', 'error');
            }
        } else {
            console.warn('搜索行政区域失败: 无数据, data:', data);
            showToast('未找到该行政区域', 'error');
        }
    } catch (error) {
        safeHideLoading();
        console.error('搜索行政区域失败:', error);
        showToast(error.message || '搜索失败', 'error');
    }
}

function parseCenter(center) {
    if (!center) return null;
    
    if (Array.isArray(center)) {
        return center;
    }
    
    if (typeof center === 'string') {
        const parts = center.split(',');
        if (parts.length === 2) {
            const lng = parseFloat(parts[0]);
            const lat = parseFloat(parts[1]);
            if (!isNaN(lng) && !isNaN(lat)) {
                return [lng, lat];
            }
        }
    }
    
    return null;
}

function drawFencePolygon(district) {
    if (currentFencePolygon) {
        if (Array.isArray(currentFencePolygon)) {
            map.remove(currentFencePolygon);
        } else {
            map.remove([currentFencePolygon]);
        }
        currentFencePolygon = null;
    }

    currentFenceData = {
        name: district.name,
        adcode: district.adcode,
        center: district.center,
        level: district.level,
        boundaries: district.boundaries
    };

    const polygons = [];
    const allCoordinates = [];

    console.log('开始绘制围栏，boundaries:', district.boundaries);

    if (!district.boundaries || district.boundaries.length === 0) {
        console.warn('没有边界数据可绘制');
        showToast('没有边界数据可绘制', 'error');
        return;
    }

    district.boundaries.forEach((boundary, index) => {
        const path = parseBoundaryPath(boundary);
        
        if (path.length > 0) {
            console.log(`边界 ${index + 1}: ${path.length} 个点`);
            allCoordinates.push(...path);
            
            const polygon = new AMap.Polygon({
                path: path,
                strokeColor: '#1890ff',
                strokeWeight: 3,
                strokeOpacity: 0.8,
                fillColor: '#1890ff',
                fillOpacity: 0.2,
                zIndex: 50
            });

            polygon.on('click', (e) => {
                showFenceInfo(e.lnglat, district);
            });

            polygons.push(polygon);
        } else {
            console.warn(`边界 ${index + 1} 解析失败，原始数据:`, boundary);
        }
    });

    if (polygons.length > 0) {
        map.add(polygons);
        currentFencePolygon = polygons;
        
        printFenceCoordinates(district);
        
        showToast(`已显示 "${district.name}" 围栏`, 'success');

        if (allCoordinates.length > 0) {
            map.setFitView(polygons, false, [100, 100, 100, 100]);
        }
    } else {
        console.warn('没有成功创建任何多边形');
        showToast('围栏绘制失败', 'error');
    }
}

function parseBoundaryPath(boundary) {
    if (!boundary) return [];
    
    if (Array.isArray(boundary)) {
        if (boundary.length > 0 && Array.isArray(boundary[0])) {
            const flatPath = [];
            boundary.forEach(subPath => {
                if (Array.isArray(subPath)) {
                    flatPath.push(...subPath);
                }
            });
            return flatPath;
        }
        if (boundary.length > 0 && typeof boundary[0] === 'number') {
            return boundary;
        }
        if (boundary.length > 0 && typeof boundary[0] === 'string') {
            const path = [];
            boundary.forEach(coordStr => {
                const parts = coordStr.split(',');
                if (parts.length === 2) {
                    const lng = parseFloat(parts[0]);
                    const lat = parseFloat(parts[1]);
                    if (!isNaN(lng) && !isNaN(lat)) {
                        path.push([lng, lat]);
                    }
                }
            });
            return path;
        }
        return boundary;
    }

    if (typeof boundary === 'string') {
        const path = [];
        const coords = boundary.split(';');
        
        coords.forEach(coord => {
            const parts = coord.split(',');
            if (parts.length === 2) {
                const lng = parseFloat(parts[0]);
                const lat = parseFloat(parts[1]);
                if (!isNaN(lng) && !isNaN(lat)) {
                    path.push([lng, lat]);
                }
            }
        });

        return path;
    }

    return [];
}

function printFenceCoordinates(district) {
    console.log('========================================');
    console.log('电子围栏坐标信息:');
    console.log('========================================');
    console.log('区域名称:', district.name);
    console.log('行政区编码:', district.adcode);
    console.log('区域级别:', district.level);
    console.log('中心点:', district.center);
    console.log('----------------------------------------');
    
    const allCoordinates = [];
    
    district.boundaries.forEach((boundary, boundaryIndex) => {
        const path = parseBoundaryPath(boundary);
        
        console.log(`边界 ${boundaryIndex + 1}: 共 ${path.length} 个坐标点`);
        
        path.forEach((coord, coordIndex) => {
            console.log(`  [${coordIndex}]: lng=${coord[0].toFixed(6)}, lat=${coord[1].toFixed(6)}`);
        });
        
        allCoordinates.push({
            boundaryIndex: boundaryIndex + 1,
            coordinates: path
        });
    });
    
    console.log('----------------------------------------');
    console.log('完整坐标数据 (JSON格式):');
    console.log(JSON.stringify({
        name: district.name,
        adcode: district.adcode,
        level: district.level,
        center: district.center,
        boundaries: allCoordinates
    }, null, 2));
    console.log('========================================');
}

function showFenceInfo(lnglat, district) {
    const infoWindow = new AMap.InfoWindow({
        content: createFenceInfoContent(district),
        offset: new AMap.Pixel(0, -30)
    });
    infoWindow.open(map, lnglat);
}

function createFenceInfoContent(district) {
    const boundariesCount = district.boundaries ? district.boundaries.length : 0;
    
    return `
        <div class="info-window-content">
            <div class="info-window-title">${district.name || '未知区域'}</div>
            <div class="info-window-detail">
                <div><strong>行政区编码:</strong> ${district.adcode || '-'}</div>
                <div><strong>区域级别:</strong> ${district.level || '-'}</div>
                <div><strong>边界数量:</strong> ${boundariesCount} 个</div>
            </div>
            <div style="margin-top: 8px; font-size: 11px; color: #999;">
                坐标已输出到控制台，请查看开发者工具
            </div>
        </div>
    `;
}

function clearFence() {
    if (currentFencePolygon) {
        if (Array.isArray(currentFencePolygon)) {
            map.remove(currentFencePolygon);
        } else {
            map.remove([currentFencePolygon]);
        }
        currentFencePolygon = null;
    }
    currentFenceData = null;
}

window.clearFence = clearFence;
