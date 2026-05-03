import { Auth } from '/static/common/auth.js';
import { showLoading, hideLoading, showToast } from '/static/common/ui.js';
import { getUrlParam } from '/static/ppz-m/_index/js/utils.js';

let isEditMode = false;
let currentAuditId = null;
let currentCarId = null;
let currentPlateType = 'blue';

function initPage() {
    if (!Auth.isAuthenticated()) {
        window.location.href = '/static/ppz-m/profile/';
        return;
    }

    currentAuditId = getUrlParam('audit_id');
    currentCarId = getUrlParam('car_id');

    if (currentAuditId || currentCarId) {
        isEditMode = true;
        document.getElementById('pageTitle').textContent = '编辑车辆';
        loadCarDetail();
    }

    initPlateNumberInputs();
    setupEventListeners();
}

function initPlateNumberInputs() {
    const inputsContainer = document.getElementById('plateNumberInputs');
    renderPlateNumberInputs(5);
    
    const plateTypeOptions = document.querySelectorAll('.plate-type-option');
    plateTypeOptions.forEach(option => {
        option.addEventListener('click', function() {
            plateTypeOptions.forEach(opt => opt.classList.remove('active'));
            this.classList.add('active');
            const radio = this.querySelector('input[type="radio"]');
            if (radio) radio.checked = true;
            
            const type = this.dataset.type;
            currentPlateType = type;
            const count = type === 'blue' ? 5 : 6;
            renderPlateNumberInputs(count);
        });
    });
}

function renderPlateNumberInputs(count) {
    const inputsContainer = document.getElementById('plateNumberInputs');
    let html = '';
    
    for (let i = 0; i < count; i++) {
        html += `
            <div class="plate-input-box">
                <input type="text" class="plate-char-input" maxlength="1" 
                       data-index="${i}" placeholder="${i + 1}">
            </div>
        `;
    }
    
    inputsContainer.innerHTML = html;
    
    const charInputs = document.querySelectorAll('.plate-char-input');
    charInputs.forEach((input, index) => {
        input.addEventListener('input', function(e) {
            this.value = this.value.toUpperCase();
            if (this.value.length === 1 && index < charInputs.length - 1) {
                charInputs[index + 1].focus();
            }
        });
        
        input.addEventListener('keydown', function(e) {
            if (e.key === 'Backspace' && this.value === '' && index > 0) {
                charInputs[index - 1].focus();
            }
        });
    });
}

function getPlateNumber() {
    const province = document.getElementById('plateProvince').value;
    const city = document.getElementById('plateCity').value;
    const charInputs = document.querySelectorAll('.plate-char-input');
    
    let plateNumber = '';
    charInputs.forEach(input => {
        plateNumber += input.value;
    });
    
    return province + city + plateNumber;
}

function setPlateNumber(plateNumber) {
    if (!plateNumber || plateNumber.length < 2) {
        return;
    }
    
    const province = plateNumber.charAt(0);
    const city = plateNumber.charAt(1);
    const rest = plateNumber.substring(2);
    
    document.getElementById('plateProvince').value = province;
    document.getElementById('plateCity').value = city;
    
    const type = rest.length === 5 ? 'blue' : 'green';
    currentPlateType = type;
    renderPlateNumberInputs(rest.length === 5 ? 5 : 6);
    
    const plateTypeOptions = document.querySelectorAll('.plate-type-option');
    plateTypeOptions.forEach(option => {
        const radio = option.querySelector('input[type="radio"]');
        if (option.dataset.type === type) {
            option.classList.add('active');
            if (radio) radio.checked = true;
        } else {
            option.classList.remove('active');
            if (radio) radio.checked = false;
        }
    });
    
    const charInputs = document.querySelectorAll('.plate-char-input');
    for (let i = 0; i < charInputs.length && i < rest.length; i++) {
        charInputs[i].value = rest.charAt(i).toUpperCase();
    }
}

function fillFormWithCarData(car) {
    const auditData = car.audit_data || car;

    document.getElementById('carModel').value = auditData.car_model || car.car_model || '';
    document.getElementById('licensePhoto').value = auditData.license_photo || car.license_photo || '';
    document.getElementById('driverPhoto').value = auditData.driver_photo || car.driver_photo || '';
    document.getElementById('seats').value = auditData.seats || car.seats || '';
    document.getElementById('carPhoto').value = auditData.car_photo || car.car_photo || '';
    document.getElementById('description').value = auditData.description || car.description || '';
    
    if (auditData.car_color || car.car_color) {
        document.getElementById('carColor').value = auditData.car_color || car.car_color;
    }
    
    if (auditData.plate_number || car.plate_number) {
        setPlateNumber(auditData.plate_number || car.plate_number);
    }
}

