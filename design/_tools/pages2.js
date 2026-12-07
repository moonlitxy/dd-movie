/* pages2.js — 设计五 玻璃霓虹：补齐全套页面
 * 复用 build.js 的主题、玻璃、按钮、海报等构件；用该文件末尾的 module.exports 取得。
 * 输出到 ../（design-5 根目录）。
 */
const path = require("path");
const core = require("./build.js");
const { SVG } = require("./kit.js");
const { PATHS } = core;
const C = core.C, F = core.F, FONT = core.FONT, MOVIES = core.MOVIES;
const { backdrop, glass, glow, halo, neonPill, ghostPill, label, playIcon, btnPrimary, btnGhost,
  score, scoreRight, metaRow, poster, posterProgress, rankNum, epTitle, epTime, phoneFrame, tabBar, icon, hash, art } = core;
const OUT = __dirname + "/../";
const n = v => Math.round(v * 10) / 10;

/* ---------- 通用小件 ---------- */
// 画一段被圆角矩形容器裁切的画面（先记下已有正文，画完再包一层 clip，放回原处）
function clipArt(s, x, y, w, h, r, draw) {
  const before = s.take();
  draw();
  const inner = s.take().join("");
  s.stack(before);
  s.put(`<g clip-path="url(#${s.clipRect(x, y, w, h, r)})">${inner}</g>`);
}
function navBar(s, W, active = "发现", light = false) {
  glass(s, 32, 20, W - 64, 64, 18, { tint: 0.08 });
  s.rect(56, 36, 32, 32, C.neon, 10);
  s.path("M66 44l14 8-14 8z", C.ink);
  s.text("DayDay", 98, 60, { size: 20, weight: 700, color: C.t1 });
  const nav = ["发现", "剧集", "电影", "综艺", "排行榜", "片单", "我的"];
  let nx = 300;
  nav.forEach(t => {
    const on = t === active;
    if (on) {
      s.rect(nx - 16, 40, s.tw(t, F.b) + 32, 24, "rgba(255,255,255,0.10)", 12);
      s.rect(nx - 16, 64, s.tw(t, F.b) + 32, 2, C.neon, 1);
    }
    s.text(t, nx, 57, { size: F.b, weight: on ? 600 : 500, color: on ? C.t1 : C.t2 });
    nx += s.tw(t, F.b) + 34;
  });
  s.rect(820, 32, 280, 40, "rgba(255,255,255,0.07)", 20);
  s.strokeRect(820.5, 32.5, 279, 39, 20, C.edge2, 1);
  icon(s, "search", 838, 43, 18, C.t3, 1.8);
  s.text("搜索片名、演员、片源", 866, 57, { size: F.s, color: C.t3 });
  s.text("⌘K", 1078, 57, { size: F.xs + 1, color: C.t3 });
  icon(s, "bell", 1136, 42, 20, C.t2, 1.8);
  s.circle(1188, 52, 18, "rgba(255,255,255,0.12)");
  s.text("总", 1188, 58, { size: F.b, weight: 600, color: C.t1, anchor: "middle" });
}
function pageTitle(s, x, y, title, sub) {
  s.text(title, x, y, { size: 32, weight: 700, color: C.t1 });
  if (sub) s.text(sub, x + s.tw(title, 32) + 18, y, { size: F.b, color: C.t3 });
}
function segmented(s, x, y, items, active = 0, w = 92, h = 36) {
  glass(s, x, y, items.length * w + 8, h, h / 2, { tint: 0.05, edge: C.edge2 });
  items.forEach((t, i) => {
    const ix = x + 4 + i * w;
    if (i === active) {
      s.rect(ix, y + 4, w, h - 8, "rgba(255,255,255,0.14)", (h - 8) / 2);
      s.text(t, ix + w / 2, y + h / 2 + 5, { size: F.s, weight: 650, color: C.t1, anchor: "middle" });
    } else s.text(t, ix + w / 2, y + h / 2 + 5, { size: F.s, weight: 500, color: C.t3, anchor: "middle" });
  });
}
function chip(s, x, y, t, on) {
  const w = s.tw(t, F.s) + 30, h = 30;
  if (on) {
    s.rect(x, y, w, h, "rgba(198,255,61,0.14)", h / 2);
    s.strokeRect(x + 0.5, y + 0.5, w - 1, h - 1, h / 2, "rgba(198,255,61,0.55)", 1);
    s.text(t, x + w / 2, y + 20, { size: F.s, weight: 600, color: C.neon, anchor: "middle" });
  } else {
    glass(s, x, y, w, h, h / 2, { tint: 0.05, edge: C.edge2 });
    s.text(t, x + w / 2, y + 20, { size: F.s, weight: 500, color: C.t2, anchor: "middle" });
  }
  return w;
}
function sourceCards(s, x, y, w, h, active = 0, vertical = false) {
  const srcs = [
    ["Emby · 4K", "杜比视界 · 23 Mbps", "在线 · 12ms"],
    ["Jellyfin · 1080P", "H.264 · 8 Mbps", "在线 · 24ms"],
    ["WebDAV · 1080P", "H.265 · 6 Mbps", "在线 · 86ms"],
    ["本地 · 4K 原盘", "BlueRay · 58 Mbps", "离线"],
  ];
  srcs.forEach(([nm, d, st], i) => {
    const on = i === active;
    const cx = vertical ? x : x + i * (w + 16);
    const cy = vertical ? y + i * (h + 12) : y;
    if (on) {
      glow(s, cx + w / 2, cy + h / 2, w * 0.62, C.neon, 0.12);
      glass(s, cx, cy, w, h, 18, { tint: 0.15, edge: "rgba(198,255,61,0.65)" });
    } else glass(s, cx, cy, w, h, 18, { tint: 0.05, edge: C.edge2 });
    s.circle(cx + 22, cy + h / 2, 5, i === 3 ? "rgba(255,255,255,0.28)" : C.neon);
    s.text(nm, cx + 38, cy + h / 2 - 4, { size: F.b, weight: on ? 650 : 500, color: C.t1 });
    s.text(d, cx + 38, cy + h / 2 + 15, { size: F.xs + 1, color: C.t3 });
    s.text(st, cx + w - 16, cy + h / 2 + 5, { size: F.xs + 1, color: i === 3 ? C.t3 : C.neon, anchor: "end" });
  });
}

