# GaodeMap 使用文档

高德地图封装类，基于高德地图 JS API 2.0 封装，提供简化的地图操作接口。

## 页面 URL 参数

页面地址：`/static/ppz-m/address-map/index.html`

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `type` | int | `1` | 地图类型：`1` = 选择出发地，`2` = 选择目的地 |
| `json` | string | - | 设为 `1` 时，选择地址后以 JSON 弹窗展示地址信息，否则仅 toast 提示 |
| `location` | string | - | 初始位置坐标，格式为 `lng,lat`（如 `116.397428,39.90923`） |
| `lng` | float | - | 初始经度，与 `lat` 配合使用（`location` 优先级更高） |
| `lat` | float | - | 初始纬度，与 `lng` 配合使用（`location` 优先级更高） |
| `address` | string | - | 初始地址文本，需 URL 编码 |

示例：

```
/static/ppz-m/address-map/index.html?type=2&location=116.397428,39.90923&address=%E5%A4%A9%E5%AE%89%E9%97%A8
/static/ppz-m/address-map/index.html?type=1&lng=116.397428&lat=39.90923&json=1
```

## 前置条件

确保已加载高德地图 API 和 `gaode-map.js`：

```html
<script src="https://webapi.amap.com/maps?v=2.0&key=YOUR_KEY&plugin=AMap.Geocoder,AMap.Geolocation,AMap.ToolBar,AMap.Scale"></script>
<script src="../common/js/gaode-map.js"></script>
```

## 创建地图实例

```javascript
const map = new GaodeMap('containerId', {
    zoom: 15,           // 缩放级别，默认 15
    center: [116.397428, 39.90923],  // 中心点，可选
    pitch: 0,           // 俯仰角度，默认 0
    viewMode: '2D',     // 视图模式，默认 '2D'
    zoomEnable: true,   // 是否允许缩放，默认 true
    dragEnable: true,   // 是否允许拖拽，默认 true
    doubleClickZoom: true, // 是否允许双击缩放，默认 true
    scrollWheel: true,  // 是否允许滚轮缩放，默认 true
    touchZoom: true     // 是否允许触摸缩放，默认 true
});
```

## 事件监听

### 监听事件

```javascript
map.on('addressSelected', function(addressInfo) {
    console.log('选择的地址:', addressInfo);
});

map.on('location', function(result) {
    if (result.success) {
        console.log('定位成功:', result.location);
    }
});
```

### 取消监听

```javascript
const handler = function(addressInfo) {
    console.log('选择的地址:', addressInfo);
};

map.on('addressSelected', handler);
map.off('addressSelected', handler);
```

### 支持的事件列表

| 事件名 | 触发时机 | 回调参数 |
|--------|---------|---------|
| `addressSelected` | 点击地图选择地址时 | `addressInfo` 对象（含 name, address, location 等） |
| `location` | 定位完成时 | `{ success, location, message }` |
| `mapMove` | 地图拖拽移动时 | 原生事件对象 |
| `mapMoveEnd` | 地图移动结束时 | `{ lng, lat, lnglat }` |
| `mapZoomStart` | 缩放开始时 | 原生事件对象 |
| `mapZoomEnd` | 缩放结束时 | `{ zoom }` |
| `mapComplete` | 地图加载完成时 | `{}` |

## 主动定位

```javascript
await map.locate();
```

返回 Promise，定位成功时 resolve `{ success, location }`，失败时 reject。

## 标记操作

### 添加标记

```javascript
const marker = map.addMarker({
    position: [116.397428, 39.90923],  // 必填，标记位置
    title: '标记标题',                   // 可选，标记标题
    icon: '',                           // 可选，自定义图标 URL
    content: '',                        // 可选，自定义标记内容（DOM 字符串）
    offset: new AMap.Pixel(-13, -30),   // 可选，标记偏移量
    animation: 'AMAP_ANIMATION_DROP'    // 可选，标记动画
});
```

### 移除单个标记

```javascript
map.removeMarker(marker);
```

### 清除所有标记

```javascript
map.clearMarkers();
```

## 控制地图

```javascript
map.setCenter(116.397428, 39.90923);  // 设置中心点
map.setZoom(18);                       // 设置缩放级别
map.setZoomAndCenter(16, 116.397428, 39.90923);  // 同时设置缩放和中心点
```

## 获取信息

```javascript
const center = map.getCenter();        // 返回 { lng, lat }
const zoom = map.getZoom();            // 返回缩放级别数值
const nativeMap = map.getNativeMap();  // 获取原生 AMap.Map 实例
```

## 销毁

```javascript
map.destroy();
```

销毁地图实例，清除所有事件监听和标记。