function setupEventListeners() {
    const addCarForm = document.getElementById('addCarForm');
    if (addCarForm) {
        addCarForm.addEventListener('submit', handleSubmit);
    }
}

function validateForm() {
    const carModel = document.getElementById('carModel').value.trim();
    const plateNumber = getPlateNumber();
    const carColor = document.getElementById('carColor').value;
    const licensePhoto = document.getElementById('licensePhoto').value.trim();
    const driverPhoto = document.getElementById('driverPhoto').value.trim();
    const seats = parseInt(document.getElementById('seats').value);
    const carPhoto = document.getElementById('carPhoto').value.trim();
    const description = document.getElementById('description').value.trim();

    if (!carModel) {
        showToast('请输入车辆型号', { type: 'error' });
        return null;
    }
    
    const province = document.getElementById('plateProvince').value;
    const city = document.getElementById('plateCity').value;
    
    if (!province) {
        showToast('请选择车牌省份', { type: 'error' });
        return null;
    }
    if (!city) {
        showToast('请选择车牌城市代码', { type: 'error' });
        return null;
    }
    
    const charInputs = document.querySelectorAll('.plate-char-input');
    let hasEmpty = false;
    charInputs.forEach(input => {
        if (!input.value) {
            hasEmpty = true;
        }
    });
    
    if (hasEmpty) {
        showToast('请输入完整的车牌号', { type: 'error' });
        return null;
    }
    
    const expectedLength = currentPlateType === 'blue' ? 7 : 8;
    if (plateNumber.length !== expectedLength) {
        showToast(`车牌号格式不正确，应为${expectedLength}位字符`, { type: 'error' });
        return null;
    }
    
    if (!carColor) {
        showToast('请选择车辆颜色', { type: 'error' });
        return null;
    }
    
    if (!licensePhoto) {
        showToast('请输入行驶证照片URL', { type: 'error' });
        return null;
    }
    if (!driverPhoto) {
        showToast('请输入驾驶证照片URL', { type: 'error' });
        return null;
    }
    if (!seats || seats <= 0) {
        showToast('请输入有效的座位数', { type: 'error' });
        return null;
    }
    if (!carPhoto) {
        showToast('请输入车辆照片URL', { type: 'error' });
        return null;
    }
    if (!description) {
        showToast('请输入车辆简介', { type: 'error' });
        return null;
    }

    return {
        carModel,
        plateNumber,
        carColor,
        licensePhoto,
        driverPhoto,
        seats,
        carPhoto,
        description
    };
}

async function handleSubmit(e) {
    e.preventDefault();

    const data = validateForm();
    if (!data) {
        return false;
    }

    showLoading();

    try {
        if (isEditMode) {
            const editParams = {
                car_model: data.carModel,
                plate_number: data.plateNumber,
                car_color: data.carColor,
                license_photo: data.licensePhoto,
                driver_photo: data.driverPhoto,
                seats: data.seats,
                car_photo: data.carPhoto,
                description: data.description
            };

            if (currentAuditId) {
                editParams.audit_id = parseInt(currentAuditId);
            }
            if (currentCarId) {
                editParams.car_id = parseInt(currentCarId);
            }

            await Auth.fetchApi('/ppz', 'editMyCar', editParams);
            showToast('提交成功，等待审核', { type: 'success' });
        } else {
            await Auth.fetchApi('/ppz', 'addMyCar', {
                car_model: data.carModel,
                plate_number: data.plateNumber,
                car_color: data.carColor,
                license_photo: data.licensePhoto,
                driver_photo: data.driverPhoto,
                seats: data.seats,
                car_photo: data.carPhoto,
                description: data.description
            });
            showToast('提交成功，等待审核', { type: 'success' });
        }

        goBackToCarManagement();
    } catch (error) {
        console.error('提交车辆信息失败:', error);
        showToast(error.message || '提交失败', { type: 'error' });
    } finally {
        hideLoading();
    }

    return false;
}

async function loadCarDetail() {
    showLoading();

    try {
        const params = {};
        if (currentAuditId) {
            params.audit_id = parseInt(currentAuditId);
        }
        if (currentCarId) {
            params.car_id = parseInt(currentCarId);
        }

        const result = await Auth.fetchApi('/ppz', 'getMyCarDetail', params);
        const data = result.data;
        if (data && data.car) {
            fillFormWithCarData(data.car);
        }
    } catch (error) {
        console.error('加载车辆详情失败:', error);
        showToast(error.message || '加载车辆详情失败', { type: 'error' });
    } finally {
        hideLoading();
    }
}

function goBackToCarManagement() {
    window.location.href = '../';
}

document.addEventListener('DOMContentLoaded', initPage);

window.goBackToCarManagement = goBackToCarManagement;
window.handleSubmit = handleSubmit;
