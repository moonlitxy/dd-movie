/* kit.js — 纯 SVG 绘图基础库（无依赖，Node 运行）
 * 每个页面是一张完整 SVG：<defs> + 绘制指令。所有视觉全部内联，离线可开。
 * 主题化常量通过 T 传入（色板、字体等），组件不改行为。 */
const fs = require("fs");
const path = require("path");

function esc(s) {
  return String(s).replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");
}
function hash(str) {
  let h = 2166136261;
  for (let i = 0; i < str.length; i++) { h ^= str.charCodeAt(i); h = Math.imul(h, 16777619); }
  return Math.abs(h);
}
function n(v) { return Math.round(v * 10) / 10; }

class SVG {
  constructor(w, h, opts = {}) {
    this.w = w; this.h = h; this.uid = 0;
    this.defs = []; this.body = [];
    this.bg = opts.bg || "#000";
    this.font = opts.font || `-apple-system, BlinkMacSystemFont, "SF Pro Display", "SF Pro Text", "PingFang SC", "Helvetica Neue", Arial, sans-serif`;
  }
  id(p) { this.uid += 1; return `${p}${this.uid}`; }
  put(s) { this.body.push(s); return this; }
  take() { return this.body.splice(0); }
  peek() { return this.body.slice(); }
  stack(items) { this.body.push(...items); return this; }
  def(s) { this.defs.push(s); return this; }
  // 渐变：只生成开始标签；stops 与结束标签由调用方在同一次 def() 里追加
  // （Chrome 在嵌套坐标里对“开始标签里带 stops”的写法解析不稳定）
  lin(defs) { const i = this.id("lg"); this.def(`<linearGradient id="${i}" ${defs.endsWith(">") ? defs : defs + ">"}`); return i; }
  rad(defs) { const i = this.id("rg"); this.def(`<radialGradient id="${i}" ${defs.endsWith(">") ? defs : defs + ">"}`); return i; }
  gDef(kind, attrs, list) {
    const id = this[kind](attrs);
    const tag = kind === "lin" ? "linearGradient" : "radialGradient";
    this.def(list.map(([o, c, a]) => `<stop offset="${o}" stop-color="${c}" stop-opacity="${a == null ? 1 : a}"/>`).join("") + `</${tag}>`);
    return id;
  }
  clip(pathD) { const i = this.id("cp"); this.def(`<clipPath id="${i}"><path d="${pathD}"/></clipPath>`); return i; }
  clipRect(x, y, w, h, r = 0) {
    const i = this.id("cr");
    this.def(`<clipPath id="${i}"><rect x="${n(x)}" y="${n(y)}" width="${n(w)}" height="${n(h)}"${r ? ` rx="${r}"` : ""}/></clipPath>`);
    return i;
  }
  rect(x, y, w, h, f, r = 0, extra = "") {
    this.put(`<rect x="${n(x)}" y="${n(y)}" width="${n(w)}" height="${n(h)}"${r ? ` rx="${r}"` : ""} fill="${f}" ${extra}/>`);
    return this;
  }
  strokeRect(x, y, w, h, r, stroke, sw = 1, extra = "") {
    this.put(`<rect x="${n(x)}" y="${n(y)}" width="${n(w)}" height="${n(h)}"${r ? ` rx="${r}"` : ""} fill="none" stroke="${stroke}" stroke-width="${sw}" ${extra}/>`);
    return this;
  }
  circle(cx, cy, r, f, extra = "") { this.put(`<circle cx="${n(cx)}" cy="${n(cy)}" r="${n(r)}" fill="${f}" ${extra}/>`); return this; }
  ellipse(cx, cy, rx, ry, f, extra = "") { this.put(`<ellipse cx="${n(cx)}" cy="${n(cy)}" rx="${n(rx)}" ry="${n(ry)}" fill="${f}" ${extra}/>`); return this; }
  path(d, f, extra = "") { this.put(`<path d="${d}" fill="${f}" ${extra}/>`); return this; }
  line(x1, y1, x2, y2, stroke, sw = 1, extra = "") {
    this.put(`<line x1="${n(x1)}" y1="${n(y1)}" x2="${n(x2)}" y2="${n(y2)}" stroke="${stroke}" stroke-width="${sw}" ${extra}/>`);
    return this;
  }
  poly(points, f, extra = "") { this.put(`<polygon points="${points.map(p => p.map(n).join(",")).join(" ")}" fill="${f}" ${extra}/>`); return this; }
  text(str, x, y, opts = {}) {
    const o = Object.assign({ size: 12, color: "#fff", weight: 400, anchor: "start", ls: 0, opacity: 1, family: this.font }, opts);
    const attrs = [];
    if (o.rotate) attrs.push(`transform="rotate(${o.rotate} ${n(x)} ${n(y)})"`);
    if (o.style) attrs.push(`font-style="${o.style}"`);
    if (o.clip) attrs.push(`clip-path="url(#${o.clip})"`);
    this.put(`<text x="${n(x)}" y="${n(y)}" font-family="${esc(o.family)}" font-size="${o.size}" font-weight="${o.weight}" fill="${o.color}" text-anchor="${o.anchor}" letter-spacing="${o.ls}" opacity="${o.opacity}" ${attrs.join(" ")}>${esc(str)}</text>`);
    return this;
  }
  // 文本宽度估算（CJK 按 1em，拉丁按 0.56em）
  tw(s, size) {
    let w = 0;
    for (const ch of String(s)) w += /[一-鿿]/.test(ch) ? size : size * 0.56;
    return w;
  }
  wrap(str, x, y, width, opts = {}) {
    const size = opts.size || 12, lh = opts.lh || size * 1.7;
    const chars = Array.from(str);
    let line = "", row = 0;
    for (const ch of chars) {
      const t = line + ch;
      if (this.tw(t, size) > width && line) {
        this.text(line, x, y + row * lh, opts); row += 1; line = ch;
        if (opts.maxLines && row >= opts.maxLines) return this;
      } else line = t;
    }
    if (line) this.text(line, x, y + row * lh, opts);
    return this;
  }
  render() {
    return [
      `<svg xmlns="http://www.w3.org/2000/svg" width="${this.w}" height="${this.h}" viewBox="0 0 ${this.w} ${this.h}">`,
      `<title>DayDay</title>`,
      `<defs>${this.defs.join("")}</defs>`,
      `<rect width="${this.w}" height="${this.h}" fill="${this.bg}"/>`,
      this.body.join("\n"),
      `</svg>`,
    ].join("\n");
  }
  save(file) {
    fs.mkdirSync(path.dirname(file), { recursive: true });
    fs.writeFileSync(file, this.render());
    console.log("saved", path.relative(process.cwd(), file));
  }
}

module.exports = { SVG, esc, hash, n };