/* ================= 1b. 网站 · 榜单 1280×2200 ================= */
function webRank() {
  const W = 1280, H = 2200, s = new SVG(W, H, { font: FONT });
  backdrop(s, W, H); navBar(s, W, "排行榜");
  pageTitle(s, 40, 150, "排行榜", "按全站播放热度实时计算 · 每小时更新");
  segmented(s, 40, 180, ["今日", "本周", "本月"], 1);
  ["剧集", "电影", "综艺", "动漫"].forEach((t, i) => chip(s, 420 + i * 96, 183, t, i === 0));
  s.text("最后更新 20:00 · 统计 12.4 万次播放", W - 40, 205, { size: F.s, color: C.t3, anchor: "end" });

  const list = [MOVIES[0], MOVIES[4], MOVIES[3], MOVIES[2], MOVIES[5], MOVIES[6], MOVIES[7], MOVIES[1]];
  // 前三名：大卡
  const cw = (W - 80 - 2 * 24) / 3, ch = 420;
  list.slice(0, 3).forEach((m, i) => {
    const x = 40 + i * (cw + 24), y = 240;
    if (i === 0) glow(s, x + cw / 2, y + ch / 2, cw * 0.6, C.neon, 0.1);
    glass(s, x, y, cw, ch, 28, { tint: i === 0 ? 0.13 : 0.07, edge: i === 0 ? "rgba(198,255,61,0.45)" : C.edge2 });
    const px = x + 24, py = y + 24, pw = cw - 48, ph = pw * 9 / 16;
    art(s, px, py, pw, ph, m.t + "rank", { mode: m.mode, palette: m.pal, grain: 0.25 });
    s.strokeRect(px + 0.5, py + 0.5, pw - 1, ph - 1, 18, C.edge2, 1);
    rankNum(s, "0" + (i + 1), x + 30, py + ph - 8, 96, i === 0);
    glass(s, px + 12, py + 12, 96, 28, 14, { tint: 0.18 });
    s.text(["热度 98.6", "热度 92.3", "热度 89.1"][i], px + 60, py + 31, { size: F.xs + 1, weight: 600, color: C.t1, anchor: "middle" });
    s.text(m.t, x + 24, py + ph + 48, { size: F.h1, weight: 700, color: C.t1 });
    score(s, x + cw - 28, py + ph + 46, m.score, F.h3);
    s.text(m.d, x + 24, py + ph + 78, { size: F.s, color: C.t3 });
    s.rect(x + 24, y + ch - 40, cw - 48, 4, "rgba(255,255,255,0.1)", 2);
    s.rect(x + 24, y + ch - 40, (cw - 48) * (1 - i * 0.12), 4, C.neon, 2);
  });
  // 第 4 名起：表格行
  const ty = 700;
  glass(s, 32, ty, W - 64, 1200, 28, { tint: 0.05 });
  s.text("排名", 72, ty + 52, { size: F.s, color: C.t3 });
  s.text("作品", 160, ty + 52, { size: F.s, color: C.t3 });
  s.text("类型", 560, ty + 52, { size: F.s, color: C.t3 });
  s.text("评分", 760, ty + 52, { size: F.s, color: C.t3 });
  s.text("热度", 900, ty + 52, { size: F.s, color: C.t3 });
  s.text("趋势", 1120, ty + 52, { size: F.s, color: C.t3 });
  s.line(72, ty + 72, W - 72, ty + 72, "rgba(255,255,255,0.08)", 1);
  list.slice(3).forEach((m, i) => {
    const y = ty + 92 + i * 136;
    if (i === 3) glass(s, 48, y - 8, W - 96, 120, 20, { tint: 0.1, edge: "rgba(255,255,255,0.16)" });
    s.text(String(i + 4).padStart(2, "0"), 80, y + 62, { size: F.h1, weight: 800, color: "rgba(255,255,255,0.35)", style: "italic" });
    clipArt(s, 140, y + 12, 172, 96, 14, () => art(s, 140, y + 12, 172, 96, m.t + "row", { mode: m.mode, palette: m.pal, grain: 0.2 }));
    s.strokeRect(140.5, y + 12.5, 171, 95, 14, C.edge2, 1);
    s.text(m.t, 336, y + 52, { size: F.h3, weight: 600, color: C.t1 });
    s.text(m.d, 336, y + 78, { size: F.xs + 1, color: C.t3 });
    s.text(m.d.split("·")[1] ? m.d.split("·")[1].trim().split(" ")[0] : "剧集", 560, y + 66, { size: F.s, color: C.t2 });
    score(s, 760, y + 66, m.score, F.h3);
    s.text(`${(86 - i * 4.2).toFixed(1)}`, 900, y + 66, { size: F.h3, weight: 700, color: C.t1 });
    s.text(i % 3 === 1 ? "▼ 2" : "▲ " + (i % 3 + 1), 1120, y + 66, { size: F.s, weight: 600, color: i % 3 === 1 ? "rgba(255,255,255,0.4)" : C.neon });
    btnPrimary(s, W - 232, y + 34, 168, 52, "继续观看");
  });
  s.text("展开更多 100 名", W / 2, ty + 1170, { size: F.b, color: C.t2, anchor: "middle" });
  s.line(32, H - 120, W - 32, H - 120, "rgba(255,255,255,0.08)", 1);
  s.text("© 2026 DayDay · 原型展示", 40, H - 76, { size: F.xs + 1, color: C.t3 });
  s.save(path.join(OUT, "web-rank.svg"));
}

