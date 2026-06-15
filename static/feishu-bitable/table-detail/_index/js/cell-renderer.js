import { escapeHtml } from '/static/_common/ui.js';

// 关联记录查找表：record_id -> 主键字段显示文本
let relationRecordLookup = {};

// 设置关联记录查找表
export function setRelationRecordLookup(lookup) {
    relationRecordLookup = lookup || {};
}

// 获取关联记录查找表
export function getRelationRecordLookup() {
    return relationRecordLookup;
}

const MAX_TEXT_LENGTH = 100;
const RELATION_TAG_STYLE = Object.freeze({
    background: '#E8E9E9',
    border: '#E8E9E9',
    color: '#4b5563',
});
const FEISHU_OPTION_COLOR_MAP = Object.freeze({
    0: { background: '#E0E9FF', border: '#E0E9FF', color: '#1f3f8f' },
    1: { background: '#FEE7CD', border: '#FEE7CD', color: '#8a4b14' },
    2: { background: '#CAEFFC', border: '#CAEFFC', color: '#0f5f7a' },
    3: { background: '#FBEDC2', border: '#FBEDC2', color: '#8a4b14' },
    4: { background: '#C4F2EC', border: '#C4F2EC', color: '#0f5f57' },
    5: { background: '#FEE3E1', border: '#FEE3E1', color: '#9f2d2a' },
    6: { background: '#EFE5FE', border: '#EFE5FE', color: '#6d28d9' },
    7: null,
    8: null,
    9: null,
    10: null,
    11: null,
    12: null,
    13: null,
    14: null,
    15: null,
    16: null,
    17: null,
    18: null,
    19: null,
    20: null,
    21: null,
    22: null,
    23: null,
    24: null,
    25: null,
    26: { background: '#35BD4A', border: '#35BD4A', color: '#ffffff' },
    27: null,
    28: null,
    29: null,
    30: null,
    31: null,
    32: null,
    33: null,
    34: null,
    35: null,
    36: null,
    37: null,
    38: null,
    39: null,
    40: { background: '#5083FB', border: '#5083FB', color: '#ffffff' },
    41: null,
    42: null,
    43: null,
    44: { background: '#BF2A27', border: '#BF2A27', color: '#ffffff' },
    45: null,
    46: null,
    47: null,
    48: null,
    49: null,
    50: null,
    51: null,
    52: null,
    53: null,
    54: null,
});
const FIELD_TYPES = Object.freeze({
    TEXT: 1,
    NUMBER: 2,
    SINGLE_SELECT: 3,
    MULTI_SELECT: 4,
    DATE: 5,
    CHECKBOX: 7,
    USER: 11,
    PHONE: 13,
    URL: 15,
    ATTACHMENT: 17,
    SINGLE_LINK: 18,
    LOOKUP: 19,
    FORMULA: 20,
    DUPLEX_LINK: 21,
    LOCATION: 22,
    GROUP_CHAT: 23,
    STAGE: 24,
    CREATED_TIME: 1001,
    MODIFIED_TIME: 1002,
    CREATED_USER: 1003,
    MODIFIED_USER: 1004,
    AUTO_NUMBER: 1005,
    BUTTON: 3001,
});
const OPTION_FIELD_TYPES = new Set([FIELD_TYPES.SINGLE_SELECT, FIELD_TYPES.MULTI_SELECT]);
const RELATION_FIELD_TYPES = new Set([FIELD_TYPES.SINGLE_LINK, FIELD_TYPES.DUPLEX_LINK]);
const PERSON_FIELD_TYPES = new Set([FIELD_TYPES.USER, FIELD_TYPES.CREATED_USER, FIELD_TYPES.MODIFIED_USER]);
const READ_ONLY_FIELD_TYPES = new Set([
    FIELD_TYPES.LOOKUP,
    FIELD_TYPES.FORMULA,
    FIELD_TYPES.STAGE,
    FIELD_TYPES.CREATED_TIME,
    FIELD_TYPES.MODIFIED_TIME,
    FIELD_TYPES.CREATED_USER,
    FIELD_TYPES.MODIFIED_USER,
    FIELD_TYPES.AUTO_NUMBER,
    FIELD_TYPES.BUTTON,
]);
const SUPPORTED_WRITEBACK_EDITOR_TYPES = new Set([
    'text',
    'single-select',
    'multi-select',
    'number',
    'datetime',
    'checkbox',
    'email',
    'tel',
    'url',
    'attachment',
    'relation-picker',
    'user-picker',
]);

