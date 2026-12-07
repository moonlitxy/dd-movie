/* build.js — 设计五：玻璃霓虹（国内爆款风，精致版）
 * node build.js  → 逐页写入本目录（design/*.svg）
 */
const path = require("path");
const fs = require("fs");
const KIT = __dirname;
const { SVG, n } = require(path.join(__dirname, "kit.js"));
const { PATHS } = require(path.join(__dirname, "icons.js"));
// icons.js 的 icon() 引用了未定义的 _saved，且会清空当前 body；这里在 build 内重写等价实现
function icon(s, name, x, y, size, color, sw = 1.7, extra = "") {
  const r = v => Math.round(v * 100) / 100;
  if (!PATHS[name] || !(size > 0)) console.log("BADICON", name, JSON.stringify([x, y, size]), (global.__cur || ""), new Error().stack.split("\n").slice(2,5).join(" | "));
  const fill = /fill=/.test(extra) ? "" : 'fill="none"';
  s.put(`<g transform="translate(${r(x)} ${r(y)}) scale(${r(size / 24)})" color="${color}" stroke="${color}" stroke-width="${sw}" stroke-linecap="round" stroke-linejoin="round" ${fill} ${extra}>${PATHS[name] || ""}</g>`);
  return s;
}
const { art } = require(path.join(__dirname, "art.js"));
// 本地 hash（FNV-1a，与 kit 同算法；仅用于确定性伪随机）
function hash(str) {
  let h = 2166136261;
  for (let i = 0; i < str.length; i++) { h ^= str.charCodeAt(i); h = Math.imul(h, 16777619); }
  return Math.abs(h);
}
const OUT = __dirname + "/../";

/* ---------- 色板 / 字阶 ---------- */
const C = {
  neon: "#C6FF3D",       // 唯一强调色：青柠绿
  neonSoft: "#DDFF8A",
  ink: "#080A1A",        // 最深
  indigo: "#0C1030",
  violet: "#1B1046",
  white: "#FFFFFF",
  t1: "#F4F5FA",         // 一级文字
  t2: "rgba(234,238,255,0.66)",
  t3: "rgba(220,226,255,0.42)",
  glass: "rgba(255,255,255,0.09)",
  glass2: "rgba(255,255,255,0.055)",
  edge: "rgba(255,255,255,0.14)",
  edge2: "rgba(255,255,255,0.08)",
};
const F = {
  d: 40, h1: 28, h2: 20, h3: 16, b: 14, s: 12, xs: 10,
};
const FONT = `"Inter", -apple-system, BlinkMacSystemFont, "SF Pro Display", "PingFang SC", "Helvetica Neue", Arial, sans-serif`;

const MOVIES = [
  { t: "长夜将尽", en: "NIGHT NEVER ENDS", d: "2026 · 国产剧 · 全 24 集", score: "9.4", mode: 0, pal: ["#070A1E", "#1E2459", "#7C6BFF", "#CFC6FF"] },
  { t: "山海之间", en: "BETWEEN MOUNTAINS", d: "2025 · 国漫 · 全 12 集", score: "9.1", mode: 3, pal: ["#05121A", "#0F3546", "#3FD0D6", "#C4F6F4"] },
  { t: "雾港来信", en: "LETTERS FROM FOG HARBOR", d: "2026 · 悬疑剧 · 全 16 集", score: "8.9", mode: 1, pal: ["#0A0A26", "#24306E", "#8E9BFF", "#E2E4FF"] },
  { t: "风起长安", en: "WIND OVER CHANG'AN", d: "2025 · 历史 · 全 40 集", score: "8.8", mode: 4, pal: ["#0C0920", "#2E2058", "#A66BFF", "#EDE2FF"] },
  { t: "过春天", en: "CROSSING THE SPRING", d: "2026 · 电影 · 4K HDR", score: "9.2", mode: 2, pal: ["#061417", "#123B3B", "#5CE1CF", "#D6FFF6"] },
  { t: "无声潮汐", en: "SILENT TIDE", d: "2026 · 电影 · 1h 58m", score: "8.7", mode: 2, pal: ["#081018", "#1B2E52", "#6FA8FF", "#D8E6FF"] },
  { t: "夜谈俱乐部", en: "NIGHT TALK CLUB", d: "2026 · 综艺 · 每周五", score: "8.6", mode: 4, pal: ["#0C0A24", "#2A2266", "#9B86FF", "#E8E2FF"] },
  { t: "厨房大作战", en: "KITCHEN BATTLE", d: "2026 · 综艺 · 每周六", score: "8.5", mode: 4, pal: ["#071018", "#173A5C", "#4FD1E0", "#DFFBFF"] },
];

/* ---------- 基础：页面底 & 光晕 ---------- */
function backdrop(s, w, h) {
  const bg = s.gDef("lin", `x1="0" y1="0" x2="0.3" y2="1"`, [[0, "#0A0C22"], [0.45, "#0C0F2E"], [1, "#130B2E"]]);
  s.rect(0, 0, w, h, `url(#${bg})`);
  // 霓虹光晕（径向渐变，不用 filter），作为页面底图的静态元素，避免覆盖后续内容
  const big = Math.max(w, h);
  const h1 = halo(s, C.neon, 0.10), h2 = halo(s, "#6C3DFF", 0.16), h3 = halo(s, "#3B2BB8", 0.10);
  s.put(`<g opacity="0.9">
<ellipse cx="${n(w * 0.12)}" cy="${n(h * 0.04)}" rx="${n(big * 0.55)}" ry="${n(big * 0.55)}" fill="url(#${h1})"/>
<ellipse cx="${n(w * 0.92)}" cy="${n(h * 0.30)}" rx="${n(big * 0.5)}" ry="${n(big * 0.5)}" fill="url(#${h2})"/>
<ellipse cx="${n(w * 0.55)}" cy="${n(h * 0.85)}" rx="${n(big * 0.55)}" ry="${n(big * 0.55)}" fill="url(#${h3})"/>
</g>`);
  // 细网格纹理（极淡）
  const grid = "rgba(255,255,255,0.02)";
  const step = 64;
  let d = "";
  for (let x = 0; x < w; x += step) d += `M${x} 0V${h}`;
  for (let y = 0; y < h; y += step) d += `M0 ${y}H${w}`;
  s.put(`<path d="${d}" fill="none" stroke="${grid}" stroke-width="1"/>`);
}
function halo(s, color, a) {
  const id = s.id("gl");
  s.def(`<radialGradient id="${id}" cx="0.5" cy="0.5" r="0.5"><stop offset="0" stop-color="${color}" stop-opacity="${a}"/><stop offset="0.5" stop-color="${color}" stop-opacity="${n(a * 0.35)}"/><stop offset="1" stop-color="${color}" stop-opacity="0"/></radialGradient>`);
  return id;
}
// 在 s 上补一个径向光晕小工具
SVG.prototype.radGlow = function (cx, cy, r, color, a) {
  const id = this.id("gl");
  this.def(`<radialGradient id="${id}" cx="0.5" cy="0.5" r="0.5"><stop offset="0" stop-color="${color}" stop-opacity="${a}"/><stop offset="0.5" stop-color="${color}" stop-opacity="${n(a * 0.35)}"/><stop offset="1" stop-color="${color}" stop-opacity="0"/></radialGradient>`);
  this.ellipse(cx, cy, r, r, `url(#${id})`);
  return id;
};

/* 只看 gDef 生成时用的是 lin 前缀，rad 前缀是 rg；radGlow 里 gDef("rad") 返回 rgX，没问题 */
function glow(s, cx, cy, r, color, a) { s.ellipse(cx, cy, r, r, `url(#${halo(s, color, a)})`); }

/* ---------- 玻璃 ---------- */
function glass(s, x, y, w, h, r = 20, opt = {}) {
  const a = opt.tint == null ? 0.09 : opt.tint;
  const fill = s.gDef("lin", `x1="0" y1="0" x2="0.2" y2="1"`, [[0, "#FFFFFF", Math.min(1, a + 0.04)], [0.5, "#FFFFFF", a], [1, "#FFFFFF", Math.max(0, a - 0.025)]]);
  s.rect(x, y, w, h, `url(#${fill})`, r);
  s.strokeRect(x + 0.5, y + 0.5, w - 1, h - 1, Math.max(0, r - 0.5), opt.edge || C.edge, 1);
  // 顶部 1px 高光
  const hl = s.gDef("lin", `x1="0" y1="0" x2="1" y2="0"`, [[0, "#fff", 0], [0.15, "#fff", 0.32], [0.85, "#fff", 0.32], [1, "#fff", 0]]);
  s.rect(x + r, y + 1, w - 2 * r, 1, `url(#${hl})`);
  return s;
}
// 霓虹描边胶囊（选中态）
function neonPill(s, x, y, w, h, label, size = F.b, textColor = C.ink) {
  glow(s, x + w / 2, y + h / 2, Math.max(w, h) * 0.95, C.neon, 0.16);
  s.rect(x, y, w, h, C.neon, h / 2);
  const hl = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "#fff", 0.35], [1, "#fff", 0]]);
  s.rect(x + h / 2, y + 1, w - h, h * 0.45, `url(#${hl})`, h * 0.2);
  s.text(label, x + w / 2, y + h / 2 + size * 0.36, { size, weight: 600, color: textColor, anchor: "middle" });
}
function ghostPill(s, x, y, w, h, label, size = F.b) {
  glass(s, x, y, w, h, h / 2, { tint: 0.06, edge: C.edge2 });
  s.text(label, x + w / 2, y + h / 2 + size * 0.36, { size, weight: 500, color: C.t2, anchor: "middle" });
}