/* ================= 1c. 网站 · 检索 1280×1500 ================= */
function webSearch() {
  const W = 1280, H = 1620, s = new SVG(W, H, { font: FONT });
  backdrop(s, W, H); navBar(s, W, "发现");
  // 大搜索框
  const qx = 40, qy = 128, qw = W - 80, qh = 84;
  glow(s, qx + qw / 2, qy + qh / 2, qw * 0.4, "#6C3DFF", 0.08);
  glass(s, qx, qy, qw, qh, 28, { tint: 0.11, edge: "rgba(255,255,255,0.2)" });
  icon(s, "search", qx + 32, qy + 28, 28, C.neon, 2);
  s.text("长夜", qx + 76, qy + 52, { size: 26, weight: 600, color: C.t1 });
  s.rect(qx + 76 + 56, qy + 26, 2, 32, C.neon, 1);
  s.text("清除", qx + qw - 40, qy + 50, { size: F.s, color: C.t3, anchor: "end" });
  // 热门搜索
  s.text("热门搜索", 40, qy + 136, { size: F.h2, weight: 700, color: C.t1 });
  const hot = ["长夜将尽 第 8 集", "山海之间 结局", "Emby 片源设置", "过春天 4K 原盘", "风起长安 花絮"];
  let hx = 40;
  hot.forEach((t, i) => {
    const w = s.tw(t, F.b) + 44, on = i === 0;
    if (on) { glow(s, hx + w / 2, qy + 180, w * 0.6, C.neon, 0.1); glass(s, hx, qy + 156, w, 40, 20, { tint: 0.14, edge: "rgba(198,255,61,0.6)" }); }
    else glass(s, hx, qy + 156, w, 40, 20, { tint: 0.05, edge: C.edge2 });
    if (i < 3) s.text(String(i + 1), hx + 14, qy + 181, { size: F.s, weight: 700, color: C.neon });
    s.text(t, hx + (i < 3 ? 30 : 18), qy + 181, { size: F.b, weight: on ? 600 : 500, color: on ? C.t1 : C.t2 });
    hx += w + 12;
  });
  s.line(40, qy + 228, W - 40, qy + 228, "rgba(255,255,255,0.08)", 1);
  // 筛选条
  s.text("筛选", 40, qy + 278, { size: F.b, weight: 600, color: C.t2 });
  const filters = [["类型", "全部"], ["地区", "全部"], ["年份", "2026"], ["片源", "4 个源"]];
  filters.forEach(([k, v], i) => {
    const x = 92 + i * 170;
    glass(s, x, qy + 256, 152, 38, 12, { tint: 0.05, edge: C.edge2 });
    s.text(k, x + 14, qy + 280, { size: F.s, color: C.t3 });
    s.text(v, x + 58, qy + 280, { size: F.s, weight: 600, color: C.t1 });
    icon(s, "chevronD", x + 128, qy + 269, 14, C.t3, 2);
  });
  // 结果计数
  const ry = qy + 330;
  s.text("找到 12 个结果", 40, ry, { size: F.h2, weight: 700, color: C.t1 });
  s.text("按相关度排序", W - 40, ry, { size: F.b, color: C.t3, anchor: "end" });
  // 主结果
  const cardY = ry + 24;
  glass(s, 32, cardY, W - 64, 300, 28, { tint: 0.09, edge: "rgba(255,255,255,0.16)" });
  art(s, 56, cardY + 24, 448, 252, "长夜将尽s", { mode: 1, palette: MOVIES[0].pal, grain: 0.25 });
  s.strokeRect(56.5, cardY + 24.5, 447, 251, 18, C.edge2, 1);
  glass(s, 68, cardY + 36, 90, 26, 13, { tint: 0.18 });
  s.text("匹配剧集", 113, cardY + 54, { size: F.xs, weight: 600, color: C.t1, anchor: "middle" });
  s.text("长夜将尽", 536, cardY + 78, { size: 36, weight: 700, color: C.t1 });
  score(s, 760, cardY + 74, "9.4", F.h2);
  metaRow(s, 536, cardY + 116, ["2026 · 剧集", "悬疑", "全 24 集", "4K"], F.s, C.t2);
  s.text("你的记录：第 8 集「霓虹不熄」看到 24:12 · 剩余 22 分钟", 536, cardY + 156, { size: F.b, color: C.neon });
  s.text("命中的片段：第 8 集 12:30 起 · “那封信上的日期，正是十年前的今天。”", 536, cardY + 186, { size: F.s, color: C.t2 });
  btnPrimary(s, 536, cardY + 216, 180, 50, "继续观看");
  btnGhost(s, 732, cardY + 216, 132, 50, "详情");
  // 结果网格
  const gy = cardY + 340;
  s.text("其他相关", 40, gy, { size: F.h3, weight: 700, color: C.t1 });
  const related = [MOVIES[2], MOVIES[3], MOVIES[5], MOVIES[4], MOVIES[1]];
  const rw = (W - 80 - 4 * 20) / 5;
  related.forEach((m, i) => {
    const x = 40 + i * (rw + 20), y = gy + 24;
    poster(s, x, y, rw, rw * 1.5, m, { title: false, r: 16, grain: 0.25 });
    s.text(m.t, x, y + rw * 1.5 + 26, { size: F.h3, weight: 600, color: C.t1 });
    s.text(m.d.split(" · ").slice(1).join(" · "), x, y + rw * 1.5 + 48, { size: F.xs + 1, color: C.t3 });
    scoreRight(s, x + rw, y + rw * 1.5 + 26, m.score, F.s);
  });
  // 片源命中
  const sy = gy + 24 + rw * 1.5 + 96;
  s.text("来自片源的匹配", 40, sy, { size: F.h2, weight: 700, color: C.t1 });
  s.text("片源里有但未入库的影片，可一键匹配元数据", 40 + 260, sy, { size: F.b, color: C.t3 });
  [["Emby · 长夜将尽.S01E08.2160p.mkv", "86.4 GB · 直连", 0], ["Jellyfin · Long.Night.2019.1080p.mp4", "12.1 GB · 需转码", 1], ["本地 · 旧城来信.ISO", "42.8 GB · 原盘", 2]].forEach(([t, d, i], k) => {
    const y = sy + 28 + k * 80;
    glass(s, 32, y, W - 64, 68, 18, { tint: 0.05, edge: C.edge2 });
    icon(s, ["server", "server", "film"][i], 60, y + 22, 24, C.neon, 1.7);
    s.text(t, 100, y + 30, { size: F.b, weight: 600, color: C.t1, family: `"SF Mono", Menlo, monospace` });
    s.text(d, 100, y + 52, { size: F.xs + 1, color: C.t3 });
    btnGhost(s, W - 220, y + 14, 160, 40, "匹配并入库");
  });
  s.line(32, H - 96, W - 32, H - 96, "rgba(255,255,255,0.08)", 1);
  s.text("© 2026 DayDay · 原型展示", 40, H - 56, { size: F.xs + 1, color: C.t3 });
  s.save(path.join(OUT, "web-search.svg"));
}