export function renderCellValue(value, field = {}) {
    const normalized = normalizeCellValueForDisplay(value, field);
    return renderNormalizedCellValue(normalized);
}

export function renderAttachmentCards(items, options = {}) {
    const normalizedItems = normalizeAttachmentItemsForRender(items);
    if (normalizedItems.length === 0) {
        return '';
    }
    return `<span class="attachment-card-list">${normalizedItems.map((item, index) => renderAttachmentCard(item, { ...options, index })).join('')}</span>`;
}

export function renderPersonCards(items, options = {}) {
    const normalizedItems = normalizePersonItemsForRender(items);
    if (normalizedItems.length === 0) {
        return '';
    }
    return `<span class="person-card-list">${normalizedItems.map((item, index) => renderPersonCard(item, { ...options, index })).join('')}</span>`;
}

export function getPlainTextFromCellValue(value, field = {}) {
    return normalizeCellValueForDisplay(value, field).plainText;
}

export function getFieldCapabilities(field = {}) {
    const fieldType = getFieldType(field);
    const uiType = getFieldUiType(field);
    const property = field?.property || null;
    const isOptionField = OPTION_FIELD_TYPES.has(fieldType);
    const isNumericField = fieldType === FIELD_TYPES.NUMBER;
    const isDateField = fieldType === FIELD_TYPES.DATE || fieldType === FIELD_TYPES.CREATED_TIME || fieldType === FIELD_TYPES.MODIFIED_TIME;
    const isCheckboxField = fieldType === FIELD_TYPES.CHECKBOX || uiType === 'Checkbox';
    const isPersonField = PERSON_FIELD_TYPES.has(fieldType) || uiType === 'User';
    const isRelationField = RELATION_FIELD_TYPES.has(fieldType) || uiType === 'SingleLink' || uiType === 'DuplexLink';
    const isAttachmentField = fieldType === FIELD_TYPES.ATTACHMENT || uiType === 'Attachment';
    const isLinkField = fieldType === FIELD_TYPES.URL || uiType === 'Url';
    const isLocationField = fieldType === FIELD_TYPES.LOCATION || uiType === 'Location';
    const isComputedField = fieldType === FIELD_TYPES.LOOKUP || fieldType === FIELD_TYPES.FORMULA;
    const isReadOnlyField = READ_ONLY_FIELD_TYPES.has(fieldType);
    const editorType = resolveEditorType({
        fieldType,
        uiType,
        isOptionField,
        isNumericField,
        isDateField,
        isCheckboxField,
        isPersonField,
        isRelationField,
        isAttachmentField,
        isLinkField,
        isLocationField,
        isReadOnlyField,
    });
    const editState = resolveFieldEditState({
        fieldType,
        uiType,
        isOptionField,
        isNumericField,
        isDateField,
        isCheckboxField,
        isPersonField,
        isRelationField,
        isAttachmentField,
        isLinkField,
        isLocationField,
        isComputedField,
        isReadOnlyField,
        editorType,
    });

    return {
        fieldType,
        uiType,
        property,
        isOptionField,
        isNumericField,
        isDateField,
        isCheckboxField,
        isPersonField,
        isRelationField,
        isAttachmentField,
        isLinkField,
        isLocationField,
        isComputedField,
        isReadOnlyField,
        editorType,
        editState,
    };
}

export function getFieldEditState(field = {}) {
    return getFieldCapabilities(field).editState;
}

export function isEditableField(field = {}) {
    return getFieldEditState(field).status === 'editable';
}

export function normalizeCellValueForDisplay(value, field = {}) {
    const meta = getFieldCapabilities(field);
    return normalizeValue(value, meta, field);
}

function normalizeValue(value, meta, field) {
    if (value === '' || value === null || value === undefined) {
        return createNormalizedResult('empty', '', '');
    }

    if (typeof value === 'boolean') {
        return createNormalizedResult('checkbox', value ? '已勾选' : '未勾选', value, { checked: value });
    }

    if (typeof value === 'number') {
        if (meta.isDateField) {
            const text = formatDateValue(value, field?.property?.date_formatter || '', meta.uiType);
            return createNormalizedResult('date', text, value, { text });
        }
        const text = formatNumericText(value, meta, field);
        if (meta.uiType === 'Progress') {
            const percent = normalizeProgressValue(value);
            return createNormalizedResult('progress', formatPercentValue(percent), value, { percent });
        }
        if (meta.uiType === 'Rating') {
            return createNormalizedResult('rating', String(value), value, { value });
        }
        return createNormalizedResult('number', text, value, { text });
    }

    if (typeof value === 'string') {
        return normalizeStringValue(value, meta, field);
    }

    if (Array.isArray(value)) {
        return normalizeArrayValue(value, meta, field);
    }

    if (typeof value === 'object') {
        return normalizeObjectValue(value, meta, field);
    }

    const text = String(value);
    return createNormalizedResult('text', text, value, { text });
}