/* ---------- 文字 ---------- */
function label(s, str, x, y, size = F.s, color = C.t3, ls = 1.2, weight = 500, anchor = "start") {
  s.text(str, x, y, { size, color, ls, weight, anchor });
}
function playIcon(s, cx, cy, size, color) {
  s.path(`M${n(cx - size * 0.33)} ${n(cy - size * 0.45)}l${n(size * 0.78)} ${n(size * 0.45)}-${n(size * 0.78)} ${n(size * 0.45)}z`, color);
}
function btnPrimary(s, x, y, w, h, text, iconName = "play") {
  glow(s, x + w / 2, y + h / 2, w * 0.6, C.neon, 0.18);
  s.rect(x, y, w, h, C.neon, h / 2);
  const hl = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "#fff", 0.4], [1, "#fff", 0]]);
  s.rect(x + h / 2, y + 1, w - h, h * 0.42, `url(#${hl})`, h * 0.2);
  const tw = s.tw(text, F.h3);
  const ix = x + w / 2 - tw / 2 - 12 - (iconName ? 10 : 0);
  let tx = x + w / 2 - tw / 2;
  if (iconName) {
    if (iconName === "play") playIcon(s, ix + 7, y + h / 2, 16, C.ink);
    else icon(s, iconName, ix, y + h / 2 - 8, 16, C.ink, 2);
    tx += 10;
  }
  s.text(text, tx, y + h / 2 + F.h3 * 0.36, { size: F.h3, weight: 650, color: C.ink });
}
function btnGhost(s, x, y, w, h, text, iconName) {
  glass(s, x, y, w, h, h / 2, { tint: 0.08 });
  const tw = s.tw(text, F.h3);
  let tx = x + w / 2 - tw / 2;
  if (iconName) {
    const ix = tx - 12 - 8;
    icon(s, iconName, ix, y + h / 2 - 8, 16, C.t1, 2);
    tx += 10;
  }
  s.text(text, tx, y + h / 2 + F.h3 * 0.36, { size: F.h3, weight: 500, color: C.t1 });
}
function score(s, x, y, v, size = F.h3) {
  icon(s, "star", x, y - size * 0.8, size * 0.9, C.neon, 1.8, `fill="${C.neon}"`);
  s.text(v, x + size * 1.1, y, { size, weight: 700, color: C.neon });
}
function scoreRight(s, right, y, v, size = F.h3) {
  score(s, right - (size * 1.1 + s.tw(v, size)), y, v, size);
}
function metaRow(s, x, y, items, size = F.s, color = C.t2) {
  let cx = x;
  items.forEach((it, i) => {
    if (i) { s.circle(cx + 3, y - size * 0.32, 1.6, C.t3); cx += 18; }
    s.text(it, cx, y, { size, color, weight: 500 });
    cx += s.tw(it, size);
  });
  return cx;
}

/* ---------- 海报卡 ---------- */
function poster(s, x, y, w, h, m, opt = {}) {
  const r = opt.r == null ? 16 : opt.r;
  art(s, x, y, w, h, m.t, { mode: m.mode, palette: m.pal, grain: opt.grain == null ? 0.3 : opt.grain });
  // 底部压暗，保证标题可读
  const g = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "#000", 0], [0.55, "#000", 0.05], [1, "#000", 0.82]]);
  s.rect(x, y + h * 0.5, w, h * 0.5, `url(#${g})`);
  s.strokeRect(x + 0.5, y + 0.5, w - 1, h - 1, r, C.edge2, 1);
  if (opt.title !== false) {
    s.text(m.t, x + 12, y + h - 12, { size: opt.ts || 15, weight: 600, color: C.t1 });
  }
  if (opt.sub) s.text(opt.sub, x + 12, y + h - 30, { size: F.xs + 1, color: C.t2, weight: 500 });
  if (opt.badge) {
    glass(s, x + 8, y + 8, opt.badgeW || 44, 22, 11, { tint: 0.16 });
    s.text(opt.badge, x + 8 + (opt.badgeW || 44) / 2, y + 8 + 15, { size: F.xs, weight: 600, color: C.t1, anchor: "middle" });
  }
  return { x, y, w, h };
}
// 继续观看：进度条 + 余量
function posterProgress(s, x, y, w, m, opt = {}) {
  const r = opt.r == null ? 16 : opt.r;
  art(s, x, y, w, w * 9 / 16, m.t, { mode: m.mode, palette: m.pal, grain: 0.3 });
  s.strokeRect(x + 0.5, y + 0.5, w - 1, w * 9 / 16 - 1, r, C.edge2, 1);
  // 剩余集数角标
  glass(s, x + w - 8 - 40, y + 8, 40, 20, 10, { tint: 0.2 });
  s.text(opt.ep || "3/24", x + w - 8 - 20, y + 8 + 14, { size: F.xs, color: C.t1, anchor: "middle", weight: 600 });
  s.text(m.t, x, y + w * 9 / 16 + 22, { size: F.b, color: C.t1, weight: 600 });
  s.text(opt.hint || "全新一集", x + w, y + w * 9 / 16 + 22, { size: F.xs, color: C.t3, anchor: "end" });
  const py = y + w * 9 / 16 + 32;
  s.rect(x, py, w, 3, "rgba(255,255,255,0.12)", 1.5);
  s.rect(x, py, w * (opt.p == null ? 0.62 : opt.p), 3, C.neon, 1.5);
  s.circle(x + w * (opt.p == null ? 0.62 : opt.p), py + 1.5, 4, C.neon);
}

/* ---------- 排行榜大号数字 ---------- */
function rankNum(s, str, x, y, size, highlight) {
  if (highlight) {
    const g = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "#F2FFC2"], [0.5, C.neon], [1, "#7FD100"]]);
    s.text(str, x, y, { size, weight: 800, color: `url(#${g})`, style: "italic", family: FONT });
  } else {
    const g = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "rgba(255,255,255,0.30)"], [1, "rgba(255,255,255,0.045)"]]);
    s.text(str, x, y, { size, weight: 800, color: `url(#${g})`, style: "italic", family: FONT });
  }
}