/* ================= 1d. 网站 · 我的片单 / 片源管理 1280×2100 ================= */
function webLibrary() {
  const W = 1280, H = 2100, s = new SVG(W, H, { font: FONT });
  backdrop(s, W, H); navBar(s, W, "片单");
  pageTitle(s, 40, 150, "我的片单", "收藏、追剧与跨端进度");
  segmented(s, 40, 182, ["收藏", "追剧", "已看完"], 1);
  s.text("管理", W - 40, 206, { size: F.s, color: C.t2, anchor: "end" });
  // 统计卡
  const stats = [["收藏 38", "部", "film"], ["追剧 12", "部", "bookmark"], ["本周 9", "小时", "clock"], ["跨端 3", "台设备", "cast"]];
  const sw = (W - 80 - 3 * 20) / 4;
  stats.forEach(([k, u, ic], i) => {
    const x = 40 + i * (sw + 20), y = 248;
    glass(s, x, y, sw, 120, 24, { tint: i === 0 ? 0.12 : 0.05, edge: i === 0 ? "rgba(198,255,61,0.4)" : C.edge2 });
    icon(s, ic, x + 24, y + 26, 24, C.neon, 1.7);
    s.text(k, x + 24, y + 88, { size: 28, weight: 700, color: C.t1 });
    s.text(u, x + 24 + s.tw(k, 28) + 8, y + 88, { size: F.s, color: C.t3 });
    if (i === 3) s.text("2 台在线", x + sw - 24, y + 88, { size: F.xs + 1, color: C.neon, anchor: "end" });
  });
  // 跨端接力卡
  const ry = 400;
  glass(s, 32, ry, W - 64, 140, 26, { tint: 0.09, edge: "rgba(198,255,61,0.28)" });
  glow(s, 96, ry + 70, 70, C.neon, 0.12);
  art(s, 56, ry + 22, 172, 96, "接力", { mode: 1, palette: MOVIES[0].pal, grain: 0.2 });
  s.strokeRect(56.5, ry + 22.5, 171, 95, 14, C.edge2, 1);
  s.text("从手机继续", 256, ry + 50, { size: F.h2, weight: 700, color: C.t1 });
  s.text("长夜将尽 · 第 8 集 · iPhone 上看到 24:12，可在这里无缝接上", 256, ry + 82, { size: F.b, color: C.t2 });
  glass(s, 256, ry + 98, 220, 30, 15, { tint: 0.06, edge: C.edge2 });
  s.circle(272, ry + 113, 4, C.neon);
  s.text("iPhone 15 Pro · 2 分钟前", 284, ry + 117, { size: F.xs + 1, color: C.t2 });
  btnPrimary(s, W - 248, ry + 44, 200, 54, "在这里继续看");
  // 追剧列表
  const ly = 580;
  s.text("正在追", 40, ly, { size: F.h1, weight: 700, color: C.t1 });
  s.text("更新提醒已开启", 40 + 100, ly, { size: F.b, color: C.t3 });
  s.text("按最近更新排序", W - 40, ly, { size: F.s, color: C.t3, anchor: "end" });
  const rows = [MOVIES[0], MOVIES[2], MOVIES[3], MOVIES[1], MOVIES[6], MOVIES[7]];
  rows.forEach((m, i) => {
    const y = ly + 28 + i * 150;
    glass(s, 32, y, W - 64, 136, 22, { tint: i === 0 ? 0.09 : 0.045, edge: i === 0 ? "rgba(255,255,255,0.16)" : C.edge2 });
    art(s, 52, y + 16, 184, 104, m.t + "lib", { mode: m.mode, palette: m.pal, grain: 0.2 });
    s.strokeRect(52.5, y + 16.5, 183, 103, 14, C.edge2, 1);
    s.text(m.t, 260, y + 48, { size: F.h2, weight: 650, color: C.t1 });
    s.text(`${m.d} · 更新至第 ${[8, 12, 22, 6, 4, 9][i]} 集`, 260, y + 80, { size: F.s, color: C.t3 });
    s.rect(260, y + 100, 420, 4, "rgba(255,255,255,0.1)", 2);
    s.rect(260, y + 100, 420 * [0.34, 0.6, 0.92, 0.5, 0.25, 0.1][i], 4, C.neon, 2);
    s.text(["看到第 8 集 · 剩 22 分钟", "看到第 7 集 · 剩 34 分钟", "第 22 集 · 剩 6 分钟", "看到第 3 集", "第 4 期 · 剩余 28 分钟", "未开始"][i], 700, y + 80, { size: F.s, color: C.t2 });
    score(s, 700, y + 48, m.score, F.h3);
    if (i < 2) { s.rect(1104, y + 26, 8, 8, C.neon, 4); s.text("新", 1118, y + 35, { size: F.xs + 1, weight: 600, color: C.neon }); }
    btnPrimary(s, W - 200, y + 40, 144, 52, i === 5 ? "开始看" : "继续看");
    icon(s, "more", 1150, y + 102, 20, C.t3, 1.8);
  });
  // 片源管理
  const sy = ly + 28 + rows.length * 150 + 40;
  pageTitle(s, 40, sy, "片源", "4 个片源 · 3 个在线");
  glass(s, 32, sy + 28, W - 64, 300, 28, { tint: 0.05 });
  const srcs = [["Emby 客厅", "192.168.1.10:8096", "在线 · 12ms", "2,841 部", true], ["Jellyfin 二号盘", "nas.local:8097", "在线 · 24ms", "1,096 部", true], ["WebDAV 家庭云", "cloud.example.com", "在线 · 86ms", "412 部", true], ["本地磁盘", "/Volumes/Media", "已断开", "630 部", false]];
  srcs.forEach(([nm, url, st, cnt, on], i) => {
    const y = sy + 56 + i * 62;
    if (i === 0) glass(s, 52, y - 6, W - 104, 56, 16, { tint: 0.1, edge: "rgba(198,255,61,0.35)" });
    icon(s, "server", 72, y + 8, 22, on ? C.neon : C.t3, 1.7);
    s.text(nm, 108, y + 20, { size: F.b, weight: 600, color: C.t1 });
    s.text(url, 108, y + 40, { size: F.xs + 1, color: C.t3, family: `"SF Mono", Menlo, monospace` });
    s.text(cnt, 640, y + 30, { size: F.s, color: C.t2 });
    s.circle(800, y + 26, 4, on ? C.neon : "rgba(255,255,255,0.25)");
    s.text(st, 814, y + 30, { size: F.s, color: on ? C.t1 : C.t3 });
    s.text(i === 0 ? "默认片源" : "同步片单", 1000, y + 30, { size: F.s, color: i === 0 ? C.neon : C.t3 });
    icon(s, "settings", 1160, y + 16, 20, C.t2, 1.7);
  });
  s.strokeRect(52.5, sy + 312.5, W - 105, 0, 0, "transparent", 0);
  ghostPill(s, 52, sy + 360, 180, 48, "＋ 添加片源", F.b);
  s.save(path.join(OUT, "web-library.svg"));
}