function normalizeStringValue(value, meta, field) {
    if (meta.isOptionField) {
        const optionMeta = getOptionMeta(field, value);
        return createNormalizedResult('option', value, value, {
            text: value,
            colorIndex: optionMeta?.color,
        });
    }

    if (meta.fieldType === FIELD_TYPES.PHONE || meta.uiType === 'Phone') {
        return createNormalizedResult('phone', value, value, { phone: value });
    }

    if (meta.uiType === 'Email') {
        return createNormalizedResult('email', value, value, { email: value });
    }

    if (meta.isLinkField && looksLikeUrl(value)) {
        return createNormalizedResult('link', value, value, { href: value, text: value });
    }

    return createNormalizedResult('text', value, value, { text: value });
}

function normalizeArrayValue(value, meta, field) {
    if (value.length === 0) {
        return createNormalizedResult('empty', '', value);
    }

    if (meta.isOptionField && value.every(item => typeof item === 'string')) {
        return createNormalizedResult('option_list', value.join(', '), value, {
            items: value.map(item => {
                const optionMeta = getOptionMeta(field, item);
                return {
                    text: item,
                    colorIndex: optionMeta?.color,
                };
            }),
        });
    }

    if (meta.isRelationField) {
        if (value.every(item => typeof item === 'string')) {
            const resolvedItems = value.filter(Boolean).map(recordId => ({
                recordId,
                text: relationRecordLookup[recordId] || recordId,
            }));
            if (resolvedItems.length === 0) {
                return createNormalizedResult('empty', '', value);
            }
            return createNormalizedResult('relation_list', resolvedItems.map(item => item.text).join(', '), value, {
                items: resolvedItems,
            });
        }
        const validItems = value.filter(item => item && (item.text || (Array.isArray(item.record_ids) && item.record_ids.length > 0)));
        if (validItems.length === 0) {
            return createNormalizedResult('empty', '', value);
        }
        return createNormalizedResult('relation_list', validItems.map(item => item?.text || '').filter(Boolean).join(', '), value, {
            items: validItems,
        });
    }

    if (meta.isAttachmentField) {
        return createNormalizedResult('attachment_list', value.map(item => item?.name || '').filter(Boolean).join(', '), value, {
            items: value,
        });
    }

    if (meta.isPersonField) {
        return createNormalizedResult('person_list', value.map(item => item?.name || item?.id || '').filter(Boolean).join(', '), value, {
            items: value,
        });
    }

    if (isRichTextSegmentArray(value)) {
        return createNormalizedResult('rich_text', value.map(item => item?.text || '').join(''), value, {
            items: value,
        });
    }

    if (isPersonArray(value)) {
        return createNormalizedResult('person_list', value.map(item => item?.name || item?.id || '').filter(Boolean).join(', '), value, {
            items: value,
        });
    }

    if (isAttachmentArray(value)) {
        return createNormalizedResult('attachment_list', value.map(item => item?.name || '').filter(Boolean).join(', '), value, {
            items: value,
        });
    }

    if (isRelationArray(value)) {
        const resolvedItems = value.flatMap(item => {
            if (!item) {
                return [];
            }
            if (typeof item.text === 'string' && item.text) {
                const recordIds = Array.isArray(item.record_ids) ? item.record_ids.filter(Boolean) : [];
                return [{
                    ...item,
                    recordId: recordIds[0] || '',
                    text: item.text,
                }];
            }
            if (!Array.isArray(item.record_ids)) {
                return [];
            }
            return item.record_ids.filter(Boolean).map(recordId => ({
                ...item,
                recordId,
                text: relationRecordLookup[recordId] || recordId,
            }));
        });
        if (resolvedItems.length === 0) {
            return createNormalizedResult('empty', '', value);
        }
        return createNormalizedResult('relation_list', resolvedItems.map(item => item.text).filter(Boolean).join(', '), value, {
            items: resolvedItems,
        });
    }

    if (value.every(item => typeof item === 'string')) {
        return createNormalizedResult('string_list', value.join(', '), value, {
            items: value.map(item => ({ text: item })),
        });
    }

    const items = value.map(item => normalizeValue(item, meta, field)).filter(item => item.kind !== 'empty');
    return createNormalizedResult('generic_list', items.map(item => item.plainText).filter(Boolean).join(', '), value, {
        items,
    });
}

