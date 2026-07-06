// 共用 markdown 渲染组件
// 调用方:import { renderMarkdown } from '/static/_common/md.js';
//        await renderMarkdown(container, text);
// container 必须已有宽度(调用方设的"能接受的最大宽")。
// 组件按 min(容器宽, 文档自然最宽) 渲染,换行,无横向滚动条。
// marked CDN 只加载一次,样式只注入一次(ESM 单例)。

const MARKED_CDN = 'https://cdn.jsdelivr.net/npm/marked/marked.min.js';
const MD_CLASS = 'md-render';

// 单例:marked 只加载一次
let markedReady = null;
function ensureMarked() {
  if (!markedReady) {
    markedReady = new Promise((resolve, reject) => {
      if (window.marked) return resolve(window.marked);
      const s = document.createElement('script');
      s.src = MARKED_CDN;
      s.onload = () => resolve(window.marked);
      s.onerror = () => reject(new Error('marked 加载失败'));
      document.head.appendChild(s);
    });
  }
  return markedReady;
}

// 单例:样式只注入一次
let styleInjected = false;
function injectStyle() {
  if (styleInjected) return;
  styleInjected = true;
  const style = document.createElement('style');
  style.textContent = `
.${MD_CLASS} { word-break: break-word; overflow-wrap: break-word; line-height: 1.7; }
.${MD_CLASS} img { max-width: 100%; height: auto; }
.${MD_CLASS} a { word-break: break-all; color: var(--primary-color); }
.${MD_CLASS} pre, .${MD_CLASS} code { white-space: pre-wrap; word-break: break-word; }
.${MD_CLASS} pre { margin: 0 0 12px; padding: 10px 14px; background: var(--bg-primary); border-radius: var(--radius-sm); overflow: hidden; }
.${MD_CLASS} code { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 0.92em; }
.${MD_CLASS} pre code { background: none; padding: 0; }
.${MD_CLASS} h1 { margin: 28px 0 14px; font-size: 24px; font-weight: 700; }
.${MD_CLASS} h2 { margin: 24px 0 12px; font-size: 20px; font-weight: 700; }
.${MD_CLASS} h3 { margin: 20px 0 10px; font-size: 17px; font-weight: 600; }
.${MD_CLASS} h4 { margin: 16px 0 8px; font-size: 15px; font-weight: 600; }
.${MD_CLASS} h1:first-child, .${MD_CLASS} h2:first-child, .${MD_CLASS} h3:first-child, .${MD_CLASS} h4:first-child { margin-top: 0; }
.${MD_CLASS} p { margin: 0 0 12px; }
.${MD_CLASS} ul, .${MD_CLASS} ol { margin: 0 0 12px; padding-left: 24px; }
.${MD_CLASS} li { margin: 4px 0; }
.${MD_CLASS} blockquote { margin: 0 0 12px; padding: 8px 16px; border-left: 3px solid var(--primary-color); background: var(--bg-primary); color: var(--text-secondary); }
.${MD_CLASS} table { border-collapse: collapse; margin: 0 0 12px; }
.${MD_CLASS} th, .${MD_CLASS} td { border: 1px solid var(--border-color); padding: 6px 10px; }
`;
  document.head.appendChild(style);
}

// 量文档自然最宽:隐藏 probe 套 .md-render(让 pre padding 等计入),max-content 不换行
function measureNaturalWidth(html) {
  const probe = document.createElement('div');
  probe.className = MD_CLASS;
  probe.style.cssText = 'position:absolute;left:-99999px;top:0;visibility:hidden;width:max-content;pointer-events:none;';
  probe.innerHTML = html;
  document.body.appendChild(probe);
  // .md-render 里 pre 是 pre-wrap,测量时强制 pre 不换行才能拿到真实最宽
  probe.querySelectorAll('pre').forEach(el => { el.style.whiteSpace = 'pre'; });
  // 用 getBoundingClientRect 拿小数宽度,避免 scrollWidth 取整后差零点几像素,
  // 导致最宽行被 overflow-wrap:break-word 挤掉一个字
  const w = probe.getBoundingClientRect().width;
  document.body.removeChild(probe);
  return w;
}

/**
 * 把 markdown 渲进 container。
 * container 需已有宽度(调用方设的最大可接受宽)。
 * 最终宽 = min(容器宽, 文档自然最宽 + 容器 padding/border),换行渲染。
 */
export async function renderMarkdown(container, text) {
  const marked = await ensureMarked();
  injectStyle();
  const html = marked.parse(text || '');
  const cap = container.offsetWidth;            // 调用方设的上限
  const natural = measureNaturalWidth(html);    // 文档内容自然最宽(含 pre padding,带小数)
  // 容器的 padding/border 占的宽度要补上,否则内容区 < natural 会被挤换行
  const cs = getComputedStyle(container);
  const padH = (parseFloat(cs.paddingLeft) || 0) + (parseFloat(cs.paddingRight) || 0);
  const borderH = (parseFloat(cs.borderLeftWidth) || 0) + (parseFloat(cs.borderRightWidth) || 0);
  // Math.ceil 进位:防止亚像素溢出触发 overflow-wrap 折掉最后一个字
  const need = Math.ceil(natural) + padH + borderH;
  const max = cap > 0 ? cap : need;
  let final = Math.min(max, need);
  container.classList.add(MD_CLASS);
  container.style.width = final + 'px';
  container.innerHTML = html;
  // 内容超高出现纵向滚动条时,滚动条占宽会再挤掉一点,补回去
  if (container.scrollHeight > container.clientHeight) {
    const sbW = container.offsetWidth - container.clientWidth - borderH;
    if (sbW > 0) {
      final = Math.min(max, final + sbW);
      container.style.width = final + 'px';
    }
  }
  return container;
}