/* ================= 1e. 网站 · 播放 1280×800 ================= */
function webPlayer() {
  const W = 1280, H = 800, s = new SVG(W, H, { font: FONT });
  const m = MOVIES[0];
  // 画面 16:9 居中
  const vh = W * 9 / 16, vo = (H - vh) / 2;
  s.rect(0, 0, W, H, "#04050C");
  art(s, 0, vo, W, vh, m.t + "wp", { mode: 1, palette: m.pal, grain: 0.25, seed: "wp" });
  const gt = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "#000", 0.7], [0.3, "#000", 0], [0.75, "#000", 0], [1, "#000", 0.8]]);
  s.rect(0, vo, W, vh, `url(#${gt})`);
  // 顶部玻璃条
  glass(s, 32, 24, W - 64, 60, 18, { tint: 0.1, edge: "rgba(255,255,255,0.16)" });
  icon(s, "chevronL", 56, 42, 24, C.t1, 2.2);
  s.text("长夜将尽 · 第 08 集 霓虹不熄", 96, 60, { size: F.h3, weight: 600, color: C.t1 });
  glass(s, 560, 38, 260, 32, 16, { tint: 0.08, edge: C.edge2 });
  s.circle(578, 54, 4, C.neon);
  s.text("Emby 客厅 · 4K 杜比视界 · 直连", 590, 59, { size: F.s, color: C.t2 });
  s.text("画质 ▾", W - 72, 59, { size: F.s, color: C.t2, anchor: "end" });
  icon(s, "cast", W - 220, 43, 22, C.t1, 1.8);
  icon(s, "more", W - 180, 43, 22, C.t1, 1.8);
  // 下部控制玻璃卡
  const cx = 64, cw = W - 128, ch = 132, cy = vo + vh - ch - 28;
  glass(s, cx, cy, cw, ch, 26, { tint: 0.12, edge: "rgba(255,255,255,0.2)" });
  const p = 0.52;
  s.rect(cx + 28, cy + 30, cw - 56, 5, "rgba(255,255,255,0.16)", 2.5);
  s.rect(cx + 28, cy + 30, (cw - 56) * p, 5, C.neon, 2.5);
  glow(s, cx + 28 + (cw - 56) * p, cy + 32, 14, C.neon, 0.6);
  s.circle(cx + 28 + (cw - 56) * p, cy + 32, 6, C.neon);
  s.text("24:12", cx + 28, cy + 62, { size: F.s, color: C.t1, weight: 500 });
  s.text("46:38", cx + cw - 28, cy + 62, { size: F.s, color: C.t2, anchor: "end" });
  const by = cy + 96;
  icon(s, "skipB", cx + 48, by - 12, 26, C.t1, 2);
  glow(s, cx + 130, by, 40, C.neon, 0.3);
  s.circle(cx + 130, by, 26, C.neon);
  icon(s, "play", cx + 122, by - 10, 20, C.ink, 0);
  icon(s, "skipF", cx + 190, by - 12, 26, C.t1, 2);
  s.text("1.0x", cx + 248, by + 6, { size: F.s, color: C.t1, weight: 600 });
  s.text("字幕：中英双语", cx + 316, by + 6, { size: F.s, color: C.t3 });
  s.text("音轨：国语 5.1", cx + 440, by + 6, { size: F.s, color: C.t3 });
  icon(s, "subtitle", cx + 560, by - 11, 22, C.t2, 1.8);
  icon(s, "volume", cx + 604, by - 11, 22, C.t2, 1.8);
  icon(s, "settings", cx + 648, by - 11, 22, C.t2, 1.8);
  icon(s, "fullscreen", cx + 692, by - 11, 22, C.t2, 1.8);
  // 下一集卡
  glass(s, W - 360, 108, 300, 112, 20, { tint: 0.11, edge: C.edge2 });
  art(s, W - 344, 124, 160, 80, m.t + "nx", { mode: 2, palette: MOVIES[2].pal, grain: 0.2 });
  s.strokeRect(W - 343.5, 124.5, 159, 79, 12, C.edge2, 1);
  s.text("下一集 · 第 09 集", W - 172, 152, { size: F.xs + 1, color: C.t3 });
  s.text("第二条街", W - 172, 176, { size: F.h3, weight: 650, color: C.t1 });
  s.text("45:22 后自动播放", W - 172, 200, { size: F.xs, color: C.t3 });
  // 选集抽屉（右侧）
  glass(s, W - 300, 236, 268, 360, 22, { tint: 0.1, edge: C.edge2 });
  s.text("选集", W - 276, 268, { size: F.h3, weight: 700, color: C.t1 });
  s.text("正序", W - 60, 268, { size: F.xs + 1, color: C.t3, anchor: "end" });
  for (let k = 0; k < 6; k++) {
    const ep = 5 + k, y = 284 + k * 50, cur = ep === 8;
    if (cur) { s.rect(W - 288, y, 244, 44, "rgba(198,255,61,0.12)", 12); s.rect(W - 288, y + 12, 3, 20, C.neon, 1.5); }
    s.text(String(ep).padStart(2, "0"), W - 272, y + 28, { size: F.b, weight: 700, color: cur ? C.neon : C.t3 });
    s.text(epTitle(ep), W - 240, y + 27, { size: F.s, weight: cur ? 600 : 400, color: cur ? C.t1 : C.t2 });
    s.text(epTime(ep), W - 60, y + 27, { size: F.xs, color: C.t3, anchor: "end" });
  }
  // 字幕
  s.rect(W / 2 - 260, vo + vh - 200, 520, 40, "rgba(0,0,0,0.45)", 8);
  s.text("“信上的日期，正是十年前的今天。”", W / 2, vo + vh - 172, { size: F.h3, color: "#fff", anchor: "middle" });
  s.save(path.join(OUT, "web-player.svg"));
}

/* ---------- 手机通用 ---------- */
function mHeader(s, title, sub) {
  s.text(title, 20, 88, { size: 26, weight: 700, color: C.t1 });
  if (sub) s.text(sub, 20 + s.tw(title, 26) + 10, 88, { size: F.s, color: C.t3 });
  icon(s, "bell", 318, 68, 22, C.t2, 1.8);
  s.circle(348, 74, 16, "rgba(255,255,255,0.12)");
  s.text("总", 348, 80, { size: F.s, weight: 600, color: C.t1, anchor: "middle" });
}
function mListRow(s, x, y, w, m, i, sub, h = 88) {
  glass(s, x, y, w, h, 18, { tint: i === 0 ? 0.09 : 0.045, edge: i === 0 ? "rgba(255,255,255,0.16)" : C.edge2 });
  art(s, x + 10, y + 10, 120, h - 20, m.t + "mr", { mode: m.mode, palette: m.pal, grain: 0.2, radius: 12 });
  s.strokeRect(x + 10.5, y + 10.5, 119, h - 21, 12, C.edge2, 1);
  const ty = y + h * 0.4, sy = y + h * 0.66;
  s.text(m.t, x + 144, ty, { size: F.h3, weight: 600, color: C.t1 });
  s.text(sub, x + 144, sy, { size: F.xs + 1, color: C.t3 });
  s.text(m.score, x + w - 14, ty, { size: F.s, weight: 700, color: C.neon, anchor: "end" });
  playIcon(s, x + w - 24, y + h * 0.78, 12, C.t2);
}

/* ================= 2a. 手机 · 排行 390×844 ================= */
function appRank() {
  const W = 390, H = 844, s = new SVG(W, H, { font: FONT });
  backdrop(s, W, H); phoneFrame(s, W, H);
  mHeader(s, "排行榜", "实时热度");
  segmented(s, 20, 104, ["今日", "本周", "本月"], 1, 104, 36);
  ["剧集", "电影", "综艺"].forEach((t, i) => chip(s, 20 + i * 92, 152, t, i === 0));
  const list = [MOVIES[0], MOVIES[4], MOVIES[3]];
  list.forEach((m, i) => {
    const y = 194 + i * 124;
    glass(s, 20, y, W - 40, 112, 22, { tint: i === 0 ? 0.11 : 0.05, edge: i === 0 ? "rgba(198,255,61,0.4)" : C.edge2 });
    art(s, 32, y + 10, 178, 92, m.t + "ar", { mode: m.mode, palette: m.pal, grain: 0.2, radius: 14 });
    s.strokeRect(32.5, y + 10.5, 177, 91, 14, C.edge2, 1);
    rankNum(s, "0" + (i + 1), 222, y + 58, 42, i === 0);
    s.text(m.t, 218, y + 82, { size: F.h3, weight: 650, color: C.t1 });
    score(s, 218, y + 102, m.score, F.s);
    s.text(["热度 98.6", "热度 92.3", "热度 89.1"][i], W - 34, y + 102, { size: F.xs, color: C.t3, anchor: "end" });
  });
  s.text("完整榜单 4–50", 20, 586, { size: F.h3, weight: 700, color: C.t1 });
  s.text("更多", W - 20, 586, { size: F.s, color: C.t3, anchor: "end" });
  [MOVIES[2], MOVIES[5]].forEach((m, i) => mListRow(s, 20, 600 + i * 72, W - 40, m, i, `${m.d} · 上升 ${i + 1} 位`, 68));
  tabBar(s, 16, H - 94, W - 32, 2);
  s.save(path.join(OUT, "app-rank.svg"));
}