function normalizeObjectValue(value, meta, field) {
    if (Object.keys(value).length === 0) {
        return createNormalizedResult('empty', '', value);
    }

    if ((meta.isComputedField || meta.fieldType === FIELD_TYPES.FORMULA) && Object.prototype.hasOwnProperty.call(value, 'value')) {
        return normalizeValue(value.value, meta, field);
    }

    if (meta.uiType === 'Email' && typeof value.email === 'string') {
        return createNormalizedResult('email', value.email, value, { email: value.email });
    }

    if ((meta.fieldType === FIELD_TYPES.PHONE || meta.uiType === 'Phone') && typeof (value.phone || value.mobile || value.tel) === 'string') {
        const phone = value.phone || value.mobile || value.tel;
        return createNormalizedResult('phone', phone, value, { phone });
    }

    if (meta.isRelationField) {
        const recordIds = value.link_record_ids || value.record_ids || [];
        if (recordIds.length === 0 && !value.text) {
            return createNormalizedResult('empty', '', value);
        }
        const resolvedItems = recordIds.map(id => ({
            recordId: id,
            text: relationRecordLookup[id] || id,
        }));
        const text = resolvedItems.map(item => item.text).join(', ');
        return createNormalizedResult('relation', text, value, {
            text,
            recordIds,
            resolvedItems,
        });
    }

    if (meta.isAttachmentField) {
        const text = value.name || '附件';
        return createNormalizedResult('attachment', text, value, {
            name: text,
            url: value.tmp_url || value.url || '',
            tmp_url: value.tmp_url || '',
            type: value.type || '',
            size: value.size || 0,
            file_token: value.file_token || '',
        });
    }

    if (meta.isPersonField) {
        const text = value.name || value.id || '成员';
        return createNormalizedResult('person', text, value, { text });
    }

    if (meta.isLocationField) {
        const text = value.name || value.full_address || value.address || [value.pname, value.cityname, value.adname].filter(Boolean).join(' ');
        return createNormalizedResult('location', text || '位置', value, { text: text || '位置' });
    }

    if (meta.isLinkField) {
        const href = value.link || value.url || '';
        const text = value.text || value.name || href || '链接';
        return createNormalizedResult('link', text, value, { href, text });
    }

    if (Array.isArray(value.link_record_ids)) {
        const recordIds = value.link_record_ids || value.record_ids || [];
        if (recordIds.length === 0 && !value.text) {
            return createNormalizedResult('empty', '', value);
        }
        const resolvedItems = recordIds.map(id => ({
            recordId: id,
            text: relationRecordLookup[id] || id,
        }));
        const text = resolvedItems.map(item => item.text).join(', ');
        return createNormalizedResult('relation', text, value, {
            text,
            recordIds,
            resolvedItems,
        });
    }

    if (value.file_token || (value.url && value.name) || value.tmp_url) {
        const text = value.name || '附件';
        return createNormalizedResult('attachment', text, value, {
            name: text,
            url: value.tmp_url || value.url || '',
            tmp_url: value.tmp_url || '',
            type: value.type || '',
            size: value.size || 0,
            file_token: value.file_token || '',
        });
    }

    if (value.name && value.id) {
        const text = value.name || value.id || '成员';
        return createNormalizedResult('person', text, value, { text });
    }

    if (value.full_address || value.address || value.location) {
        const text = value.name || value.full_address || value.address || [value.pname, value.cityname, value.adname].filter(Boolean).join(' ');
        return createNormalizedResult('location', text || '位置', value, { text: text || '位置' });
    }

    if (value.url || (value.link && value.text)) {
        const href = value.link || value.url || '';
        const text = value.text || value.name || href || '链接';
        return createNormalizedResult('link', text, value, { href, text });
    }

    if (Array.isArray(value.value)) {
        return normalizeValue(value.value, meta, field);
    }

    if (typeof value.text === 'string') {
        return createNormalizedResult('text', value.text, value, { text: value.text });
    }

    if (typeof value.name === 'string') {
        return createNormalizedResult('text', value.name, value, { text: value.name });
    }

    if (typeof value.link === 'string') {
        return createNormalizedResult('link', value.link, value, { href: value.link, text: value.link });
    }

    if (typeof value.full_address === 'string' || typeof value.address === 'string') {
        const text = value.full_address || value.address;
        return createNormalizedResult('location', text, value, { text });
    }

    const text = JSON.stringify(value);
    return createNormalizedResult('object', text, value, { text });
}

