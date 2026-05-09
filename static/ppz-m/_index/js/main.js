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

let currentStep = 1;
let orderData = {
    depart_date: null,
    depart_time: null,
    time_type: 1,
    time_flex: 30
};

let timePickerState = {
    dateIndex: 0,
    hourIndex: 0,
    minuteIndex: 0,
    dateList: [],
    hourList: [],
    minuteList: []
};

let flexTempValue = 30;

async function initPage() {
    const data = await SessionData.fetch(['ppz_user']);
    renderTabNav('ride', checkIsDriver(data.ppz_user));

    document.getElementById('startRow').addEventListener('click', function() {
        openAddressPicker('start');
    });
    document.getElementById('destRow').addEventListener('click', function() {
        openAddressPicker('dest');
    });
    document.getElementById('btnNextStep1').addEventListener('click', function() {
        goToStep(2);
    });
    document.getElementById('btnPrevStep2').addEventListener('click', function() {
        goToStep(1);
    });
    document.getElementById('btnNextStep2').addEventListener('click', function() {
        showToast('下一步开发中', { type: 'info' });
    });
    document.getElementById('addressPickerOverlay').addEventListener('click', function(e) {
        if (e.target === this) closeAddressPicker();
    });
    document.getElementById('mapSelectBtn').addEventListener('click', function() {
        openMapPicker();
    });

    document.querySelectorAll('.time-type-btn').forEach(function(btn) {
        btn.addEventListener('click', function() {
            setTimeType(parseInt(this.dataset.type));
        });
    });
    document.getElementById('timeRow').addEventListener('click', function() {
        openTimePicker();
    });
    document.getElementById('flexRow').addEventListener('click', function() {
        openFlexPicker();
    });

    document.getElementById('timePickerOverlay').addEventListener('click', function(e) {
        if (e.target === this) closeTimePicker();
    });
    document.getElementById('timePickerCancel').addEventListener('click', function() {
        closeTimePicker();
    });
    document.getElementById('timePickerConfirm').addEventListener('click', function() {
        confirmTimePicker();
    });

    document.getElementById('flexPickerOverlay').addEventListener('click', function(e) {
        if (e.target === this) closeFlexPicker();
    });
    document.getElementById('flexPickerCancel').addEventListener('click', function() {
        closeFlexPicker();
    });
    document.querySelectorAll('.flex-btn').forEach(function(btn) {
        btn.addEventListener('click', function() {
            selectFlex(parseInt(this.dataset.value));
        });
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

        updateStep1Card();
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

function goToStep(step) {
    currentStep = step;
    document.getElementById('step1Card').classList.toggle('hidden', step !== 1);
    document.getElementById('step2Card').classList.toggle('hidden', step !== 2);

    if (step === 2) {
        updateStep2Card();
    }
}

function updateStep1Card() {
    var startText = document.getElementById('startText');
    var startClear = document.getElementById('startClear');
    var destText = document.getElementById('destText');
    var destClear = document.getElementById('destClear');
    var btnNext = document.getElementById('btnNextStep1');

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

function updateStep2Card() {
    var timeValue = document.getElementById('timeValue');
    var flexValue = document.getElementById('flexValue');
    var flexLabel = document.getElementById('flexLabel');
    var btnNext = document.getElementById('btnNextStep2');

    if (orderData.depart_date && orderData.depart_time) {
        timeValue.textContent = formatTimeDisplay(orderData.depart_date, orderData.depart_time);
        timeValue.classList.remove('placeholder');
    } else {
        timeValue.textContent = '请选择时间';
        timeValue.classList.add('placeholder');
    }

    flexLabel.textContent = orderData.time_type === 1 ? '最多等' : '可提前';
    flexValue.textContent = orderData.time_flex === 60 ? '1小时' : orderData.time_flex + '分钟';

    btnNext.disabled = !(orderData.depart_date && orderData.depart_time);
}

window.clearStart = function() {
    selectedStart = null;
    updateStep1Card();
};

window.clearDest = function() {
    selectedDest = null;
    updateStep1Card();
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
    updateStep1Card();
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
    updateStep1Card();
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

        updateStep1Card();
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

function setTimeType(type) {
    orderData.time_type = type;

    document.querySelectorAll('.time-type-btn').forEach(function(btn) {
        btn.classList.toggle('time-type-active', parseInt(btn.dataset.type) === type);
    });

    document.getElementById('timePickerTitle').textContent = type === 1 ? '选择出发时间' : '选择到达时间';
    document.getElementById('flexPickerLabel').textContent = type === 1 ? '最多等' : '可提前';

    updateStep2Card();
}

function generateDateList() {
    var list = [];
    var today = new Date();
    var weekdayNames = ['周日', '周一', '周二', '周三', '周四', '周五', '周六'];

    for (var i = 0; i < 7; i++) {
        var date = new Date(today);
        date.setDate(today.getDate() + i);

        var label;
        if (i === 0) {
            label = '今天';
        } else if (i === 1) {
            label = '明天';
        } else if (i === 2) {
            label = '后天';
        } else {
            label = weekdayNames[date.getDay()];
        }

        var value = date.getFullYear() + '-' +
            String(date.getMonth() + 1).padStart(2, '0') + '-' +
            String(date.getDate()).padStart(2, '0');

        var subLabel = (date.getMonth() + 1) + '月' + date.getDate() + '日';

        list.push({ value: value, label: label, subLabel: subLabel });
    }

    return list;
}

function generateHourList() {
    var list = [];
    for (var i = 0; i < 24; i++) {
        list.push({ value: String(i).padStart(2, '0'), label: String(i).padStart(2, '0') + '时' });
    }
    return list;
}

function generateMinuteList() {
    var list = [];
    for (var i = 0; i < 60; i++) {
        list.push({ value: String(i).padStart(2, '0'), label: String(i).padStart(2, '0') + '分' });
    }
    return list;
}

function openTimePicker() {
    timePickerState.dateList = generateDateList();
    timePickerState.hourList = generateHourList();
    timePickerState.minuteList = generateMinuteList();

    if (orderData.depart_date && orderData.depart_time) {
        var parts = orderData.depart_time.split(':');
        var hour = parts[0] || '14';
        var minute = parts[1] || '00';

        timePickerState.dateIndex = timePickerState.dateList.findIndex(function(d) {
            return d.value === orderData.depart_date;
        });
        if (timePickerState.dateIndex < 0) timePickerState.dateIndex = 0;

        timePickerState.hourIndex = parseInt(hour, 10);
        timePickerState.minuteIndex = parseInt(minute, 10);
    } else {
        var now = new Date();
        timePickerState.dateIndex = 0;
        timePickerState.hourIndex = Math.min(now.getHours() + 1, 23);
        timePickerState.minuteIndex = 0;
    }

    renderTimePicker();
    document.getElementById('timePickerOverlay').classList.add('show');
    document.body.style.overflow = 'hidden';
}

function closeTimePicker() {
    document.getElementById('timePickerOverlay').classList.remove('show');
    document.body.style.overflow = '';
}

function renderTimePicker() {
    var itemHeight = 44;

    var dateWheel = document.getElementById('dateWheel');
    var dateHtml = '<div style="height:' + (2 * itemHeight) + 'px"></div>';
    timePickerState.dateList.forEach(function(item, index) {
        dateHtml += '<div class="time-picker-wheel-item" data-index="' + index + '">' +
            '<div class="time-item-main">' + item.label + '</div>' +
            '<div class="time-item-sub">' + item.subLabel + '</div>' +
        '</div>';
    });
    dateHtml += '<div style="height:' + (2 * itemHeight) + 'px"></div>';
    dateWheel.innerHTML = dateHtml;
    dateWheel.scrollTop = timePickerState.dateIndex * itemHeight;

    var hourWheel = document.getElementById('hourWheel');
    var hourHtml = '<div style="height:' + (2 * itemHeight) + 'px"></div>';
    timePickerState.hourList.forEach(function(item, index) {
        hourHtml += '<div class="time-picker-wheel-item" data-index="' + index + '">' +
            '<div class="time-item-main">' + item.label + '</div>' +
        '</div>';
    });
    hourHtml += '<div style="height:' + (2 * itemHeight) + 'px"></div>';
    hourWheel.innerHTML = hourHtml;
    hourWheel.scrollTop = timePickerState.hourIndex * itemHeight;

    var minuteWheel = document.getElementById('minuteWheel');
    var minuteHtml = '<div style="height:' + (2 * itemHeight) + 'px"></div>';
    timePickerState.minuteList.forEach(function(item, index) {
        minuteHtml += '<div class="time-picker-wheel-item" data-index="' + index + '">' +
            '<div class="time-item-main">' + item.label + '</div>' +
        '</div>';
    });
    minuteHtml += '<div style="height:' + (2 * itemHeight) + 'px"></div>';
    minuteWheel.innerHTML = minuteHtml;
    minuteWheel.scrollTop = timePickerState.minuteIndex * itemHeight;

    updateWheelHighlight(dateWheel, timePickerState.dateIndex);
    updateWheelHighlight(hourWheel, timePickerState.hourIndex);
    updateWheelHighlight(minuteWheel, timePickerState.minuteIndex);

    setupWheelEvents(dateWheel, 'date');
    setupWheelEvents(hourWheel, 'hour');
    setupWheelEvents(minuteWheel, 'minute');
}

function updateWheelHighlight(wheel, centerIndex) {
    var items = wheel.querySelectorAll('.time-picker-wheel-item');
    items.forEach(function(item, i) {
        var diff = Math.abs(i - centerIndex);
        item.classList.remove('selected', 'dimmed');
        if (diff === 0) {
            item.classList.add('selected');
        } else if (diff > 1) {
            item.classList.add('dimmed');
        }
    });
}

function setupWheelEvents(wheel, type) {
    var itemHeight = 44;
    var scrollTimer = null;
    var isTouching = false;

    function handleScroll() {
        if (scrollTimer) clearTimeout(scrollTimer);
        scrollTimer = setTimeout(function() {
            var scrollTop = wheel.scrollTop;
            var newIndex = Math.round(scrollTop / itemHeight);

            var maxIndex;
            if (type === 'date') {
                maxIndex = timePickerState.dateList.length - 1;
            } else if (type === 'hour') {
                maxIndex = timePickerState.hourList.length - 1;
            } else {
                maxIndex = timePickerState.minuteList.length - 1;
            }
            newIndex = Math.max(0, Math.min(maxIndex, newIndex));

            if (type === 'date' && newIndex !== timePickerState.dateIndex) {
                timePickerState.dateIndex = newIndex;
                updateWheelHighlight(wheel, newIndex);
            } else if (type === 'hour' && newIndex !== timePickerState.hourIndex) {
                timePickerState.hourIndex = newIndex;
                updateWheelHighlight(wheel, newIndex);
            } else if (type === 'minute' && newIndex !== timePickerState.minuteIndex) {
                timePickerState.minuteIndex = newIndex;
                updateWheelHighlight(wheel, newIndex);
            }

            if (!isTouching) {
                var targetScroll = newIndex * itemHeight;
                if (Math.abs(wheel.scrollTop - targetScroll) > 1) {
                    wheel.scrollTo({
                        top: targetScroll,
                        behavior: 'smooth'
                    });
                }
            }
        }, 50);
    }

    wheel.addEventListener('touchstart', function(e) {
        isTouching = true;
    }, { passive: true });

    wheel.addEventListener('touchend', function(e) {
        isTouching = false;
        handleScroll();
    }, { passive: true });

    wheel.addEventListener('scroll', handleScroll, { passive: true });

    wheel.addEventListener('click', function(e) {
        var item = e.target.closest('.time-picker-wheel-item');
        if (!item) return;
        var index = parseInt(item.dataset.index, 10);
        if (isNaN(index)) return;

        if (type === 'date') {
            timePickerState.dateIndex = index;
            updateWheelHighlight(wheel, index);
        } else if (type === 'hour') {
            timePickerState.hourIndex = index;
            updateWheelHighlight(wheel, index);
        } else if (type === 'minute') {
            timePickerState.minuteIndex = index;
            updateWheelHighlight(wheel, index);
        }

        wheel.scrollTo({
            top: index * itemHeight,
            behavior: 'smooth'
        });
    });
}

function confirmTimePicker() {
    var dateItem = timePickerState.dateList[timePickerState.dateIndex];
    var hourItem = timePickerState.hourList[timePickerState.hourIndex];
    var minuteItem = timePickerState.minuteList[timePickerState.minuteIndex];

    orderData.depart_date = dateItem.value;
    orderData.depart_time = hourItem.value + ':' + minuteItem.value;

    closeTimePicker();
    updateStep2Card();
}

function formatTimeDisplay(dateStr, timeStr) {
    var date = new Date(dateStr + 'T' + timeStr + ':00');
    var weekdayNames = ['周日', '周一', '周二', '周三', '周四', '周五', '周六'];
    var today = new Date();
    today.setHours(0, 0, 0, 0);
    var targetDate = new Date(dateStr);
    targetDate.setHours(0, 0, 0, 0);
    var diffDays = Math.floor((targetDate - today) / (1000 * 60 * 60 * 24));

    var dateLabel;
    if (diffDays === 0) {
        dateLabel = '今天';
    } else if (diffDays === 1) {
        dateLabel = '明天';
    } else if (diffDays === 2) {
        dateLabel = '后天';
    } else {
        dateLabel = weekdayNames[date.getDay()];
    }

    return dateLabel + ' ' + timeStr;
}

function openFlexPicker() {
    flexTempValue = orderData.time_flex;

    document.querySelectorAll('.flex-btn').forEach(function(btn) {
        btn.classList.toggle('flex-btn-active', parseInt(btn.dataset.value) === flexTempValue);
    });

    document.getElementById('flexPickerOverlay').classList.add('show');
}

function closeFlexPicker() {
    document.getElementById('flexPickerOverlay').classList.remove('show');
}

function selectFlex(value) {
    flexTempValue = value;

    document.querySelectorAll('.flex-btn').forEach(function(btn) {
        btn.classList.toggle('flex-btn-active', parseInt(btn.dataset.value) === value);
    });

    orderData.time_flex = value;
    closeFlexPicker();
    updateStep2Card();
}

document.addEventListener('DOMContentLoaded', initPage);