/* ================= 2. Web 详情 1280×2000 ================= */
function webDetail() {
  const W = 1280, H = 2000;
  const s = new SVG(W, H, { font: FONT });
  const m = MOVIES[0];
  backdrop(s, W, H);
  // 大画幅模糊底图（用同一片 art 放大并叠暗，不用 feGaussianBlur）
  art(s, 0, 0, W, 760, m.t, { mode: 1, palette: m.pal, grain: 0.2 });
  const fade = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "#0A0C22", 0.35], [0.45, "#0A0C22", 0.72], [1, "#0A0C22", 1]]);
  s.rect(0, 0, W, 780, `url(#${fade})`);
  const side = s.gDef("lin", `x1="0" y1="0" x2="1" y2="0"`, [[0, "#0A0C22", 0.6], [0.6, "#0A0C22", 0]]);
  s.rect(0, 0, W, 760, `url(#${side})`);

  // 顶部导航（简化玻璃条）
  glass(s, 32, 20, W - 64, 56, 16, { tint: 0.07 });
  s.rect(56, 34, 28, 28, C.neon, 8);
  s.path("M64 41l12 7-12 7z", C.ink);
  s.text("DayDay", 94, 55, { size: 18, weight: 700, color: C.t1 });
  icon(s, "chevronL", 252, 39, 16, C.t3, 2);
  s.text("剧集", 274, 55, { size: F.s, color: C.t3 });
  icon(s, "chevronR", 302, 40, 14, C.t3, 2);
  s.text("悬疑", 322, 55, { size: F.s, color: C.t3 });
  icon(s, "chevronR", 350, 40, 14, C.t3, 2);
  s.text("长夜将尽", 370, 55, { size: F.s, color: C.t1 });
  s.text("分享", 1188, 55, { size: F.s, color: C.t2, anchor: "middle" });

  // 主玻璃面板：左海报右信息
  const px = 32, py = 140, pw = W - 64, ph = 600;
  glass(s, px, py, pw, ph, 32, { tint: 0.10 });
  // 海报
  const pX = px + 48, pY = py + 48, pW = 320, pH = 480;
  poster(s, pX, pY, pW, pH, m, { title: false, r: 20, grain: 0.25, sub: "NIGHT NEVER ENDS" });
  // 4K 角标
  s.rect(pX + 16, pY + 16, 44, 24, "rgba(0,0,0,0.35)", 8);
  s.strokeRect(pX + 16.5, pY + 16.5, 43, 23, 8, C.edge, 1);
  s.text("4K", pX + 38, pY + 32, { size: F.s, weight: 700, color: C.t1, anchor: "middle" });

  // 右侧信息
  const ix = pX + pW + 48;
  label(s, "NIGHT NEVER ENDS · 2026", ix, py + 80, F.s, C.t3, 2);
  s.text(m.t, ix, py + 144, { size: F.d + 8, weight: 700, color: C.t1, ls: 1 });
  // 评分
  score(s, ix, py + 196, "9.4", F.h1);
  s.text("12.4 万人评分", ix + 132, py + 196, { size: F.s, color: C.t3 });
  s.text("·", ix + 252, py + 194, { size: F.s, color: C.t3 });
  s.text("#1 本周热播", ix + 272, py + 196, { size: F.s, color: C.neon, weight: 600 });
  metaRow(s, ix, py + 236, ["全 24 集", "剧情 / 悬疑", "45 分钟 / 集", "国语 · 中字"], F.s, C.t2);
  s.text("霓虹不熄，长夜将尽。一名夜班编辑在旧城追踪一封来自十年前的信，", ix, py + 280, { size: F.b + 1, color: C.t2 });
  s.text("牵出整座城市被掩埋的秘密与一群不肯睡去的人。", ix, py + 308, { size: F.b + 1, color: C.t2 });
  // 演职员
  s.text("导演", ix, py + 352, { size: F.s, color: C.t3 });
  s.text("陈默", ix + 48, py + 352, { size: F.s, color: C.t1, weight: 500 });
  s.text("主演", ix + 104, py + 352, { size: F.s, color: C.t3 });
  s.text("周砚 · 林夏 · 老曹", ix + 152, py + 352, { size: F.s, color: C.t1, weight: 500 });
  // 主按钮
  btnPrimary(s, ix, py + 392, 200, 56, "播放 第 08 集");
  btnGhost(s, ix + 216, py + 392, 160, 56, "加入片单", "plus");
  s.circle(ix + 410, py + 420, 28, "rgba(255,255,255,0.07)");
  s.strokeRect(ix + 382.5, py + 392.5, 55, 55, 28, C.edge2, 1);
  icon(s, "download", ix + 396, py + 406, 22, C.t2, 1.8);
  s.circle(ix + 470, py + 420, 28, "rgba(255,255,255,0.07)");
  s.strokeRect(ix + 442.5, py + 392.5, 55, 55, 28, C.edge2, 1);
  icon(s, "cast", ix + 456, py + 406, 22, C.t2, 1.8);

  /* 片源选择：玻璃胶囊 */
  const sy = py + ph + 40; // 780
  s.text("选择片源", 32, sy + 26, { size: F.h2, weight: 700, color: C.t1 });
  s.text("同一集的不同来源，选最流畅的那个", 32 + 108, sy + 26, { size: F.s, color: C.t3 });
  s.text("自动优选已开启", W - 32, sy + 26, { size: F.s, color: C.t2, anchor: "end" });
  const srcs = [
    ["Emby · 4K", "杜比视界 · 23 Mbps", true],
    ["Jellyfin · 1080P", "H.264 · 8 Mbps", false],
    ["WebDAV · 1080P", "H.265 · 6 Mbps", false],
    ["本地 · 4K", "原盘 · 58 Mbps", false],
  ];
  let sx = 32;
  srcs.forEach(([nm, d, on]) => {
    const w = 286, h = 76, y = sy + 52;
    if (on) {
      glow(s, sx + w / 2, y + h / 2, w * 0.72, C.neon, 0.13);
      glass(s, sx, y, w, h, 22, { tint: 0.15, edge: "rgba(198,255,61,0.7)" });
      s.strokeRect(sx + 3.5, y + 3.5, w - 7, h - 7, 19, "rgba(198,255,61,0.18)", 1);
    } else glass(s, sx, y, w, h, 22, { tint: 0.05, edge: C.edge2 });
    icon(s, on ? "check" : "server", sx + 22, y + 18, 20, on ? C.neon : C.t3, 2);
    s.text(nm, sx + 54, y + 34, { size: F.h3, weight: 600, color: on ? C.t1 : C.t2 });
    s.text(d, sx + 54, y + 56, { size: F.xs + 1, color: C.t3 });
    sx += w + 20;
  });

  /* 选集网格 */
  const ey = sy + 168; // 948
  s.text("选集", 32, ey + 26, { size: F.h2, weight: 700, color: C.t1 });
  s.text("全 24 集 · 更新至第 08 集", 32 + 64, ey + 26, { size: F.s, color: C.t3 });
  const gs = ["正序", "倒序"];
  gs.forEach((t, i) => {
    const x = W - 32 - 150 + i * 78;
    if (i === 0) { glass(s, x, ey + 4, 70, 32, 16, { tint: 0.14 }); s.text(t, x + 35, ey + 25, { size: F.s, weight: 600, color: C.t1, anchor: "middle" }); }
    else s.text(t, x + 35, ey + 25, { size: F.s, color: C.t3, anchor: "middle" });
  });
  glass(s, 32, ey + 52, W - 64, 412, 28, { tint: 0.06 });
  const shots = [MOVIES[0], MOVIES[2], MOVIES[3]];
  for (let i = 0; i < 12; i++) {
    const col = i % 6, row = Math.floor(i / 6);
    const x = 64 + col * 200, y = ey + 84 + row * 176;
    const ep = i + 1, cur = ep === 8, sm = shots[i % 3];
    if (cur) glow(s, x + 90, y + 56, 140, C.neon, 0.12);
    art(s, x, y, 180, 104, sm.t + "ep" + ep, { palette: sm.pal, grain: 0.15, seed: "e" + ep, radius: 14 });
    const sh = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "#000", 0.05], [1, "#000", 0.8]]);
    s.rect(x, y, 180, 104, `url(#${sh})`, 14);
    if (ep > 8) s.rect(x, y, 180, 104, "rgba(5,6,15,0.62)", 14);
    s.strokeRect(x + 0.5, y + 0.5, 179, 103, 14, cur ? "rgba(198,255,61,0.8)" : ep <= 8 ? C.edge2 : "rgba(255,255,255,0.06)", cur ? 1.5 : 1, cur || ep <= 8 ? "" : 'stroke-dasharray="4 4"');
    s.text(`第 ${String(ep).padStart(2, "0")} 集`, x + 12, y + 84, { size: F.b, weight: 650, color: C.t1 });
    s.text(cur ? "正在观看" : ep <= 8 ? "45:00" : "敬请期待", x + 168, y + 84, { size: F.xs + 1, color: cur ? C.neon : C.t2, anchor: "end", weight: cur ? 600 : 400 });
    s.text(epTitle(ep), x, y + 130, { size: F.s, color: cur ? C.t1 : ep <= 8 ? C.t2 : C.t3, weight: cur ? 600 : 400 });
    if (ep <= 8) s.text(epTime(ep), x + 180, y + 130, { size: F.xs + 1, color: C.t3, anchor: "end" });
  }
  s.text("展开全部 24 集", W / 2, ey + 428, { size: F.s, color: C.t2, anchor: "middle", weight: 500 });
  icon(s, "chevronD", W / 2 + 40, ey + 418, 14, C.t2, 2);

  /* 相似推荐 */
  const ry = ey + 520; // 1468
  s.text("喜欢这部剧的人也在看", 32, ry + 26, { size: F.h2, weight: 700, color: C.t1 });
  s.text("查看全部", W - 32, ry + 26, { size: F.s, color: C.t2, anchor: "end" });
  const rec = [MOVIES[2], MOVIES[3], MOVIES[5], MOVIES[4], MOVIES[1]];
  const rw = (W - 64 - 4 * 20) / 5;
  rec.forEach((m2, i) => {
    const x = 32 + i * (rw + 20), y = ry + 56, h = rw * 3 / 2;
    poster(s, x, y, rw, h, m2, { r: 18, sub: m2.d.split(" · ")[1] + " · " + m2.score + " 分" });
    s.text(m2.d.split(" · ").slice(1, 3).join(" · "), x, y + h + 24, { size: F.xs + 1, color: C.t3 });
  });

  // 版权条
  s.line(32, 1900, W - 32, 1900, "rgba(255,255,255,0.06)", 1);
  s.text("© 2026 DayDay · 原型展示", 32, 1936, { size: F.xs + 1, color: C.t3 });
  s.text("返回顶部", W - 32, 1936, { size: F.xs + 1, color: C.t3, anchor: "end" });

  s.save(path.join(OUT, "web-detail.svg"));
}
function epTitle(i) {
  const t = ["夜班公交", "十年前的来信", "旧城地图", "雨夜的信号", "雾中的人", "灯塔熄灭", "空白录音", "霓虹不熄", "第二条街", "对面楼的人", "黎明之前", "无人接听"];
  return t[(i - 1) % 12];
}
function epTime(i) { return ["46:12", "44:58", "45:30", "43:20", "47:01", "44:11", "45:00", "46:38", "44:47", "45:22", "46:05", "45:51"][(i - 1) % 12]; }