function renderNormalizedCellValue(normalized) {
    switch (normalized.kind) {
        case 'empty':
            return '';
        case 'checkbox':
            return renderCheckboxValue(normalized.checked);
        case 'date':
            return `<span class="cell-date">${escapeHtml(truncateText(normalized.text))}</span>`;
        case 'number':
            return `<span class="cell-number">${escapeHtml(normalized.text)}</span>`;
        case 'progress':
            return renderProgressValue(normalized.percent);
        case 'rating':
            return renderRatingValue(normalized.value);
        case 'phone':
            return `<a href="tel:${escapeHtml(normalized.phone)}" class="cell-link">${escapeHtml(truncateText(normalized.phone))}</a>`;
        case 'email':
            return `<a href="mailto:${escapeHtml(normalized.email)}" class="cell-link">${escapeHtml(truncateText(normalized.email))}</a>`;
        case 'link':
            return renderLinkValue(normalized);
        case 'option':
            return renderOptionTag(normalized.text, normalized.colorIndex);
        case 'option_list':
            return normalized.items.map(item => renderOptionTag(item.text, item.colorIndex)).join('');
        case 'string_list':
            return normalized.items.map(item => `<span class="cell-tag">${escapeHtml(truncateText(item.text))}</span>`).join('');
        case 'rich_text':
            return renderRichTextSegments(normalized.items);
        case 'attachment':
            return renderAttachmentItem(normalized);
        case 'attachment_list':
            return renderAttachmentCards(normalized.items);
        case 'person':
            return renderPersonItem(normalized.value || normalized.text);
        case 'person_list':
            return renderPersonCards(normalized.items);
        case 'relation':
            // 每个关联记录单独渲染为带data-record-id的tag，方便后续DOM更新
            if (normalized.resolvedItems && normalized.resolvedItems.length > 0) {
                return normalized.resolvedItems.map(item => renderRelationItem(item.text, item.recordId)).join('');
            }
            return renderRelationItem(normalized.text);
        case 'relation_list':
            return normalized.items.map(item => renderRelationItem(item.text || (Array.isArray(item.record_ids) ? item.record_ids.join(', ') : ''), item.recordId || '')).join('');
        case 'location':
            return `<span class="cell-location">${escapeHtml(truncateText(normalized.text))}</span>`;
        case 'generic_list':
            return normalized.items.map(item => renderNormalizedCellValue(item)).join('');
        case 'object':
        case 'text':
        default:
            return escapeHtml(truncateText(normalized.text));
    }
}

function createNormalizedResult(kind, plainText, value, extra = {}) {
    return {
        kind,
        plainText: plainText || '',
        value,
        text: plainText || '',
        ...extra,
    };
}

function renderCheckboxValue(value) {
    const checkedClass = value ? ' is-checked' : '';
    return `<span class="cell-checkbox-readonly"><span class="cell-checkbox-box${checkedClass}"></span></span>`;
}

function renderLinkValue(value) {
    const href = normalizeLinkHref(value.href || '#');
    const text = escapeHtml(truncateText(value.text || href || '链接'));
    return `<a href="${escapeHtml(href)}" target="_blank" rel="noreferrer" class="cell-link">${text}</a>`;
}

function normalizeAttachmentItemsForRender(items) {
    const list = Array.isArray(items) ? items : [items];
    return list
        .filter(item => item && typeof item === 'object')
        .map(item => {
            const mimeType = String(item.type || '').trim().toLowerCase();
            return {
                name: item.name || '附件',
                url: item.tmp_url || item.url || '',
                size: Number(item.size || 0),
                type: mimeType,
                kind: resolveAttachmentKind(mimeType),
            };
        });
}

function normalizePersonItemsForRender(items) {
    const list = Array.isArray(items) ? items : [items];
    return list
        .map(item => {
            if (!item) {
                return null;
            }
            if (typeof item === 'string') {
                const text = item.trim();
                return text ? { name: text, id: text, avatarUrl: '' } : null;
            }
            if (typeof item !== 'object') {
                return null;
            }
            const avatar = item.avatar && typeof item.avatar === 'object' ? item.avatar : {};
            const name = String(item.name || item.en_name || item.id || '成员').trim() || '成员';
            const id = String(item.id || item.open_id || item.user_id || name).trim() || name;
            return {
                name,
                id,
                avatarUrl: String(item.avatar_url || avatar.avatar_72 || avatar.avatar_240 || avatar.avatar_origin || '').trim(),
            };
        })
        .filter(Boolean);
}