/* ================= 2b. 手机 · 检索 390×844 ================= */
function appSearch() {
  const W = 390, H = 844, s = new SVG(W, H, { font: FONT });
  backdrop(s, W, H); phoneFrame(s, W, H);
  glass(s, 20, 64, W - 40, 44, 22, { tint: 0.1, edge: "rgba(255,255,255,0.18)" });
  icon(s, "search", 38, 76, 20, C.neon, 2);
  s.text("长夜", 68, 91, { size: F.b, weight: 600, color: C.t1 });
  s.rect(110, 70, 2, 30, C.neon, 1);
  s.text("取消", W - 36, 91, { size: F.b, color: C.neon, anchor: "end" });
  s.text("热门", 20, 144, { size: F.s, weight: 600, color: C.t2 });
  ["长夜将尽", "山海之间 结局", "过春天 4K", "风起长安"].forEach((t, i) => {
    const w = s.tw(t, F.s) + 28;
    chip(s, 20 + [0, 90, 200, 0][i], i < 3 ? 160 : 200, t, i === 0);
  });
  s.text("结果 · 12", 20, 262, { size: F.h3, weight: 700, color: C.t1 });
  // 主结果
  glass(s, 20, 280, W - 40, 278, 22, { tint: 0.1, edge: "rgba(255,255,255,0.16)" });
  art(s, 32, 292, W - 64, 128, "长夜将尽ms", { mode: 1, palette: MOVIES[0].pal, grain: 0.2, radius: 14 });
  s.strokeRect(32.5, 292.5, W - 65, 127, 14, C.edge2, 1);
  s.text("长夜将尽", 32, 452, { size: 22, weight: 700, color: C.t1 });
  scoreRight(s, 358, 450, "9.4", F.h3);
  s.text("2026 · 全 24 集 · 第 8 集看到 24:12", 32, 480, { size: F.xs + 1, color: C.t3 });
  btnPrimary(s, 32, 496, W - 64, 44, "继续观看");
  // 其他结果
  [MOVIES[2], MOVIES[3]].forEach((m, i) => mListRow(s, 20, 574 + i * 78, W - 40, m, i, m.d, 72));
  tabBar(s, 16, H - 94, W - 32, 0);
  s.save(path.join(OUT, "app-search.svg"));
}

/* ================= 2c. 手机 · 我的 390×844 ================= */
function appMine() {
  const W = 390, H = 844, s = new SVG(W, H, { font: FONT });
  backdrop(s, W, H); phoneFrame(s, W, H);
  s.circle(44, 106, 26, "rgba(255,255,255,0.12)");
  s.text("总", 44, 113, { size: F.h3, weight: 700, color: C.t1, anchor: "middle" });
  s.text("总裁", 84, 102, { size: F.h2, weight: 700, color: C.t1 });
  glass(s, 84, 112, 96, 22, 11, { tint: 0.16, edge: "rgba(198,255,61,0.6)" });
  s.text("VIP · 2027-03 到期", 132, 127, { size: 9, weight: 600, color: C.neon, anchor: "middle" });
  icon(s, "settings", 348, 96, 22, C.t2, 1.8);
  // 统计
  const st = [["38", "收藏"], ["12", "追剧"], ["46h", "本周"]];
  glass(s, 20, 148, W - 40, 76, 20, { tint: 0.06 });
  st.forEach(([v, k], i) => {
    const x = 20 + (W - 40) / 3 * (i + 0.5);
    s.text(v, x, 182, { size: F.h1, weight: 700, color: C.t1, anchor: "middle" });
    s.text(k, x, 204, { size: F.xs, color: C.t3, anchor: "middle" });
    if (i) s.rect(20 + (W - 40) / 3 * i, 162, 1, 48, "rgba(255,255,255,0.1)");
  });
  // 跨端接力
  glass(s, 20, 240, W - 40, 92, 20, { tint: 0.1, edge: "rgba(198,255,61,0.35)" });
  glow(s, 58, 286, 36, C.neon, 0.15);
  icon(s, "phone", 46, 274, 24, C.neon, 1.8);
  s.text("手机上看了一半", 84, 272, { size: F.b, weight: 600, color: C.t1 });
  s.text("长夜将尽 · 第 8 集 · 24:12", 84, 294, { size: F.xs + 1, color: C.t2 });
  s.rect(84, 310, 210, 3, "rgba(255,255,255,0.14)", 1.5);
  s.rect(84, 310, 210 * 0.52, 3, C.neon, 1.5);
  btnPrimary(s, W - 116, 264, 84, 44, "接力");
  // 片源
  s.text("我的片源", 20, 368, { size: F.h3, weight: 700, color: C.t1 });
  s.text("管理", W - 20, 368, { size: F.s, color: C.t3, anchor: "end" });
  [["Emby 客厅", "在线 · 4K · 默认", true], ["Jellyfin", "在线 · 1080P", true], ["WebDAV", "在线", true], ["本地", "已断开", false]].forEach(([nm, st2, on], i) => {
    const y = 380 + i * 44;
    glass(s, 20, y, W - 40, 40, 14, { tint: i === 0 ? 0.08 : 0.04, edge: i === 0 ? "rgba(198,255,61,0.35)" : C.edge2 });
    icon(s, "server", 36, y + 10, 20, on ? C.neon : C.t3, 1.7);
    s.text(nm, 66, y + 18, { size: F.s, weight: 600, color: C.t1 });
    s.text(st2, 66, y + 32, { size: 10, color: C.t3 });
    s.text(i === 0 ? "默认" : "", W - 36, y + 26, { size: F.xs, color: C.neon, anchor: "end" });
  });
  // 设置列表
  s.text("设置", 20, 580, { size: F.h3, weight: 700, color: C.t1 });
  [["download", "下载与缓存", "12.6 GB"], ["subtitle", "字幕与语言", "简体中文"], ["cast", "投屏与设备", "3 台"], ["clock", "播放与跳过", "自动跳过片头"]].forEach(([ic, t, v], i) => {
    const y = 594 + i * 38;
    icon(s, ic, 28, y, 20, C.t2, 1.7);
    s.text(t, 60, y + 14, { size: F.b, color: C.t1 });
    s.text(v, W - 40, y + 14, { size: F.xs + 1, color: C.t3, anchor: "end" });
    icon(s, "chevronR", W - 28, y + 1, 14, C.t3, 2);
  });
  tabBar(s, 16, H - 94, W - 32, 4);
  s.save(path.join(OUT, "app-mine.svg"));
}

/* ---------- TV 通用 ---------- */
function tvNav(s, W, H, active) {
  const nx = 32, ny = 32, nw = 104, nh = H - 64;
  glass(s, nx, ny, nw, nh, 28, { tint: 0.08 });
  s.rect(nx + nw / 2 - 18, ny + 28, 36, 36, C.neon, 11);
  s.path(`M${nx + nw / 2 - 9} ${ny + 38}l20 8-20 8z`, C.ink);
  const navs = [["home", "首页"], ["film", "剧集"], ["grid", "排行"], ["bookmark", "片单"], ["server", "片源"], ["settings", "设置"]];
  navs.forEach(([ic, t], i) => {
    const cx = nx + nw / 2, cy = ny + 120 + i * 92, on = t === active;
    if (on) { s.rect(cx - 32, cy - 24, 64, 76, "rgba(198,255,61,0.12)", 20); s.rect(cx - 40, cy - 4, 4, 36, C.neon, 2); }
    icon(s, ic, cx - 12, cy - 12, 24, on ? C.neon : C.t3, 1.8);
    s.text(t, cx, cy + 40, { size: F.s, color: on ? C.neon : C.t3, anchor: "middle", weight: on ? 600 : 400 });
  });
  s.circle(nx + nw / 2, ny + nh - 60, 20, "rgba(255,255,255,0.12)");
  s.text("总", nx + nw / 2, ny + nh - 54, { size: F.s, weight: 600, color: C.t1, anchor: "middle" });
  s.text("4P", nx + nw / 2, ny + nh - 26, { size: F.xs, color: C.t3, anchor: "middle" });
  return nx + nw + 32;
}
function tvFocus(s, x, y, w, h, r) {
  s.strokeRect(x - 4, y - 4, w + 8, h + 8, r + 4, "rgba(198,255,61,0.3)", 1);
}