function phoneFrame(s, W, H) {
  // 状态栏
  s.text("9:41", 40, 50, { size: 15, weight: 600, color: C.t1 });
  // 信号 / wifi / 电池
  const x = 296;
  [4, 6, 8, 10].forEach((h, i) => s.rect(x + i * 4, 52 - h, 3, h, i < 3 ? C.t1 : "rgba(255,255,255,0.4)", 1));
  // wifi
  s.path("M326 48a10 10 0 0 1 14 0", "none", `stroke="${C.t1}" stroke-width="2" stroke-linecap="round"`);
  s.path("M329 51.5a6 6 0 0 1 8 0", "none", `stroke="${C.t1}" stroke-width="2" stroke-linecap="round"`);
  s.circle(333, 55, 1.6, C.t1);
  // battery
  s.strokeRect(352.5, 43.5, 22, 11, 3, "rgba(255,255,255,0.5)", 1);
  s.rect(354, 45, 16, 8, 2, C.t1);
  s.rect(375.5, 47, 1.5, 4, 0.7, "rgba(255,255,255,0.5)");
  // 灵动岛
  s.rect(W / 2 - 62, 12, 124, 34, 17, "#000");
}
function tabBar(s, x, y, w, active = 0, opt = {}) {
  glass(s, x, y, w, 72, 26, { tint: 0.13, edge: "rgba(255,255,255,0.20)" });
  const items = [["home", "首页"], ["film", "剧集"], ["grid", "排行"], ["bookmark", "片单"], ["user", "我的"]];
  items.forEach(([ic, t], i) => {
    const cx = x + w / 10 + i * (w / 5);
    const on = i === active;
    if (on) {
      s.rect(cx - 26, y + 10, 52, 30, "rgba(198,255,61,0.14)", 15);
      s.circle(cx, y - 2, 0, "none");
    }
    icon(s, ic, cx - 10, y + 15, 20, on ? C.neon : C.t3, on ? 2 : 1.8);
    s.text(t, cx, y + 56, { size: F.xs, color: on ? C.neon : C.t3, anchor: "middle", weight: on ? 600 : 400 });
  });
}
function buildAppHome() {
  const W = 390, H = 844;
  const s = new SVG(W, H, { font: FONT });
  backdrop(s, W, H);
  phoneFrame(s, W, H);
  s.rect(20, 66, 24, 24, C.neon, 8);
  s.path("M26 73l10 5-10 5z", C.ink);
  s.text("DayDay", 52, 85, { size: 18, weight: 700, color: C.t1 });
  icon(s, "bell", 318, 68, 22, C.t2, 1.8);
  s.circle(348, 74, 16, "rgba(255,255,255,0.12)");
  s.text("总", 348, 80, { size: F.s, weight: 600, color: C.t1, anchor: "middle" });
  glass(s, 20, 100, W - 40, 44, 22, { tint: 0.09 });
  icon(s, "search", 38, 112, 20, C.t3, 1.8);
  s.text("搜索片名、演员", 68, 127, { size: F.b, color: C.t3 });
  s.rect(304, 110, 70, 24, "rgba(255,255,255,0.10)", 12);
  icon(s, "signal", 311, 114, 16, C.neon, 2);
  s.text("语音", 331, 127, { size: F.xs + 1, color: C.t1, weight: 500 });

  const hx = 20, hy = 160, hw = W - 40, hh = 376;
  art(s, hx, hy, hw, hh, "长夜将尽", { mode: 1, palette: MOVIES[0].pal, grain: 0.3, radius: 26 });
  const g1 = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "#000", 0.32], [0.35, "#000", 0], [1, "#000", 0.6]]);
  s.rect(hx, hy, hw, hh, `url(#${g1})`, 26);
  s.strokeRect(hx + 0.5, hy + 0.5, hw - 1, hh - 1, 26, C.edge2, 1);
  glass(s, hx + 14, hy + 14, 84, 26, 13, { tint: 0.18 });
  s.circle(hx + 27, hy + 27, 3.5, C.neon);
  s.text("本周首播", hx + 37, hy + 31, { size: F.xs + 1, weight: 600, color: C.t1 });
  [0, 1, 2].forEach(i => s.circle(hx + hw / 2 - 16 + i * 16, hy + 27, i === 0 ? 3 : 2.5, i === 0 ? C.neon : "rgba(255,255,255,0.55)"));
  // 玻璃信息卡
  glass(s, hx + 12, hy + hh - 148, hw - 24, 136, 22, { tint: 0.13 });
  s.text("长夜将尽", hx + 30, hy + hh - 102, { size: 26, weight: 700, color: C.t1 });
  score(s, hx + 30, hy + hh - 74, "9.4", F.b);
  s.text("2026 · 悬疑 · 全 24 集", hx + 90, hy + hh - 74, { size: F.xs + 1, color: C.t2 });
  s.text("霓虹不熄，长夜将尽。一封来自十年前的来信", hx + 30, hy + hh - 52, { size: F.xs + 1, color: C.t2 });
  s.text("即将上线 · 4 个片源", hx + 30, hy + hh - 30, { size: F.xs + 1, color: C.t3 });
  glow(s, hx + hw - 50, hy + hh - 84, 44, C.neon, 0.3);
  s.circle(hx + hw - 50, hy + hh - 84, 24, C.neon);
  playIcon(s, hx + hw - 48, hy + hh - 84, 18, C.ink);

  let y = 574;
  s.text("继续观看", 20, y, { size: 18, weight: 700, color: C.t1 });
  s.text("全部", W - 20, y, { size: F.s, color: C.t3, anchor: "end" });
  const cont = [MOVIES[2], MOVIES[3], MOVIES[6]];
  cont.forEach((m, i) => {
    const x = 20 + i * 204, yy = y + 18, w = 192;
    const cc = s.clipRect(x, yy, w, 108, 16);
    art(s, x, yy, w, 108, m.t, { mode: m.mode, palette: m.pal, grain: 0.2, radius: 16 });
    s.rect(x, yy + 58, w, 50, "rgba(0,0,0,0.28)", 0, `clip-path="url(#${cc})"`);
    playIcon(s, x + w / 2, yy + 52, 18, "rgba(255,255,255,0.92)");
    s.strokeRect(x + 0.5, yy + 0.5, w - 1, 107, 16, C.edge2, 1);
    s.rect(x + 8, yy + 94, w - 16, 3, "rgba(255,255,255,0.22)", 1.5);
    s.rect(x + 8, yy + 94, (w - 16) * [0.42, 0.78, 0.25][i], 3, C.neon, 1.5);
    s.text(m.t, x, yy + 130, { size: F.b, color: C.t1, weight: 600 });
    s.text(["第 7 集 · 剩 23 分钟", "第 22 集 · 剩 6 分钟", "S02E03 · 剩 41 分钟"][i], x, yy + 148, { size: F.xs, color: C.t3 });
  });

  // 底部悬浮 tab
  tabBar(s, 16, H - 94, W - 32, 0);
  s.save(path.join(OUT, "app-home.svg"));
}
/* ================= 4. 手机详情 390×844 ================= */
function appDetail() {
  const W = 390, H = 844;
  const s = new SVG(W, H, { font: FONT });
  const m = MOVIES[0];
  backdrop(s, W, H);
  // 剧照（上部）
  art(s, 0, 0, W, 400, m.t, { mode: 1, palette: m.pal, grain: 0.25 });
  const g = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "#0A0C22", 0.35], [0.55, "#0A0C22", 0.15], [1, C.ink, 1]]);
  s.rect(0, 0, W, 410, `url(#${g})`);
  phoneFrame(s, W, H);
  // 悬浮返回
  glass(s, 16, 62, 40, 40, 20, { tint: 0.14 });
  icon(s, "chevronL", 26, 73, 18, C.t1, 2.2);
  glass(s, 334, 62, 40, 40, 20, { tint: 0.14 });
  icon(s, "more", 344, 73, 18, C.t1, 2);
  // 截图按钮（中部）
  glow(s, 195, 212, 60, "#000", 0.3);
  s.circle(195, 212, 30, "rgba(255,255,255,0.16)");
  s.strokeRect(195.5 - 29.5, 212.5 - 29.5, 59, 59, 29.5, "rgba(255,255,255,0.25)", 1);
  playIcon(s, 199, 212, 25, "#fff");

  // 主信息卡
  const cy = 330, cx = 16, cw = W - 32, ch = 198;
  glass(s, cx, cy, cw, ch, 26, { tint: 0.12 });
  s.text("长夜将尽", cx + 24, cy + 48, { size: 24, weight: 700, color: C.t1 });
  s.text("NIGHT NEVER ENDS", cx + 24, cy + 68, { size: F.xs, color: C.t3, ls: 2 });
  // 评分块
  score(s, cx + cw - 110, cy + 40, "9.4", F.h1);
  s.text("12.4万人", cx + cw - 24, cy + 68, { size: F.xs, color: C.t3, anchor: "end" });
  metaRow(s, cx + 24, cy + 92, ["2026", "悬疑", "全 24 集", "4K"], F.s, C.t2);
  s.text("霓虹不熄，长夜将尽。一名夜班编辑在旧城追踪", cx + 24, cy + 120, { size: F.s, color: C.t2 });
  s.text("一封来自十年前的信，牵出整座城市的秘密。", cx + 24, cy + 139, { size: F.s, color: C.t2 });
  btnPrimary(s, cx + 24, cy + 150, cw - 48, 42, "播放 第 08 集");
  // 操作行（放下方独立）
  const oy = cy + ch + 10;
  const ops = [["bookmark", "收藏"], ["download", "下载"], ["cast", "投屏"], ["message", "讨论"]];
  ops.forEach(([ic, t], i) => {
    const x = cx + 44 + i * ((cw - 88) / 3);
    icon(s, ic, x - 10, oy + 4, 20, C.t2, 1.8);
    s.text(t, x, oy + 36, { size: F.xs, color: C.t3, anchor: "middle" });
  });

  // 片源切换胶囊
  const sy = oy + 58;
  s.text("片源", cx + 4, sy + 12, { size: F.s, weight: 600, color: C.t2 });
  const srcs = ["Emby 4K", "Jellyfin", "WebDAV", "本地"];
  let sx = cx + 48;
  srcs.forEach((t, i) => {
    const w = s.tw(t, F.xs + 1) + 30, h = 30;
    if (i === 0) { neonPill(s, sx, sy - 10, w, h, t, F.xs + 1); }
    else ghostPill(s, sx, sy - 10, w, h, t, F.xs + 1);
    sx += w + 8;
  });

  // 选集横滑
  const ey = sy + 44;
  s.text("选集", cx + 4, ey + 12, { size: F.h3, weight: 700, color: C.t1 });
  s.text("更新至 08", cx + 54, ey + 12, { size: F.xs + 1, color: C.t3 });
  s.text("全部 24 集", W - cx - 4, ey + 12, { size: F.s, color: C.t3, anchor: "end" });
  for (let i = 0; i < 5; i++) {
    const x = cx + i * 72, yy = ey + 26, w = 64, h = 64, cur = i === 2;
    if (cur) {
      glow(s, x + w / 2, yy + h / 2, 50, C.neon, 0.16);
      s.rect(x, yy, w, h, "rgba(198,255,61,0.14)", 16);
      s.strokeRect(x + 0.5, yy + 0.5, w - 1, h - 1, 16, "rgba(198,255,61,0.85)", 1.5);
      s.text(String(i + 6).padStart(2, "0"), x + w / 2, yy + 32, { size: F.h2, weight: 700, color: C.neon, anchor: "middle" });
      s.text("播放中", x + w / 2, yy + 50, { size: F.xs - 1, color: C.neon, anchor: "middle" });
    } else {
      glass(s, x, yy, w, h, 16, { tint: 0.05, edge: C.edge2 });
      s.text(String(i + 6).padStart(2, "0"), x + w / 2, yy + 32, { size: F.h2, weight: 600, color: C.t1, anchor: "middle" });
      s.text(i < 2 ? "已看" : "未看", x + w / 2, yy + 50, { size: F.xs - 1, color: C.t3, anchor: "middle" });
    }
  }

  tabBar(s, 16, H - 94, W - 32, 1);
  s.save(path.join(OUT, "app-detail.svg"));
}