function resolveAttachmentKind(mimeType) {
    if (mimeType.startsWith('image/')) {
        return 'image';
    }
    if (mimeType.startsWith('video/')) {
        return 'video';
    }
    if (mimeType.startsWith('audio/')) {
        return 'audio';
    }
    if (mimeType === 'application/zip') {
        return 'archive';
    }
    if (mimeType === 'text/markdown') {
        return 'code';
    }
    return 'file';
}

function formatAttachmentSize(size) {
    const num = Number(size || 0);
    if (!Number.isFinite(num) || num <= 0) {
        return '';
    }
    if (num < 1024) {
        return `${num} B`;
    }
    if (num < 1024 * 1024) {
        return `${(num / 1024).toFixed(num >= 10 * 1024 ? 0 : 1)} KB`;
    }
    if (num < 1024 * 1024 * 1024) {
        return `${(num / (1024 * 1024)).toFixed(num >= 10 * 1024 * 1024 ? 0 : 1)} MB`;
    }
    return `${(num / (1024 * 1024 * 1024)).toFixed(1)} GB`;
}

function renderAttachmentCard(item, options = {}) {
    const { editable = false, index = -1 } = options;
    const href = item.url ? normalizeLinkHref(item.url) : '';
    const sizeText = formatAttachmentSize(item.size);
    const typeText = item.type || '普通文件';
    const badgeTextMap = {
        image: '图片',
        video: '视频',
        audio: '音频',
        archive: '压缩包',
        code: '代码',
        file: '文件',
    };
    const badgeText = badgeTextMap[item.kind] || '文件';
    const metaText = [typeText, sizeText].filter(Boolean).join(' · ');
    const metaHtml = editable
        ? `<span class="attachment-card-meta">${escapeHtml(metaText || '普通文件')}</span>`
        : '';
    const removeBtn = editable
        ? `<button type="button" class="attachment-card-remove" data-attachment-remove="${index}" aria-label="删除附件">×</button>`
        : '';
    const contentHtml = `
        <span class="attachment-card-badge attachment-card-badge-${escapeHtml(item.kind)}">${escapeHtml(badgeText)}</span>
        <span class="attachment-card-name">${escapeHtml(item.name || '附件')}</span>
        ${metaHtml}
        ${removeBtn}
    `;
    const className = `attachment-card attachment-card-${escapeHtml(item.kind)}${editable ? ' is-editable' : ''}`;
    if (href && !editable) {
        return `<a href="${escapeHtml(href)}" target="_blank" rel="noreferrer" class="${className}">${contentHtml}</a>`;
    }
    return `<span class="${className}">${contentHtml}</span>`;
}

function renderAttachmentItem(item) {
    return renderAttachmentCards([item]);
}

function renderPersonCard(item, options = {}) {
    const { editable = false, index = -1 } = options;
    const avatarHtml = item.avatarUrl
        ? `<img class="person-card-avatar" src="${escapeHtml(item.avatarUrl)}" alt="${escapeHtml(item.name || '成员')}" />`
        : `<span class="person-card-avatar is-fallback" aria-hidden="true">${escapeHtml((item.name || '人').trim().charAt(0).toUpperCase() || '人')}</span>`;
    const removeBtn = editable
        ? `<button type="button" class="person-card-remove" data-user-remove="${index}" aria-label="删除成员">×</button>`
        : '';
    return `
        <span class="person-card${editable ? ' is-editable' : ''}">
            <span class="person-card-main">
                ${avatarHtml}
                <span class="person-card-name">${escapeHtml(truncateText(item.name || item.id || '成员'))}</span>
            </span>
            ${removeBtn}
        </span>
    `;
}

function renderPersonItem(item, options = {}) {
    return renderPersonCards([item], options);
}

function renderRelationItem(text, recordId) {
    const styleAttr = ` style="background:${RELATION_TAG_STYLE.background};border:1px solid ${RELATION_TAG_STYLE.border};color:${RELATION_TAG_STYLE.color};"`;
    const dataAttr = recordId ? ` data-relation-record-id="${escapeHtml(recordId)}"` : '';
    return `<span class="cell-tag cell-tag-relation"${styleAttr}${dataAttr}>${escapeHtml(truncateText(text))}</span>`;
}