/* ================= 3a. TV · 详情 1920×1080 ================= */
function tvDetail() {
  const W = 1920, H = 1080, s = new SVG(W, H, { font: FONT });
  backdrop(s, W, H);
  art(s, 0, 0, W, 700, "长夜将尽", { mode: 1, palette: MOVIES[0].pal, grain: 0.2 });
  const g1 = s.gDef("lin", `x1="0" y1="0" x2="1" y2="0"`, [[0, "#080A1A", 0.92], [0.5, "#080A1A", 0.5], [1, "#080A1A", 0.15]]);
  s.rect(0, 0, W, 700, `url(#${g1})`);
  const g2 = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "#080A1A", 0.4], [0.6, "#080A1A", 0], [1, "#080A1A", 1]]);
  s.rect(0, 0, W, 1100, `url(#${g2})`);
  const lx = tvNav(s, W, H, "剧集") + 32;
  s.text("剧集 · 悬疑 · 2026", lx, 120, { size: F.s, weight: 500, color: C.neon, ls: 2 });
  s.text("长夜将尽", lx, 220, { size: 84, weight: 700, color: C.t1, ls: 4 });
  score(s, lx, 268, "9.4", F.h1);
  s.text("12.4 万人评分 · 全 24 集 · 更新至第 8 集 · 4K 杜比视界", lx + 120, 268, { size: F.h3, color: C.t2 });
  s.text("一名夜班编辑在旧城追踪一封来自十年前的信，牵出整座城市被掩埋的秘密。", lx, 312, { size: F.h3, color: C.t2 });
  // 按钮：焦点在第一集
  tvFocus(s, lx - 4, 346, 220, 64, 32);
  btnPrimary(s, lx, 350, 212, 56, "播放第 8 集");
  btnGhost(s, lx + 232, 350, 168, 56, "加入片单", "plus");
  // 片源行
  s.text("片源", lx, 448, { size: F.s, color: C.t3 });
  ["Emby 4K", "Jellyfin", "WebDAV", "本地原盘"].forEach((t, i) => {
    const x = lx + 48 + i * 150;
    if (i === 0) neonPill(s, x, 428, 138, 36, t, F.s); else ghostPill(s, x, 428, 138, 36, t, F.s);
  });
  // 选集：两列焦点卡
  const ey = 640;
  s.text("选集", lx, ey, { size: F.h2, weight: 700, color: C.t1 });
  s.text("最近观看", lx + 72, ey, { size: F.s, color: C.t3 });
  const cw = 300, ch = cw * 9 / 16 + 56;
  for (let i = 0; i < 8; i++) {
    const x = lx + (i % 4) * (cw + 20), y = ey + 24 + Math.floor(i / 4) * (ch + 20);
    const cur = i === 3, focus = i === 3;
    if (focus) { glow(s, x + cw / 2, y + ch / 2, cw * 0.7, C.neon, 0.12); tvFocus(s, x, y, cw, ch, 18); }
    glass(s, x, y, cw, ch, 18, { tint: focus ? 0.13 : 0.05, edge: focus ? "rgba(198,255,61,0.6)" : C.edge2 });
    clipArt(s, x + 10, y + 10, cw - 20, (cw - 20) * 9 / 16, 12, () => art(s, x + 10, y + 10, cw - 20, (cw - 20) * 9 / 16, MOVIES[0].t, { mode: 1, palette: MOVIES[0].pal, grain: 0.2, seed: "tvd" + i }));
    s.strokeRect(x + 10.5, y + 10.5, cw - 21, (cw - 20) * 9 / 16 - 1, 12, C.edge2, 1);
    s.text(`第 ${String(i + 1).padStart(2, "0")} 集  ${epTitle(i + 1)}`, x + 14, y + ch - 18, { size: F.b, weight: 600, color: focus ? C.neon : C.t1 });
    s.text(i < 3 ? "已看" : i === 3 ? "播放中" : epTime(i + 1), x + cw - 14, y + ch - 18, { size: F.xs + 1, color: i === 3 ? C.neon : C.t3, anchor: "end" });
  }
  // 右侧相似推荐
  const rx = lx + 4 * (cw + 20) + 24;
  s.text("相似推荐", rx, ey, { size: F.h2, weight: 700, color: C.t1 });
  const rw = W - 48 - rx;
  [MOVIES[2], MOVIES[3], MOVIES[5]].forEach((m, i) => {
    const y = ey + 24 + i * 120;
    glass(s, rx, y, rw, 108, 18, { tint: 0.05, edge: C.edge2 });
    clipArt(s, rx + 8, y + 8, 164, 92, 12, () => art(s, rx + 8, y + 8, 164, 92, m.t + "tvr", { mode: m.mode, palette: m.pal, grain: 0.2 }));
    s.text(m.t, rx + 190, y + 44, { size: F.h3, weight: 650, color: C.t1 });
    s.text(m.d, rx + 190, y + 70, { size: F.s, color: C.t3 });
    score(s, rx + rw - 20, y + 44, m.score, F.s);
  });
  s.save(path.join(OUT, "tv-detail.svg"));
}