/* ================= 5. 手机播放 390×844 ================= */
function appPlayer() {
  const W = 390, H = 844;
  const s = new SVG(W, H, { font: FONT });
  const m = MOVIES[0];
  s.rect(0, 0, W, H, "#05060F");
  // 上半 16:9 画面
  const vh = W * 9 / 16; // 219.4
  art(s, 0, 60, W, vh, m.t + "p", { mode: 1, palette: m.pal, grain: 0.25, seed: "p" });
  const gtop = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "#000", 0.6], [1, "#000", 0]]);
  s.rect(0, 60, W, 90, `url(#${gtop})`);
  const gbot = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "#000", 0], [1, "#000", 0.55]]);
  s.rect(0, 60 + vh - 60, W, 60, `url(#${gbot})`);
  phoneFrame(s, W, H);
  // 顶部工具
  icon(s, "chevronL", 20, 74, 22, C.t1, 2.2);
  s.text("第 08 集 · 霓虹不熄", 52, 90, { size: F.b, weight: 600, color: C.t1 });
  icon(s, "cast", 300, 74, 22, C.t1, 1.8);
  icon(s, "more", 344, 74, 22, C.t1, 1.8);
  // 暂停图标（中部）
  s.circle(W / 2, 60 + vh / 2, 26, "rgba(0,0,0,0.35)");
  icon(s, "pause", W / 2 - 10, 60 + vh / 2 - 10, 20, "#fff", 2);
  // 悬浮玻璃控制条（在画面下沿）
  const cx = 16, cy = 60 + vh - 34, cw = W - 32, ch = 136;
  glow(s, W / 2, cy + ch / 2, 200, C.neon, 0.06);
  glass(s, cx, cy, cw, ch, 24, { tint: 0.12, edge: "rgba(255,255,255,0.18)" });
  // 进度
  const p = 0.56;
  s.rect(cx + 20, cy + 28, cw - 40, 4, "rgba(255,255,255,0.16)", 2);
  s.rect(cx + 20, cy + 28, (cw - 40) * p, 4, C.neon, 2);
  glow(s, cx + 20 + (cw - 40) * p, cy + 30, 12, C.neon, 0.6);
  s.circle(cx + 20 + (cw - 40) * p, cy + 30, 6, C.neon);
  s.text("24:12", cx + 20, cy + 54, { size: F.xs + 1, color: C.t1, weight: 500 });
  s.text("46:38", cx + cw - 132, cy + 54, { size: F.xs + 1, color: C.t2, anchor: "end" });
  glass(s, cx + cw - 116, cy + 40, 96, 28, 14, { tint: 0.16, edge: "rgba(198,255,61,0.5)" });
  s.text("下一集 09", cx + cw - 68, cy + 58, { size: F.xs, weight: 600, color: C.neon, anchor: "middle" });
  // 控制按钮
  const by = cy + 84;
  icon(s, "skipB", cx + 44, by - 10, 24, C.t1, 2);
  glow(s, cx + cw / 2, by, 40, C.neon, 0.28);
  s.circle(cx + cw / 2, by, 26, C.neon);
  icon(s, "pause", cx + cw / 2 - 9, by - 9, 18, C.ink, 2);
  icon(s, "skipF", cx + cw - 68, by - 10, 24, C.t1, 2);
  icon(s, "subtitle", cx + cw - 132, by - 10, 22, C.t2, 1.8);

  // 下半选集面板
  const py = cy + ch + 18;
  glass(s, 0, py - 8, W, H - py + 8, 30, { tint: 0.08 });
  s.rect(0, py - 8, W, 20, "rgba(255,255,255,0)", 0);
  s.text("选集", 24, py + 40, { size: F.h2, weight: 700, color: C.t1 });
  s.text("全 24 集", 24 + 48, py + 40, { size: F.xs + 1, color: C.t3 });
  const tb = ["正序", "倒序"];
  tb.forEach((t, i) => {
    if (i === 0) { glass(s, 210, py + 20, 60, 30, 15, { tint: 0.12 }); s.text(t, 240, py + 40, { size: F.s, color: C.t1, weight: 600, anchor: "middle" }); }
    else s.text(t, 304, py + 40, { size: F.s, color: C.t3, anchor: "middle" });
  });
  s.line(24, py + 62, W - 24, py + 62, "rgba(255,255,255,0.06)", 1);
  // 列表：当前第 8 集居中偏上
  const rows = [5, 6, 7, 8, 9];
  rows.forEach((ep, i) => {
    const ry = py + 74 + i * 46, cur = ep === 8;
    if (cur) {
      s.rect(16, ry, W - 32, 42, "rgba(198,255,61,0.12)", 14);
      s.strokeRect(16.5, ry + 0.5, W - 33, 41, 14, "rgba(198,255,61,0.45)", 1);
      s.rect(16, ry + 12, 3, 18, C.neon, 1.5);
    }
    const numColor = cur ? C.neon : C.t2;
    s.text(String(ep).padStart(2, "0"), 36, ry + 27, { size: F.h3, weight: 700, color: numColor });
    s.text(epTitle(ep), 70, ry + 26, { size: F.b, weight: cur ? 650 : 500, color: cur ? C.t1 : C.t2 });
    s.text(epTime(ep), W - 40, ry + 26, { size: F.xs + 1, color: C.t3, anchor: "end" });
    if (cur) {
      // 正在播放的声波
      [6, 12, 9, 14].forEach((h, k) => s.rect(W - 62 + k * 4, ry + 21 - h / 2, 2.5, h, C.neon, 1.2));
    } else if (ep < 8) icon(s, "check", W - 64, ry + 13, 16, C.t3, 2);
  });
  // 底栏入口
  s.rect(0, H - 84, W, 84, "rgba(5,6,15,0.6)");
  const ents = [["episode", "选集"], ["subtitle", "字幕"], ["cast", "投屏"], ["settings", "倍速 1.0x"]];
  ents.forEach(([ic, t], i) => {
    const x = W / 8 + i * (W / 4);
    icon(s, ic, x - 10, H - 66, 20, i === 0 ? C.neon : C.t2, 1.8);
    s.text(t, x, H - 34, { size: F.xs, color: i === 0 ? C.neon : C.t3, anchor: "middle" });
  });
  s.save(path.join(OUT, "app-player.svg"));
}