function renderProgressValue(value) {
    const width = Math.max(0, Math.min(100, value));
    return `<span class="cell-progress"><span class="cell-progress-track"><span class="cell-progress-fill" style="width:${width}%;"></span></span><span class="cell-progress-text">${escapeHtml(formatPercentValue(width))}</span></span>`;
}

function renderRatingValue(value) {
    const max = 5;
    const filled = Math.max(0, Math.min(max, Math.round(Number(value) || 0)));
    const stars = '★'.repeat(filled) + '☆'.repeat(Math.max(0, max - filled));
    return `<span class="cell-rating" title="${filled}/${max}">${stars}</span>`;
}

function renderOptionTag(text, colorIndex) {
    const optionStyle = getOptionStyleByColorIndex(colorIndex);
    const styleAttr = optionStyle
        ? ` style="background:${optionStyle.background};border:1px solid ${optionStyle.border};color:${optionStyle.color};"`
        : '';
    return `<span class="cell-tag"${styleAttr}>${escapeHtml(truncateText(text))}</span>`;
}

function renderRichTextSegments(segments) {
    return segments.map(segment => {
        const text = escapeHtml(segment.text || '');
        if (!text) {
            return '';
        }

        if (segment.link) {
            return `<a href="${escapeHtml(normalizeLinkHref(segment.link))}" target="_blank" rel="noreferrer" class="cell-link">${text}</a>`;
        }

        if (segment.mentionType || segment.type === 'mention') {
            return `<span class="cell-tag cell-tag-user">${text}</span>`;
        }

        if (segment.type !== 'text') {
            return `<span class="cell-tag">${text}</span>`;
        }

        return text;
    }).join('');
}

function getOptionMeta(field, optionName) {
    const options = field?.property?.options;
    if (!Array.isArray(options) || !optionName) {
        return null;
    }
    return options.find(item => item && item.name === optionName) || null;
}

function getOptionStyleByColorIndex(colorIndex) {
    if (typeof colorIndex !== 'number') {
        return null;
    }
    const style = FEISHU_OPTION_COLOR_MAP[colorIndex];
    if (!style || typeof style !== 'object') {
        return null;
    }
    return {
        ...style,
        color: getReadableTextColor(style.background || style.border || ''),
    };
}

function getReadableTextColor(backgroundColor) {
    const rgb = hexToRgb(backgroundColor);
    if (!rgb) {
        return '#000000';
    }
    const brightness = getBrightness(rgb);
    return brightness < 186 ? '#FFFFFF' : '#000000';
}

function getBrightness({ r, g, b }) {
    return (r * 299 + g * 587 + b * 114) / 1000;
}

function hexToRgb(color) {
    if (typeof color !== 'string') {
        return null;
    }
    const normalized = color.trim().replace('#', '');
    if (!/^[0-9a-fA-F]{6}$/.test(normalized)) {
        return null;
    }
    return {
        r: Number.parseInt(normalized.slice(0, 2), 16),
        g: Number.parseInt(normalized.slice(2, 4), 16),
        b: Number.parseInt(normalized.slice(4, 6), 16),
    };
}

function resolveEditorType(meta) {
    if (meta.isReadOnlyField) {
        return 'readonly';
    }
    if (meta.isOptionField) {
        return meta.fieldType === FIELD_TYPES.SINGLE_SELECT ? 'single-select' : 'multi-select';
    }
    if (meta.isCheckboxField) {
        return 'checkbox';
    }
    if (meta.isDateField) {
        return 'datetime';
    }
    if (meta.isPersonField) {
        return 'user-picker';
    }
    if (meta.isAttachmentField) {
        return 'attachment';
    }
    if (meta.isRelationField) {
        return 'relation-picker';
    }
    if (meta.isLocationField) {
        return 'location';
    }
    if (meta.isLinkField) {
        return 'url';
    }
    if (meta.fieldType === FIELD_TYPES.PHONE || meta.uiType === 'Phone') {
        return 'tel';
    }
    if (meta.uiType === 'Email') {
        return 'email';
    }
    if (meta.uiType === 'Progress') {
        return 'progress';
    }
    if (meta.uiType === 'Rating') {
        return 'rating';
    }
    if (meta.uiType === 'Currency' || meta.isNumericField) {
        return 'number';
    }
    return 'text';
}