/* ================= 3b. TV · 片源管理 1920×1080 ================= */
function tvSources() {
  const W = 1920, H = 1080, s = new SVG(W, H, { font: FONT });
  backdrop(s, W, H);
  const lx = tvNav(s, W, H, "片源");
  s.text("片源", lx, 76, { size: 36, weight: 700, color: C.t1 });
  s.text("4 个片源 · 3 个在线 · 共 4,979 部", lx + 90, 76, { size: F.s, color: C.t3 });
  s.text("20:24", W - 48, 76, { size: F.s, color: C.t3, anchor: "end" });
  const srcs = [["Emby 客厅", "192.168.1.10:8096", "在线", "12ms", "2,841 部", "默认"], ["Jellyfin 二号盘", "nas.local:8097", "在线", "24ms", "1,096 部", "同步中"], ["WebDAV 家庭云", "cloud.example.com", "在线", "86ms", "412 部", ""], ["本地磁盘", "/Volumes/Media", "已断开", "—", "630 部", ""]];
  srcs.forEach(([nm, url, st, lat, cnt, tag], i) => {
    const x = lx + (i % 2) * 852, y = 120 + Math.floor(i / 2) * 236, w = 828, h = 212;
    const focus = i === 0;
    if (focus) { glow(s, x + w / 2, y + h / 2, w * 0.5, C.neon, 0.08); tvFocus(s, x, y, w, h, 24); }
    glass(s, x, y, w, h, 24, { tint: focus ? 0.11 : 0.055, edge: focus ? "rgba(198,255,61,0.5)" : C.edge2 });
    icon(s, "server", x + 28, y + 28, 28, i < 3 ? C.neon : C.t3, 1.7);
    s.text(nm, x + 72, y + 52, { size: F.h2, weight: 700, color: C.t1 });
    s.text(url, x + 72, y + 80, { size: F.s, color: C.t3, family: `"SF Mono", Menlo, monospace` });
    [["状态", st], ["延迟", lat], ["影片", cnt]].forEach(([k, v], j) => {
      s.text(k, x + 28 + j * 200, y + 136, { size: F.s, color: C.t3 });
      s.text(v, x + 28 + j * 200, y + 164, { size: F.h3, weight: 600, color: i >= 3 ? C.t3 : C.t1 });
    });
    if (tag) glass(s, x + w - 150, y + 28, 118, 34, 17, { tint: 0.14, edge: "rgba(198,255,61,0.5)" });
    if (tag) s.text(tag, x + w - 91, y + 50, { size: F.s, weight: 600, color: C.neon, anchor: "middle" });
    s.rect(x + 28, y + 186, w - 56, 4, "rgba(255,255,255,0.1)", 2);
    s.rect(x + 28, y + 186, (w - 56) * [0.92, 0.64, 0.38, 0.0][i], 4, C.neon, 2);
  });
  // 底部操作
  const by = 620;
  glass(s, lx, by, W - lx - 48, 120, 24, { tint: 0.06 });
  s.text("添加片源", lx + 28, by + 48, { size: F.h2, weight: 700, color: C.t1 });
  s.text("支持 Emby · Jellyfin · WebDAV · SMB · 本地目录", lx + 28, by + 82, { size: F.s, color: C.t3 });
  btnPrimary(s, W - 320, by + 32, 264, 56, "扫描局域网");
  // 下载与同步
  const dy = 780;
  s.text("下载与缓存", lx, dy, { size: F.h2, weight: 700, color: C.t1 });
  [["长夜将尽 S01E09–S01E16", "正在下载 · 68%", 0.68], ["过春天 · 4K 原盘", "已完成 · 42.8 GB", 1]].forEach(([t, st, p], i) => {
    const y = dy + 28 + i * 84;
    glass(s, lx, y, W - lx - 48, 72, 18, { tint: 0.05 });
    icon(s, "download", lx + 20, y + 24, 24, C.neon, 1.7);
    s.text(t, lx + 60, y + 30, { size: F.h3, weight: 600, color: C.t1 });
    s.text(st, lx + 60, y + 54, { size: F.s, color: C.t3 });
    s.rect(W - 400, y + 34, 320, 4, "rgba(255,255,255,0.1)", 2);
    s.rect(W - 400, y + 34, 320 * p, 4, C.neon, 2);
  });
  s.save(path.join(OUT, "tv-sources.svg"));
}

/* ================= 4. 设计五 · 大屏播放 1920×1080 ================= */
function tvPlayer() {
  const W = 1920, H = 1080, s = new SVG(W, H, { font: FONT });
  s.rect(0, 0, W, H, "#04050C");
  art(s, 0, 0, W, H, "长夜将尽tv", { mode: 1, palette: MOVIES[0].pal, grain: 0.2, seed: "tvp" });
  const g1 = s.gDef("lin", `x1="0" y1="0" x2="0" y2="1"`, [[0, "#000", 0.65], [0.2, "#000", 0], [0.75, "#000", 0], [1, "#000", 0.85]]);
  s.rect(0, 0, W, H, `url(#${g1})`);
  // 标题
  s.text("长夜将尽 · 第 08 集 霓虹不熄", 72, 80, { size: F.h1, weight: 700, color: C.t1 });
  s.text("Emby 客厅 · 4K 杜比视界 · 直连", 72, 116, { size: F.h3, color: C.t2 });
  s.text("20:24", W - 72, 86, { size: F.h1, color: C.t1, anchor: "end" });
  // 字幕
  s.rect(W / 2 - 420, H - 330, 840, 56, "rgba(0,0,0,0.4)", 10);
  s.text("“信上的日期，正是十年前的今天。”", W / 2, H - 292, { size: 30, weight: 500, color: "#fff", anchor: "middle" });
  // 焦点：播放按钮（暂停态显示控制条）
  const cx = W / 2 - 380, cy = H - 236, cw = 760, ch = 96;
  glow(s, W / 2, cy + ch / 2, 420, C.neon, 0.1);
  tvFocus(s, cx, cy, cw, ch, 48);
  glass(s, cx, cy, cw, ch, 48, { tint: 0.14, edge: "rgba(255,255,255,0.3)" });
  icon(s, "skipB", cx + 56, cy + 32, 30, C.t1, 2);
  glow(s, cx + 150, cy + ch / 2, 50, C.neon, 0.4);
  s.circle(cx + 150, cy + ch / 2, 32, C.neon);
  icon(s, "play", cx + 140, cy + ch / 2 - 12, 24, C.ink, 0);
  icon(s, "skipF", cx + 220, cy + 32, 30, C.t1, 2);
  s.rect(cx + 286, cy + 46, 300, 5, "rgba(255,255,255,0.2)", 2.5);
  s.rect(cx + 286, cy + 46, 300 * 0.52, 5, C.neon, 2.5);
  s.circle(cx + 286 + 300 * 0.52, cy + 48, 6, C.neon);
  s.text("24:12 / 46:38", cx + 612, cy + 56, { size: F.h3, color: C.t1, weight: 600 });
  // 选集条
  s.text("接下来", W / 2, H - 110, { size: F.s, color: C.t3, anchor: "middle" });
  [9, 10, 11].forEach((ep, i) => {
    const x = W / 2 - 300 + i * 210;
    glass(s, x, H - 92, 190, 56, 14, { tint: 0.06 });
    art(s, x + 6, H - 86, 88, 44, MOVIES[0].t, { mode: 1, palette: MOVIES[0].pal, grain: 0.15, seed: "nx" + ep });
    s.text(`第 ${ep} 集`, x + 104, H - 66, { size: F.s, weight: 600, color: C.t1 });
    s.text(epTitle(ep), x + 104, H - 48, { size: F.xs, color: C.t3 });
  });
  // 快捷键提示
  s.text("← → 快退 / 快进 10 秒　　OK 暂停　　↑ 选集　　B 返回", W / 2, H - 16, { size: F.s, color: C.t3, anchor: "middle" });
  s.save(path.join(OUT, "tv-player.svg"));
}

const PAGES = { rank: webRank, search: webSearch, library: webLibrary, player: webPlayer, arank: appRank, asearch: appSearch, amine: appMine, tvd: tvDetail, tvs: tvSources, tvp: tvPlayer };
const only = process.argv[2];
for (const [k, f] of Object.entries(PAGES)) if (!only || only === k) f();
console.log("pages2 done");