/* ================= 6. TV 大屏 1920×1080 ================= */
function tvHome() {
  const W = 1920, H = 1080;
  const s = new SVG(W, H, { font: FONT });
  backdrop(s, W, H);
  // 左侧玻璃竖导航
  const nx = 32, ny = 32, nw = 104, nh = H - 64;
  glass(s, nx, ny, nw, nh, 28, { tint: 0.08 });
  s.rect(nx + nw / 2 - 18, ny + 28, 36, 36, C.neon, 11);
  s.path(`M${nx + nw / 2 - 9} ${ny + 38}l20 8-20 8z`, C.ink);
  const navs = [["home", "首页", true], ["film", "剧集"], ["grid", "排行"], ["bookmark", "片单"], ["server", "片源"], ["settings", "设置"]];
  navs.forEach(([ic, t, on], i) => {
    const cx = nx + nw / 2, cy = ny + 120 + i * 92;
    if (on) {
      s.rect(cx - 32, cy - 24, 64, 76, "rgba(198,255,61,0.12)", 20);
      s.rect(cx - 40, cy - 4, 4, 36, C.neon, 2);
    }
    icon(s, ic, cx - 12, cy - 12, 24, on ? C.neon : C.t3, 1.8);
    s.text(t, cx, cy + 40, { size: F.s, color: on ? C.neon : C.t3, anchor: "middle", weight: on ? 600 : 400 });
  });
  s.circle(nx + nw / 2, ny + nh - 60, 20, "rgba(255,255,255,0.12)");
  s.text("总", nx + nw / 2, ny + nh - 54, { size: F.s, weight: 600, color: C.t1, anchor: "middle" });
  s.text("4P", nx + nw / 2, ny + nh - 26, { size: F.xs, color: C.t3, anchor: "middle" });

  // 右侧内容区
  const lx = nx + nw + 32, rw = W - lx - 48;
  // 顶部行：面包屑/时间
  s.text("今日推荐", lx, 60, { size: F.s, color: C.t3, ls: 2 });
  s.text("20:24", W - 48, 60, { size: F.s, color: C.t3, anchor: "end" });
  s.text("周日", W - 100, 60, { size: F.s, color: C.t3, anchor: "end" });

  // 大屏 Hero（右侧 2/3），左侧文案
  const hy = 84, hh = 470, hw = rw;
  art(s, lx, hy, hw, hh, "长夜将尽", { mode: 1, palette: MOVIES[0].pal, grain: 0.3, radius: 32 });
  const gL = s.gDef("lin", `x1="0" y1="0" x2="1" y2="0"`, [[0, "#080A1A", 0.85], [0.45, "#080A1A", 0.25], [1, "#080A1A", 0]]);
  s.rect(lx, hy, hw, hh, `url(#${gL})`, 32);
  const gB = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "#080A1A", 0.2], [0.7, "#080A1A", 0], [1, "#080A1A", 0.5]]);
  s.rect(lx, hy, hw, hh, `url(#${gB})`, 32);
  s.strokeRect(lx + 0.5, hy + 0.5, hw - 1, hh - 1, 32, C.edge2, 1);
  glass(s, lx + 64, hy + 56, 132, 34, 17, { tint: 0.16 });
  s.circle(lx + 84, hy + 73, 4, C.neon);
  s.text("今晚 8 点上线", lx + 96, hy + 78, { size: F.s, weight: 600, color: C.t1 });
  s.text("长夜将尽", lx + 64, hy + 220, { size: 72, weight: 700, color: C.t1, ls: 4 });
  s.text("NIGHT NEVER ENDS", lx + 66, hy + 258, { size: F.s, color: C.t3, ls: 6 });
  s.text("霓虹不熄，长夜将尽。一名夜班编辑在旧城追踪一封来自十年前的信，", lx + 64, hy + 312, { size: F.h3, color: C.t2 });
  s.text("牵出整座城市被掩埋的秘密。", lx + 64, hy + 344, { size: F.h3, color: C.t2 });
  btnPrimary(s, lx + 64, hy + 392, 196, 60, "立即播放");
  btnGhost(s, lx + 276, hy + 392, 172, 60, "加入片单", "plus");
  [0, 1, 2].forEach(i => s.circle(lx + hw - 56 - (2 - i) * 20, hy + hh - 32, i === 0 ? 4 : 3, i === 0 ? C.neon : "rgba(255,255,255,0.4)"));
  // Hero 右侧玻璃信息面板
  const px = lx + hw - 380, py = hy + 56, pw = 320, ph = 408;
  glass(s, px, py, pw, ph, 24, { tint: 0.12 });
  s.text("影片信息", px + 24, py + 40, { size: F.xs + 1, color: C.t3, weight: 600, ls: 2 });
  score(s, px + 24, py + 88, "9.4", 28);
  s.text("本周第 1 名", px + pw - 24, py + 88, { size: F.s, color: C.neon, weight: 600, anchor: "end" });
  s.line(px + 24, py + 112, px + pw - 24, py + 112, "rgba(255,255,255,0.1)", 1);
  [["导演", "陈默"], ["主演", "周砚 / 林夏"], ["类型", "悬疑 · 剧情"], ["集数", "全 24 集"]].forEach(([k, v], i) => {
    s.text(k, px + 24, py + 148 + i * 30, { size: F.s, color: C.t3 });
    s.text(v, px + 88, py + 148 + i * 30, { size: F.s, color: C.t1, weight: 500 });
  });
  glass(s, px + 24, py + 264, pw - 48, 52, 14, { tint: 0.06, edge: C.edge2 });
  icon(s, "server", px + 40, py + 278, 22, C.neon, 1.7);
  s.text("Emby · 4K 杜比视界", px + 72, py + 296, { size: F.b, weight: 600, color: C.t1 });
  s.text("遥控器方向键  选择 · OK 确认", px + 24, py + 352, { size: F.xs + 1, color: C.t3 });
  s.text("返回", px + 24, py + 384, { size: F.xs + 1, color: C.t3 });
  s.circle(px + pw - 40, py + 378, 12, "rgba(255,255,255,0.10)");
  s.text("B", px + pw - 40, py + 382, { size: F.xs, color: C.t1, anchor: "middle", weight: 600 });

  // 轨道一：热播榜（第一张为焦点态）
  const r1y = hy + hh + 40; // 644
  s.text("今日热门", lx, r1y + 24, { size: F.h2, weight: 700, color: C.t1 });
  s.text("全集", lx + 160, r1y + 24, { size: F.s, color: C.neon });
  s.text("查看全部", W - 48, r1y + 24, { size: F.s, color: C.t3, anchor: "end" });
  const row = [MOVIES[0], MOVIES[4], MOVIES[3], MOVIES[2], MOVIES[5]];
  const cw3 = (rw - 4 * 24) / 5, chh = cw3 * 9 / 16;
  row.forEach((m, i) => {
    const x = lx + i * (cw3 + 24), y = r1y + 56;
    if (i === 0) {
      // 焦点：外发光 + 霓虹描边
      glow(s, x + cw3 / 2, y + chh / 2, cw3 * 0.72, C.neon, 0.14);
      art(s, x, y, cw3, chh, m.t, { mode: m.mode, palette: m.pal, grain: 0.25 });
      s.strokeRect(x + 1.5, y + 1.5, cw3 - 3, chh - 3, 18, C.neon, 3);
      s.strokeRect(x - 3.5, y - 3.5, cw3 + 7, chh + 7, 21, "rgba(198,255,61,0.35)", 2);
      s.text(m.t, x, y + chh + 28, { size: F.h3, weight: 700, color: C.neon });
      s.text(m.d.split(" · ").slice(1, 3).join(" · ") + " · " + m.score + " 分", x, y + chh + 50, { size: F.xs + 1, color: C.t2 });
    } else {
      art(s, x, y, cw3, chh, m.t, { mode: m.mode, palette: m.pal, grain: 0.25 });
      s.strokeRect(x + 0.5, y + 0.5, cw3 - 1, chh - 1, 16, C.edge2, 1);
      s.text(m.t, x, y + chh + 28, { size: F.b, weight: 600, color: C.t1 });
      s.text(m.score + " 分", x + cw3, y + chh + 28, { size: F.xs + 1, color: C.t3, anchor: "end" });
    }
  });

  // 轨道二：继续观看（一行横排）+ 片源
  const r2y = r1y + 56 + chh + 56;
  s.text("继续观看", lx, r2y + 24, { size: F.h2, weight: 700, color: C.t1 });
  const cont = [MOVIES[2], MOVIES[3], MOVIES[6], MOVIES[1]];
  const contW = 220, contH = 124;
  cont.forEach((m, i) => {
    const x = lx + i * (contW + 20), y = r2y + 48;
    art(s, x, y, contW, contH, m.t + "cont", { mode: m.mode, palette: m.pal, grain: 0.2, radius: 14 });
    const sh = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "#000", 0], [0.5, "#000", 0.08], [1, "#000", 0.82]]);
    s.rect(x, y, contW, contH, `url(#${sh})`, 14);
    s.strokeRect(x + 0.5, y + 0.5, contW - 1, contH - 1, 14, C.edge2, 1);
    s.text(m.t, x + 12, y + contH - 42, { size: F.b, weight: 600, color: C.t1 });
    s.text(["E07", "E22", "S2E3", "E11"][i], x + contW - 12, y + contH - 42, { size: F.xs, color: C.t2, anchor: "end" });
    s.text(["第 7 集 · 剩 23 分钟", "第 22 集 · 剩 6 分钟", "第 3 期 · 剩 41 分钟", "第 11 集 · 剩 4 分钟"][i], x + 12, y + contH - 24, { size: F.xs, color: C.t3 });
    s.rect(x + 12, y + contH - 12, contW - 24, 3, "rgba(255,255,255,0.2)", 1.5);
    s.rect(x + 12, y + contH - 12, (contW - 24) * [0.42, 0.78, 0.25, 0.9][i], 3, C.neon, 1.5);
  });
  // 右侧片源胶囊
  const sx = W - 48 - 336, sy = r2y + 48;
  glass(s, sx, sy, 336, 124, 22, { tint: 0.08 });
  s.text("片源", sx + 20, sy + 30, { size: F.s, weight: 600, color: C.t2 });
  const srcs = ["Emby", "Jellyfin", "WebDAV", "本地"];
  srcs.forEach((t, i) => {
    const w = 70, h = 30, x = sx + 20 + (i % 2) * 78, y = sy + 44 + Math.floor(i / 2) * 38;
    if (i === 0) neonPill(s, x, y, w, h, t, F.xs + 1);
    else ghostPill(s, x, y, w, h, t, F.xs + 1);
  });
  glass(s, sx + 184, sy + 44, 132, 64, 14, { tint: 0.05, edge: C.edge2 });
  icon(s, "server", sx + 200, sy + 56, 18, C.neon, 1.7);
  s.text("2,841 部", sx + 226, sy + 70, { size: F.b, weight: 600, color: C.t1 });
  s.text("3 个源在线 · 1 个离线", sx + 200, sy + 96, { size: F.xs + 1, color: C.t3 });
  s.save(path.join(OUT, "tv-home.svg"));
}