function resolveFieldEditState(meta) {
    if (meta.isReadOnlyField) {
        return {
            status: 'readonly',
            reason: 'semantic_readonly',
            message: '该字段为系统只读字段',
        };
    }
    if (!SUPPORTED_WRITEBACK_EDITOR_TYPES.has(meta.editorType)) {
        return {
            status: 'unsupported',
            reason: 'frontend_unsupported',
            message: '当前前端暂未完成该字段的读写转换',
        };
    }
    return {
        status: 'editable',
        reason: 'editable',
        message: '',
    };
}

function getFieldType(field) {
    return Number(field?.type || 0);
}

function getFieldUiType(field) {
    return typeof field?.ui_type === 'string' ? field.ui_type : '';
}

function formatNumericText(value, meta, field) {
    const formatter = field?.property?.formatter || '';

    if (meta.uiType === 'Currency') {
        return formatCurrencyValue(value, formatter);
    }

    if (formatter.includes('%')) {
        const digits = getFormatterDigits(formatter);
        const percentValue = Math.abs(value) <= 1 ? value * 100 : value;
        const formatted = new Intl.NumberFormat('zh-CN', {
            minimumFractionDigits: typeof digits === 'number' ? digits : 0,
            maximumFractionDigits: typeof digits === 'number' ? digits : 2,
        }).format(percentValue);
        return `${formatted}%`;
    }

    return formatNumberValue(value, formatter);
}

function formatNumberValue(value, formatter) {
    const digits = getFormatterDigits(formatter);
    if (typeof digits === 'number') {
        return new Intl.NumberFormat('zh-CN', {
            minimumFractionDigits: digits,
            maximumFractionDigits: digits,
        }).format(value);
    }
    return new Intl.NumberFormat('zh-CN', {
        maximumFractionDigits: 6,
    }).format(value);
}

function formatCurrencyValue(value, formatter) {
    const digits = getFormatterDigits(formatter);
    const prefix = formatter.includes('¥') ? '¥' : formatter.includes('$') ? '$' : formatter.includes('€') ? '€' : '';
    const numberText = new Intl.NumberFormat('zh-CN', {
        minimumFractionDigits: typeof digits === 'number' ? digits : 2,
        maximumFractionDigits: typeof digits === 'number' ? digits : 2,
    }).format(value);
    return `${prefix}${numberText}`;
}

function formatPercentValue(value) {
    return `${Math.round(value)}%`;
}

function normalizeProgressValue(value) {
    if (Math.abs(value) <= 1) {
        return value * 100;
    }
    return value;
}

function formatDateValue(value, dateFormatter, uiType) {
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) {
        return String(value);
    }

    const formatter = dateFormatter || '';
    const includeTime = formatter.includes('HH') || formatter.includes('mm') || formatter.includes('ss') || uiType === 'DateTime';

    return new Intl.DateTimeFormat('zh-CN', includeTime ? {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
    } : {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
    }).format(date);
}

function getFormatterDigits(formatter) {
    if (!formatter || typeof formatter !== 'string') {
        return null;
    }
    const parts = formatter.split('.');
    if (parts.length < 2) {
        if (formatter.includes('%')) {
            return 0;
        }
        return null;
    }
    const digits = parts[1].replace(/[^0]/g, '').length;
    return digits;
}

function normalizeLinkHref(link) {
    if (!link) {
        return '#';
    }
    if (/^https?:\/\//i.test(link) || /^mailto:/i.test(link) || /^tel:/i.test(link)) {
        return link;
    }
    return `https://${link}`;
}

function looksLikeUrl(value) {
    return typeof value === 'string' && /^(https?:\/\/|www\.)/i.test(value);
}

function isRichTextSegmentArray(value) {
    return Array.isArray(value)
        && value.length > 0
        && value.every(item => item && typeof item === 'object' && typeof item.text === 'string' && typeof item.type === 'string');
}

function isPersonArray(value) {
    return Array.isArray(value)
        && value.length > 0
        && value.every(item => item && typeof item === 'object' && (item.name || item.id));
}

function isAttachmentArray(value) {
    return Array.isArray(value)
        && value.length > 0
        && value.every(item => item && typeof item === 'object' && (item.file_token || item.url || item.tmp_url || item.type || item.size));
}

function isRelationArray(value) {
    return Array.isArray(value)
        && value.length > 0
        && value.every(item => item && typeof item === 'object' && (item.record_ids || item.text));
}

function truncateText(text) {
    const stringValue = String(text || '');
    return stringValue.length > MAX_TEXT_LENGTH ? stringValue.substring(0, MAX_TEXT_LENGTH) + '...' : stringValue;
}