/* ---------- 运行 ---------- */
fs.mkdirSync(OUT, { recursive: true });
/* ================= 1. Web 首页 1280×2600 ================= */
function webHome() {
  const W = 1280, H = 2600;
  const s = new SVG(W, H, { font: FONT });
  backdrop(s, W, H);

  /* 顶部导航：悬浮玻璃条 */
  glass(s, 32, 20, W - 64, 64, 18, { tint: 0.08 });
  s.rect(56, 36, 32, 32, C.neon, 10);
  s.path("M66 44l14 8-14 8z", C.ink);
  s.text("DayDay", 98, 60, { size: 20, weight: 700, color: C.t1 });
  const nav = ["发现", "剧集", "电影", "综艺", "动漫", "排行榜", "我的"];
  let nx = 300;
  nav.forEach((t, i) => {
    if (i === 0) {
      s.rect(nx - 16, 40, s.tw(t, F.b) + 32, 24, "rgba(255,255,255,0.10)", 12);
      s.rect(nx - 16, 64, s.tw(t, F.b) + 32, 2, C.neon, 1);
    }
    s.text(t, nx, 57, { size: F.b, weight: i === 0 ? 600 : 500, color: i === 0 ? C.t1 : C.t2 });
    nx += s.tw(t, F.b) + 40;
  });
  s.rect(820, 32, 280, 40, "rgba(255,255,255,0.07)", 20);
  s.strokeRect(820.5, 32.5, 279, 39, 20, C.edge2, 1);
  icon(s, "search", 838, 43, 18, C.t3, 1.8);
  s.text("搜索片名、演员、片源", 866, 57, { size: F.s, color: C.t3 });
  s.text("⌘K", 1078, 57, { size: F.xs + 1, color: C.t3 });
  icon(s, "bell", 1136, 42, 20, C.t2, 1.8);
  s.circle(1188, 52, 18, "rgba(255,255,255,0.12)");
  s.text("总", 1188, 58, { size: F.b, weight: 600, color: C.t1, anchor: "middle" });

  /* 首屏：16:9 大画幅 */
  const hx = 32, hy = 112, hw = W - 64, hh = 684;
  const hero = MOVIES[0];
  art(s, hx, hy, hw, hh, hero.t, { mode: hero.mode, palette: hero.pal, grain: 0.25, radius: 28 });
  const hgL = s.gDef("lin", `x1="0" y1="0" x2="1" y2="0"`, [[0, "#080A1A", 0.78], [0.36, "#080A1A", 0.18], [0.62, "#080A1A", 0]]);
  s.rect(hx, hy, hw, hh, `url(#${hgL})`);
  const hgB = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "#080A1A", 0.3], [0.32, "#080A1A", 0], [1, "#080A1A", 0.4]]);
  s.rect(hx, hy, hw, hh, `url(#${hgB})`);
  s.strokeRect(hx + 0.5, hy + 0.5, hw - 1, hh - 1, 28, C.edge2, 1);

  // 左侧文案
  glass(s, hx + 64, hy + 72, 184, 34, 17, { tint: 0.14 });
  s.circle(hx + 86, hy + 89, 4, C.neon);
  s.text("本周首播 · 独播", hx + 100, hy + 94, { size: F.s, weight: 600, color: C.t1 });
  s.text(hero.t, hx + 64, hy + 232, { size: 68, weight: 700, color: C.t1, ls: 4 });
  s.text(hero.en, hx + 68, hy + 266, { size: F.s, weight: 500, color: C.t3, ls: 4 });
  s.text("一名夜班编辑在旧城追踪一封来自十年前的来信，", hx + 64, hy + 320, { size: F.h3, color: C.t2, weight: 400 });
  s.text("牵出整座城市被掩埋的秘密。", hx + 64, hy + 350, { size: F.h3, color: C.t2, weight: 400 });
  metaRow(s, hx + 64, hy + 402, ["9.4 分", "2026", "剧情 / 悬疑", "全 24 集 · 4K"], F.s, C.t2);
  btnPrimary(s, hx + 64, hy + 440, 172, 56, "立即播放");
  btnGhost(s, hx + 252, hy + 440, 152, 56, "加入片单", "plus");
  // 切换序号
  ["01", "02", "03"].forEach((d, i) => {
    const dx = hx + hw - 64 - (2 - i) * 48;
    s.text(d, dx, hy + hh - 44, { size: F.s, weight: 700, color: i === 0 ? C.neon : C.t3 });
    if (i === 0) s.rect(dx - 2, hy + hh - 34, 28, 2, C.neon, 1);
  });

  // 右侧玻璃信息卡（人物之后 1/3 处）
  const cx = hx + hw - 408, cy = hy + hh / 2 - 208, cw = 360, ch = 416;
  glass(s, cx, cy, cw, ch, 26, { tint: 0.12, edge: "rgba(255,255,255,0.18)" });
  s.text("影片信息", cx + 28, cy + 44, { size: F.xs + 1, color: C.t3, weight: 600, ls: 2 });
  s.text("即将上线", cx + cw - 28, cy + 44, { size: F.s, color: C.neon, weight: 600, anchor: "end" });
  s.line(cx + 28, cy + 64, cx + cw - 28, cy + 64, "rgba(255,255,255,0.10)", 1);
  s.text(hero.t, cx + 28, cy + 110, { size: 28, weight: 700, color: C.t1 });
  score(s, cx + 28, cy + 150, "9.4", 24);
  s.text("/ 10", cx + 104, cy + 150, { size: F.s, color: C.t3 });
  s.text("12.4 万人评分", cx + cw - 28, cy + 150, { size: F.xs + 1, color: C.t3, anchor: "end" });
  s.text("导演 陈默 · 主演 周砚 / 林夏 / 老曹", cx + 28, cy + 188, { size: F.s, color: C.t2 });
  s.text("编剧 顾西 · 摄影 白舟 · 45 分钟 / 集", cx + 28, cy + 212, { size: F.s, color: C.t2 });
  glass(s, cx + 28, cy + 236, cw - 56, 56, 16, { tint: 0.06, edge: C.edge2 });
  icon(s, "server", cx + 44, cy + 251, 24, C.neon, 1.7);
  s.text("Emby · 4K 杜比视界", cx + 78, cy + 261, { size: F.b, weight: 600, color: C.t1 });
  s.text("4 个片源可用", cx + cw - 44, cy + 261, { size: F.xs + 1, color: C.t3, anchor: "end" });
  s.text("自动优选 · 23 Mbps", cx + 78, cy + 281, { size: F.xs, color: C.t3 });
  btnPrimary(s, cx + 28, cy + 308, cw - 56, 54, "查看详情");
  [["bookmark", "收藏"], ["cast", "分享"], ["download", "下载"]].forEach(([ic, t], i) => {
    const x = cx + cw / 6 + (i * cw) / 3;
    icon(s, ic, x - 9, cy + 380, 18, C.t2, 1.8);
    s.text(t, x + 14, cy + 394, { size: F.s, color: C.t2, weight: 500 });
  });

  /* 继续观看（紧跟首屏） */
  let y = 872;
  s.text("继续观看", 40, y, { size: F.h1, weight: 700, color: C.t1 });
  s.text("从上次停下的地方接着看", 40 + 136, y, { size: F.b, color: C.t3 });
  s.text("全部记录", W - 40, y, { size: F.b, color: C.t2, anchor: "end" });
  const cont = [
    { m: MOVIES[2], p: 0.42, ep: "E07" },
    { m: MOVIES[3], p: 0.78, ep: "E22", hint: "剩 6 分钟" },
    { m: MOVIES[6], p: 0.25, ep: "S02E03", hint: "剩 41 分钟" },
    { m: MOVIES[1], p: 0.9, ep: "E11", hint: "剩 4 分钟" },
  ];
  const cw2 = (W - 80 - 3 * 24) / 4;
  cont.forEach((c, i) => posterProgress(s, 40 + i * (cw2 + 24), y + 28, cw2, c.m, { p: c.p, ep: c.ep, hint: c.hint || "剩 23 分钟" }));

  /* 排行榜玻璃面板：前 5 */
  const ry = 1256, rh = 400;
  glass(s, 32, ry, W - 64, rh, 28, { tint: 0.07 });
  s.text("本周热榜", 72, ry + 64, { size: 32, weight: 700, color: C.t1 });
  s.text("全站热度 Top 5 · 每周一更新", 72 + 172, ry + 64, { size: F.b, color: C.t3 });
  ["今日", "本周", "本月"].forEach((t, i) => {
    const sx = 880 + i * 104;
    if (i === 1) glass(s, sx, ry + 34, 92, 40, 20, { tint: 0.16, edge: "rgba(255,255,255,0.24)" });
    s.text(t, sx + 46, ry + 60, { size: F.b, weight: i === 1 ? 650 : 500, color: i === 1 ? C.t1 : C.t3, anchor: "middle" });
  });
  s.text("完整榜单", W - 84, ry + 60, { size: F.s, color: C.t2, anchor: "end" });
  icon(s, "chevronR", W - 76, ry + 47, 16, C.t2, 2);
  s.line(72, ry + 100, W - 72, ry + 100, "rgba(255,255,255,0.08)", 1);
  const items = [MOVIES[0], MOVIES[4], MOVIES[3], MOVIES[2], MOVIES[5]];
  const colW = (W - 144 - 4 * 24) / 5;
  const pw = colW - 88;
  items.forEach((m, i) => {
    const ix = 72 + i * (colW + 24), iy = ry + 132, ph = pw * 9 / 16;
    poster(s, ix + 88, iy, pw, ph, m, { title: false, r: 16, grain: 0.25 });
    rankNum(s, String(i + 1).padStart(2, "0"), ix, iy + ph, 76, i === 0);
    s.text(m.t, ix + 88, iy + ph + 30, { size: F.h3, weight: 650, color: C.t1 });
    s.text(m.score + " 分", ix + colW - 8, iy + ph + 30, { size: F.s, weight: 700, color: C.neon, anchor: "end" });
    s.text(`热度 ${(98.6 - i * 6.3).toFixed(1)}`, ix + 88, iy + ph + 54, { size: F.xs + 1, color: C.t3 });
    s.rect(ix + 88, iy + ph + 72, pw, 3, "rgba(255,255,255,0.10)", 1.5);
    s.rect(ix + 88, iy + ph + 72, pw * (1 - i * 0.13), 3, i === 0 ? C.neon : "rgba(255,255,255,0.35)", 1.5);
  });

  /* 热播综艺 */
  y = 1736;
  s.text("热播综艺", 40, y, { size: F.h1, weight: 700, color: C.t1 });
  const tags = ["全部", "真人秀", "美食", "脱口秀"];
  let tx = 40 + 144;
  tags.forEach((t, i) => {
    const w = s.tw(t, F.s) + 32;
    if (i === 0) { s.rect(tx, y - 22, w, 32, "rgba(198,255,61,0.14)", 16); s.strokeRect(tx + 0.5, y - 21.5, w - 1, 31, 16, "rgba(198,255,61,0.55)", 1); s.text(t, tx + w / 2, y, { size: F.s, weight: 600, color: C.neon, anchor: "middle" }); }
    else { glass(s, tx, y - 22, w, 32, 16, { tint: 0.05, edge: C.edge2 }); s.text(t, tx + w / 2, y, { size: F.s, weight: 500, color: C.t2, anchor: "middle" }); }
    tx += w + 12;
  });
  s.text("查看全部", W - 40, y, { size: F.b, color: C.t2, anchor: "end" });
  const v = [MOVIES[6], MOVIES[7], MOVIES[3], MOVIES[4], MOVIES[2]];
  const vw = (W - 80 - 4 * 20) / 5;
  v.forEach((m, i) => {
    const x = 40 + i * (vw + 20), yy = y + 28, ph = vw * 9 / 16;
    art(s, x, yy, vw, ph, m.t + "v", { mode: m.mode, palette: m.pal, grain: 0.25, radius: 16 });
    s.strokeRect(x + 0.5, yy + 0.5, vw - 1, ph - 1, 16, C.edge2, 1);
    if (i === 0) {
      s.rect(x + 12, yy + 12, 64, 22, "rgba(198,255,61,0.18)", 11);
      s.strokeRect(x + 12.5, yy + 12.5, 63, 21, 11, "rgba(198,255,61,0.6)", 1);
      s.text("本周更新", x + 44, yy + 27, { size: F.xs, weight: 650, color: C.neon, anchor: "middle" });
    }
    s.text(m.t, x, yy + ph + 28, { size: F.h3, weight: 600, color: C.t1 });
    s.text(i === 0 ? "S02 E08 · 已更新" : m.d.split(" · ").slice(-1)[0], x, yy + ph + 50, { size: F.s, color: C.t3 });
    s.text(m.score + " 分", x + vw, yy + ph + 28, { size: F.s, weight: 700, color: C.neon, anchor: "end" });
  });

  /* 片源玻璃胶囊行 */
  y = 2096;
  glass(s, 32, y, W - 64, 168, 28, { tint: 0.07 });
  s.text("你的片源", 72, y + 52, { size: F.h2, weight: 700, color: C.t1 });
  s.text("已连接 3 个媒体服务器，共 2,841 部影片", 72, y + 82, { size: F.s, color: C.t3 });
  const srcs = [
    ["Emby", "在线 · 4K", true, "server"],
    ["Jellyfin", "在线", true, "server"],
    ["WebDAV", "在线", true, "lock"],
    ["本地磁盘", "2.1 TB", false, "download"],
  ];
  let sx = 72;
  srcs.forEach(([nm, st, on, ic], i) => {
    const w = 168, h = 56;
    if (i === 0) {
      glass(s, sx, y + 100, w, h, 18, { tint: 0.14, edge: "rgba(198,255,61,0.55)" });
    } else glass(s, sx, y + 100, w, h, 18, { tint: 0.05, edge: C.edge2 });
    icon(s, ic, sx + 20, y + 118, 20, i === 0 ? C.neon : C.t2, 1.7);
    s.text(nm, sx + 52, y + 128, { size: F.b, weight: 600, color: C.t1 });
    s.text(st, sx + 52, y + 146, { size: F.xs + 1, color: C.t3 });
    if (on) s.circle(sx + w - 22, y + 122, 3.5, C.neon);
    sx += w + 16;
  });
  s.strokeRect(1144.5, y + 100.5, 103, 55, 18, "rgba(255,255,255,0.18)", 1, 'stroke-dasharray="5 5"');
  icon(s, "plus", 1166, y + 118, 20, C.neon, 2);
  s.text("添加", 1194, y + 136, { size: F.b, weight: 500, color: C.t1 });

  /* 页脚 */
  const fy = 2438;
  s.line(32, fy, W - 32, fy, "rgba(255,255,255,0.08)", 1);
  s.rect(40, fy + 48, 28, 28, C.neon, 8);
  s.path("M49 55l12 7-12 7z", C.ink);
  s.text("DayDay", 78, fy + 69, { size: F.h3, weight: 700, color: C.t1 });
  s.text("一起看，才算看完。", 40, fy + 106, { size: F.s, color: C.t3 });
  const cols = [
    ["产品", ["首页发现", "排行榜", "片源管理", "投屏"]],
    ["内容", ["剧集", "电影", "综艺", "动漫"]],
    ["关于", ["帮助中心", "用户协议", "隐私政策", "联系我们"]],
  ];
  cols.forEach(([hd, list], i) => {
    const x = 640 + i * 200;
    s.text(hd, x, fy + 58, { size: F.s, weight: 600, color: C.t1 });
    list.forEach((t, j) => s.text(t, x, fy + 90 + j * 28, { size: F.s, color: C.t3 }));
  });
  s.line(32, fy + 216, W - 32, fy + 216, "rgba(255,255,255,0.06)", 1);
  s.text("© 2026 DayDay · 仅作原型展示 · 所有片名与人物均为虚构", 40, fy + 244, { size: F.xs + 1, color: C.t3 });
  s.text("简体中文   ·   深色模式", W - 40, fy + 244, { size: F.xs + 1, color: C.t3, anchor: "end" });

  s.save(path.join(OUT, "web-home.svg"));
}

const PAGES = { "1": webHome, "2": webDetail, "3": buildAppHome, "4": appDetail, "5": appPlayer, "6": tvHome };
module.exports = { SVG, PATHS, C, F, FONT, MOVIES, art, backdrop, glass, glow, halo, neonPill, ghostPill, label, playIcon, btnPrimary, btnGhost, score, scoreRight, metaRow, poster, posterProgress, rankNum, epTitle, epTime, phoneFrame, tabBar, icon, hash };
// 直接运行：node build.js [页面编号] 逐页写出；被 pages2.js require 时不执行
if (require.main === module) {
  const only = process.argv[2];
  for (const [k, f] of Object.entries(PAGES)) if (!only || only === k) f();
  console.log("done");
}
