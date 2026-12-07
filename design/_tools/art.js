/* art.js — 电影感占位画面（纯 SVG，确定性、可主题化）· 设计五改版
 * 目标：像“剧照”，而不是几何图。
 * 16:9 横版（本款为准）：近景人物头肩剪影，头在画面上 1/4～1/3、身在右侧约 60%；有机斜肩；
 *   背景按 mode 生成 城市夜窗 / 海面 / 山脊 / 山野 / 室内窗光；底光 + 轮廓光 + 大气雾 + 暗角 + 细颗粒。
 * 2:3 竖版：光晕在上、人物在下且较小。
 * 调色默认走本款霓虹情绪（青 / 紫 / 靛），传 palette 可覆盖。
 *
 * opts：mode 0 城市夜窗 | 1 海滨 | 2 山脊 | 3 山野 | 4 室内窗光
 *       palette [深底, 中间调, 光色, 高光]，grain，seed，rect{...}，radius
 * 不透明绘制：只为“局部裁切”生成 clipPath（每张 art 1 个）。
 */
const { hash, n } = require("./kit.js");

/* 霓虹情绪色板：[深底, 中间调, 光色, 高光] */
const NEON = [
  ["#070A1E", "#1E2459", "#7C6BFF", "#CFC6FF"], // 电光紫
  ["#05121A", "#0F3546", "#3FD0D6", "#C4F6F4"], // 青光
  ["#0A0A22", "#242A6B", "#8E7BFF", "#E2DDFF"], // 靛紫
  ["#061417", "#123B3B", "#5CE1CF", "#D6FFF6"], // 薄荷青
  ["#0C0920", "#2E2058", "#A66BFF", "#EDE2FF"], // 紫罗兰
  ["#081018", "#1B2E52", "#6FA8FF", "#D8E6FF"], // 冷蓝
];
function pal(name, custom) {
  if (custom) return custom;
  return NEON[hash("片" + name) % NEON.length];
}

const R = (v) => Math.round(v * 10) / 10;

/* 平滑随机曲线：L 个点，叠加三个频率的正弦，确定性 */
function ridge(seed, L, x0, x1, base, amp, freq) {
  const out = [];
  const a = freq || 1.7, b = a * 2.7, c = a * 5.1;
  const p1 = (seed % 360) * Math.PI / 180, p2 = (seed % 97) * 0.31, p3 = (seed % 59) * 0.77;
  for (let i = 0; i <= L; i++) {
    const t = i / L;
    const y = base - amp * (0.55 * Math.sin(t * a * 6.28 + p1) + 0.3 * Math.sin(t * b * 6.28 + p2) + 0.15 * Math.sin(t * c * 6.28 + p3));
    out.push([x0 + (x1 - x0) * t, y]);
  }
  return out;
}
function smoothPath(pts, closeBottom) {
  let d = `M${R(pts[0][0])} ${R(pts[0][1])}`;
  for (let i = 0; i < pts.length - 1; i++) {
    const p0 = pts[i - 1] || pts[i], p1 = pts[i], p2 = pts[i + 1], p3 = pts[i + 2] || p2;
    const c1x = p1[0] + (p2[0] - p0[0]) / 6, c1y = p1[1] + (p2[1] - p0[1]) / 6;
    const c2x = p2[0] - (p3[0] - p1[0]) / 6, c2y = p2[1] - (p3[1] - p1[1]) / 6;
    d += `C${R(c1x)} ${R(c1y)} ${R(c2x)} ${R(c2y)} ${R(p2[0])} ${R(p2[1])}`;
  }
  if (closeBottom) d += `L${R(pts[pts.length - 1][0])} 420L${R(pts[0][0])} 420Z`;
  return d;
}

/* 头肩剪影：cx 头中心，topY 头顶，h 头高，side 朝向（-1 身体向画面左边展开）
 * 侧向 3/4 构图：头 + 颈 + 近远两侧斜肩（高低、坡度不对称）+ 胸前柔和曲线，脚出画 */
function bust(cx, topY, h, side) {
  const hh = h * 0.5, hy = topY + hh;
  const hr = h * 0.36;
  const jawY = hy + hh * 0.8;
  const neckW = h * 0.13;
  const sgn = side < 0 ? -1 : 1;           // 身体展开方向
  const back = -sgn;                        // 背对观众的肩一侧（更高）
  const shH = jawY + h * 0.2;              // 近肩高
  const shL = jawY + h * 0.46;               // 远肩低
  const wH = h * 3.2, wL = h * 2.8;
  const d = [
    `M${R(cx + back * wH)} 440`,
    // 高肩：肩峰圆润
    `C${R(cx + back * wH * 0.42)} ${R(shH - h * 0.06)} ${R(cx + back * h * 0.5)} ${R(shH - h * 0.16)} ${R(cx + back * neckW * 1.5)} ${R(jawY + h * 0.14)}`,
    // 颈（背侧）
    `L${R(cx + back * neckW * 1.15)} ${R(jawY - h * 0.04)}`,
    // 后脑
    `C${R(cx + back * hr * 0.98)} ${R(jawY + h * 0.03)} ${R(cx + back * hr * 1.02)} ${R(hy - hh * 0.1)} ${R(cx + back * hr * 0.9)} ${R(hy - hh * 0.55)}`,
    // 颅顶
    `C${R(cx + back * hr * 0.72)} ${R(hy - hh * 1.12)} ${R(cx - back * hr * 0.4)} ${R(hy - hh * 1.12)} ${R(cx - back * hr * 0.66)} ${R(hy - hh * 0.55)}`,
    // 脸侧
    `C${R(cx - back * hr * 0.88)} ${R(hy - hh * 0.12)} ${R(cx - back * hr * 0.9)} ${R(hy + hh * 0.15)} ${R(cx - back * hr * 0.82)} ${R(jawY - h * 0.02)}`,
    // 下颌
    `C${R(cx - back * hr * 0.72)} ${R(jawY + h * 0.07)} ${R(cx - back * neckW * 1.1)} ${R(jawY + h * 0.02)} ${R(cx - back * neckW * 1.25)} ${R(jawY + h * 0.1)}`,
    // 低肩
    `C${R(cx - back * h * 0.55)} ${R(shL - h * 0.09)} ${R(cx - back * wL * 0.5)} ${R(shL - h * 0.06)} ${R(cx - back * wL)} 440`,
    `Z`,
  ].join(" ");
  return { d, hr, hh, hy, topY, neckY: jawY, sgn: back, cx, h };
}

/* 头发体积：覆盖颅顶到发际线，发际线有两种起伏 */
function hair(f, name) {
  const { cx, hr, hh, hy, sgn: back } = f;
  const fr = (hash(name + "hair") % 2) ? 0.3 : 0.12;
  return `M${R(cx + back * hr * 0.86)} ${R(hy + hh * 0.02)}
    C${R(cx + back * hr * 1.06)} ${R(hy - hh * 0.5)} ${R(cx + back * hr * 0.75)} ${R(hy - hh * 1.17)} ${R(cx + back * hr * 0.05)} ${R(hy - hh * 1.13)}
    C${R(cx - back * hr * 0.6)} ${R(hy - hh * 1.1)} ${R(cx - back * hr * 0.95)} ${R(hy - hh * 0.55)} ${R(cx - back * hr * 0.86)} ${R(hy + hh * 0.02)}
    C${R(cx - back * hr * 0.7)} ${R(hy - hh * (0.42 - fr * 0.4))} ${R(cx - back * hr * 0.35)} ${R(hy - hh * (0.62 - fr))} ${R(cx - back * hr * 0.02)} ${R(hy - hh * (0.66 - fr * 0.5))}
    C${R(cx + back * hr * 0.38)} ${R(hy - hh * (0.66 + fr * 0.3))} ${R(cx + back * hr * 0.72)} ${R(hy - hh * 0.4)} ${R(cx + back * hr * 0.86)} ${R(hy + hh * 0.02)} Z`;
}

/* ---- 背景：各 mode ---- */
function bgCity(c, u, seed, W, H, hz, bg0, light, hi, name) {
  const a = u("a");
  c.def(`<linearGradient id="${a}" gradientUnits="userSpaceOnUse" x1="0" y1="${R(hz * 0.1)}" x2="0" y2="${R(hz)}"><stop offset="0" stop-color="${hi}" stop-opacity=".16"/><stop offset="1" stop-color="${hi}" stop-opacity="0"/></linearGradient>`);
  c.push(`<rect x="0" y="0" width="${W}" height="${R(hz + 1)}" fill="url(#${a})"/>`);
  // 远景楼群
  let x = -6, i = 0;
  while (x < W + 10 && i < 60) {
    const bw = 16 + (hash(name + "fw" + i) % 30);
    const bh = hz * (0.22 + (hash(name + "fh" + i) % 100) / 100 * 0.5);
    c.push(`<rect x="${R(x)}" y="${R(hz - bh)}" width="${R(bw)}" height="${R(bh + 4)}" fill="${light}" opacity=".13"/>`);
    x += bw + 2; i++;
  }
  // 中景楼群 + 窗光（散布在中右部与左上，避开人物头）
  for (let j = 0; j < 16; j++) {
    const bw = 24 + (hash(name + "mw" + j) % 44);
    const bh = hz * (0.34 + (hash(name + "mh" + j) % 100) / 100 * 0.48);
    const bx = (hash(name + "mp" + j) % 1000) / 1000 * W;
    const yy = hz - bh;
    c.push(`<rect x="${R(bx)}" y="${R(yy)}" width="${R(bw)}" height="${R(bh + 2)}" fill="${bg0}" opacity=".5"/>`);
    for (let wy = yy + 5; wy < hz - 2; wy += 6)
      for (let wx = bx + 3; wx < bx + bw - 3; wx += 4.5)
        if (hash(name + "w" + Math.round(wx) + Math.round(wy)) % 9 < 3) c.push(`<rect x="${R(wx)}" y="${R(wy)}" width="1.8" height="2.2" fill="${hi}" opacity="${R(0.15 + (hash(name + wx + wy) % 45) / 100)}"/>`);
  }
  // 近景楼体（暗）
  let px = -10, k = 0;
  while (px < W && k < 30) {
    const bw = 34 + (hash(name + "nw" + k) % 50), bh = hz * (0.5 + (hash(name + "nh" + k) % 100) / 100 * 0.38);
    const bx = k % 2 ? W - px - bw + 16 : px;
    if (bx > -30 && bx < W) {
      c.push(`<rect x="${R(bx)}" y="${R(hz - bh)}" width="${R(bw)}" height="${R(bh + 6)}" fill="${bg0}" opacity=".94"/>`);
      for (let wy = hz - bh + 8; wy < hz - 4; wy += 9)
        for (let wx = bx + 5; wx < bx + bw - 5; wx += 7)
          if (hash(name + "x" + Math.round(wx) + Math.round(wy)) % 11 < 2) c.push(`<rect x="${R(wx)}" y="${R(wy)}" width="2.4" height="3.2" fill="${light}" opacity=".6"/>`);
    }
    px += bw + 30 + (hash(name + "g" + k) % 40); k++;
  }
  // 地面 + 湿地反光
  const g = u("gnd");
  c.def(`<linearGradient id="${g}" gradientUnits="userSpaceOnUse" x1="0" y1="${R(hz)}" x2="0" y2="${H}"><stop offset="0" stop-color="${light}" stop-opacity=".3"/><stop offset="1" stop-color="${bg0}" stop-opacity=".15"/></linearGradient>`);
  c.push(`<rect x="0" y="${R(hz)}" width="${W}" height="${R(H - hz)}" fill="${bg0}" opacity=".8"/>`);
  c.push(`<rect x="0" y="${R(hz - 0.8)}" width="${W}" height="1.6" fill="${light}" opacity=".45"/>`);
  c.push(`<rect x="0" y="${R(hz)}" width="${W}" height="${R(H - hz)}" fill="url(#${g})" opacity=".35"/>`);
}
function bgSea(c, u, seed, W, H, hz, bg0, light, hi) {
  const sea = u("sea");
  c.def(`<linearGradient id="${sea}" gradientUnits="userSpaceOnUse" x1="0" y1="${R(hz)}" x2="0" y2="${H}"><stop offset="0" stop-color="${light}" stop-opacity=".5"/><stop offset=".35" stop-color="${bg0}" stop-opacity=".8"/><stop offset="1" stop-color="${bg0}" stop-opacity=".98"/></linearGradient>`);
  c.push(`<path d="${smoothPath(ridge(hash("isl" + seed), 9, W * 0.52, W + 10, hz + 1.5, 7, 1.6), true)}" fill="${bg0}" opacity=".8"/>`);
  c.push(`<rect x="0" y="${R(hz)}" width="${W}" height="${R(H - hz)}" fill="url(#${sea})"/>`);
  c.push(`<rect x="0" y="${R(hz - 0.7)}" width="${W}" height="1.4" fill="${hi}" opacity=".55"/>`);
  for (let k = 0; k < 30; k++) {
    const t = k / 30, yy = hz + 2 + Math.pow(t, 1.7) * (H - hz);
    const lw = 8 + t * 60 + (hash("s" + k + seed) % 30);
    const xx = W * 0.38 + Math.sin(k * 1.7 + seed) * W * 0.2 + (hash("p" + k + seed) % 100) - 50;
    c.push(`<rect x="${R(xx - lw / 2)}" y="${R(yy)}" width="${R(lw)}" height="${R(0.6 + t * 1.2)}" fill="${hi}" opacity="${R(0.42 - t * 0.26)}"/>`);
  }
}
function bgRidge(c, u, seed, W, H, hz, bg0, light, hi, layers) {
  const L0 = layers || 4;
  for (let L = 0; L < L0; L++) {
    const base = hz + L * 3;
    const amp = (1 - L * 0.2) * hz * 0.55;
    const pts = ridge(hash(seed + "r" + L), 14, -20, W + 20, base, amp, 1.1 + L * 0.5);
    c.push(`<path d="${smoothPath(pts, true)}" fill="${L === 0 ? light : bg0}" opacity="${R(0.2 + L * 0.22)}"/>`);
    if (L >= 1) c.push(`<path d="${smoothPath(pts, false)}" fill="none" stroke="${hi}" stroke-opacity="${R(0.1 + L * 0.06)}" stroke-width=".8"/>`);
  }
}
function bgWild(c, u, seed, W, H, hz, bg0, light, hi, name) {
  bgRidge(c, u, seed + 7, W, H, hz * 0.92, bg0, light, hi, 3);
  for (let k = 0; k < 10; k++) {
    const x = (hash(name + "t" + k) % 1000) / 1000 * W, y = hz - 3 + (hash(name + "ty" + k) % 16), hh = 10 + hash(name + "th" + k) % 16;
    c.push(`<path d="M${R(x)} ${R(y)}L${R(x - 2)} ${R(y - hh * 0.7)}L${R(x)} ${R(y - hh)}L${R(x + 2)} ${R(y - hh * 0.6)}L${R(x + 1)} ${R(y)}Z" fill="${bg0}" opacity=".7"/>`);
  }
  c.push(`<rect x="0" y="${R(hz)}" width="${W}" height="${R(H - hz)}" fill="${bg0}" opacity=".9"/>`);
}
function bgRoom(c, u, W, H, hz, bg0, light, hi) {
  const wx = W * 0.1, wy = H * 0.1, ww = W * 0.27, wh = H * 0.56;
  const win = u("win");
  c.def(`<linearGradient id="${win}" gradientUnits="userSpaceOnUse" x1="0" y1="${R(wy)}" x2="0" y2="${R(wy + wh)}"><stop offset="0" stop-color="${hi}" stop-opacity=".6"/><stop offset="1" stop-color="${light}" stop-opacity=".25"/></linearGradient>`);
  c.push(`<rect x="${R(wx)}" y="${R(wy)}" width="${R(ww)}" height="${R(wh)}" fill="url(#${win})"/>`);
  c.push(`<line x1="${R(wx + ww / 2)}" y1="${R(wy)}" x2="${R(wx + ww / 2)}" y2="${R(wy + wh)}" stroke="${bg0}" stroke-width="1.8" stroke-opacity=".8"/>`);
  c.push(`<line x1="${R(wx)}" y1="${R(wy + wh * 0.42)}" x2="${R(wx + ww)}" y2="${R(wy + wh * 0.42)}" stroke="${bg0}" stroke-width="1.8" stroke-opacity=".8"/>`);
  c.push(`<rect x="${R(wx)}" y="${R(wy)}" width="${R(ww)}" height="${R(wh)}" fill="none" stroke="${bg0}" stroke-width="2.4" stroke-opacity=".8"/>`);
  c.push(`<polygon points="${R(wx)},${R(wy + wh)} ${R(wx + ww)},${R(wy + wh)} ${R(wx + ww * 1.8)},${R(H)} ${R(wx - ww * 0.3)},${R(H)}" fill="${hi}" opacity=".07"/>`);
  c.push(`<rect x="0" y="${R(hz - H * 0.05)}" width="${W}" height="${R(H - hz + H * 0.05)}" fill="${bg0}" opacity=".92"/>`);
  c.push(`<rect x="${R(W * 0.64)}" y="${R(hz - H * 0.17)}" width="${R(W * 0.11)}" height="${R(H * 0.17)}" fill="${bg0}" opacity=".96"/>`);
}

function art(s, x, y, w, h, name, opts = {}) {
  const seed = hash(name + (opts.seed || ""));
  const [bg0, bg1, light, hi] = pal(name, opts.palette);
  const mode = opts.mode != null ? opts.mode : seed % 5;
  const horizontal = w >= h;
  const cid = s.id("art");
  const Rc = opts.rect || { x, y, w, h };
  s.def(`<clipPath id="${cid}"><rect x="${n(Rc.x)}" y="${n(Rc.y)}" width="${n(Rc.w)}" height="${n(Rc.h)}"${opts.radius ? ` rx="${opts.radius}"` : ""}/></clipPath>`);
  const u = (p) => `${cid}${p}`;
  const c = [];
  c.def = (d) => s.def(d);

  const W = horizontal ? 320 : 200;
  const H = horizontal ? 180 : 300;
  const hz = horizontal ? H * 0.66 : H * 0.72;

  const sky = u("sky");
  c.def(`<linearGradient id="${sky}" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="${R(W * 0.3)}" y2="${R(hz)}"><stop offset="0" stop-color="${bg0}"/><stop offset=".65" stop-color="${bg1}"/><stop offset="1" stop-color="${light}" stop-opacity=".8"/></linearGradient>`);
  c.push(`<rect x="0" y="0" width="${W}" height="${R(hz + 2)}" fill="url(#${sky})"/>`);

  const gx = horizontal ? W * (0.26 + (seed % 14) / 100) : W * 0.55;
  const gy = horizontal ? H * (0.3 + (seed % 8) / 100) : H * 0.2;
  const glow = u("glow");
  c.def(`<radialGradient id="${glow}"><stop offset="0" stop-color="${hi}" stop-opacity=".75"/><stop offset=".26" stop-color="${light}" stop-opacity=".38"/><stop offset="1" stop-color="${light}" stop-opacity="0"/></radialGradient>`);
  c.push(`<circle cx="${R(gx)}" cy="${R(gy)}" r="${R(horizontal ? H * 0.62 : W * 0.8)}" fill="url(#${glow})"/>`);

  if (mode === 0) bgCity(c, u, seed, W, H, hz, bg0, light, hi, name);
  else if (mode === 1) bgSea(c, u, seed, W, H, hz, bg0, light, hi);
  else if (mode === 2) bgRidge(c, u, seed, W, H, hz, bg0, light, hi);
  else if (mode === 3) bgWild(c, u, seed, W, H, hz, bg0, light, hi, name);
  else bgRoom(c, u, W, H, hz, bg0, light, hi);

  // 地平线大气光
  const fog = u("fog");
  c.def(`<linearGradient id="${fog}" gradientUnits="userSpaceOnUse" x1="0" y1="${R(hz - H * 0.22)}" x2="0" y2="${R(hz + H * 0.02)}"><stop offset="0" stop-color="${light}" stop-opacity="0"/><stop offset=".8" stop-color="${light}" stop-opacity=".3"/><stop offset="1" stop-color="${light}" stop-opacity="0"/></linearGradient>`);
  c.push(`<rect x="0" y="${R(hz - H * 0.22)}" width="${W}" height="${R(H * 0.24)}" fill="url(#${fog})"/>`);

  // 人物
  const side = seed % 2 ? 1 : -1;
  const f = horizontal
    ? bust(W * (0.62 + ((seed >> 3) % 8) / 100), H * (0.19 + ((seed >> 5) % 5) / 100), H * 0.3, side)
    : bust(W * (0.42 + ((seed >> 3) % 16) / 100), H * (0.56 + ((seed >> 5) % 8) / 100), W * 0.2, side);
  const figId = u("fig");
  c.def(`<clipPath id="${figId}"><path d="${f.d}"/></clipPath>`);

  // 地上一圈光：人物背后的近地光
  const upl = u("upl");
  c.def(`<radialGradient id="${upl}" gradientUnits="userSpaceOnUse" cx="${R(f.cx)}" cy="${R(H * 1.04)}" r="${R(H * 0.6)}"><stop offset="0" stop-color="${light}" stop-opacity=".35"/><stop offset="1" stop-color="${light}" stop-opacity="0"/></radialGradient>`);
  c.push(`<rect x="${R(f.cx - H * 0.62)}" y="${R(H * 0.4)}" width="${R(H * 1.24)}" height="${R(H * 0.6)}" fill="url(#${upl})"/>`);

  c.push(`<path d="${f.d}" fill="${bg0}" opacity=".94"/>`);
  c.push(`<path d="${hair(f, name)}" fill="${bg0}" opacity=".98"/>`);

  // 身体受光面（背光侧一点漫反射）
  const keyx = f.cx - f.sgn * f.hr * 1.6;
  const sh = u("sh");
  c.def(`<linearGradient id="${sh}" gradientUnits="userSpaceOnUse" x1="${R(keyx)}" y1="${R(f.topY + f.hh * 0.4)}" x2="${R(f.cx + f.sgn * f.hr * 2.2)}" y2="${R(f.topY + f.hh * 3.4)}"><stop offset="0" stop-color="${light}" stop-opacity=".0"/><stop offset=".6" stop-color="${light}" stop-opacity=".05"/><stop offset=".96" stop-color="${light}" stop-opacity=".22"/><stop offset="1" stop-color="${hi}" stop-opacity=".35"/></linearGradient>`);
  c.push(`<g clip-path="url(#${figId})"><rect x="${R(f.cx - f.hr * 4)}" y="${R(f.topY - f.hh * 3)}" width="${R(f.hr * 8)}" height="${R(f.hh * 14)}" fill="url(#${sh})"/></g>`);

  // 轮廓光：同形反向偏移，裁出细边
  c.push(`<g clip-path="url(#${figId})"><path d="${f.d}" transform="translate(${R(-f.sgn * (horizontal ? 2.2 : 1.4))} -1.2)" fill="${hi}" opacity=".55"/><path d="${f.d}" fill="${bg0}" opacity=".97"/></g>`);
  c.push(`<path d="${hair(f, name)}" fill="none" stroke="${hi}" stroke-opacity=".25" stroke-width=".7"/>`);

  // 调色 + 暗角
  const grade = u("grade");
  c.def(`<linearGradient id="${grade}" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="${W}" y2="${H}"><stop offset="0" stop-color="${light}" stop-opacity=".1"/><stop offset=".45" stop-color="${bg0}" stop-opacity="0"/><stop offset="1" stop-color="${bg0}" stop-opacity=".45"/></linearGradient>`);
  c.push(`<rect x="0" y="0" width="${W}" height="${H}" fill="url(#${grade})"/>`);
  const vig = u("vig");
  c.def(`<radialGradient id="${vig}"><stop offset=".55" stop-color="${bg0}" stop-opacity="0"/><stop offset="1" stop-color="${bg0}" stop-opacity=".72"/></radialGradient>`);
  c.push(`<rect x="0" y="0" width="${W}" height="${H}" fill="url(#${vig})"/>`);

  // 细颗粒（整页共享一个噪点滤镜，按 grain 去重）
  const gr = opts.grain == null ? 0.22 : opts.grain;
  if (gr > 0) {
    if (!art._noise) art._noise = {};
    let nz = art._noise[gr];
    if (!nz) {
      nz = s.id("nz");
      s.def(`<filter id="${nz}" x="0" y="0" width="100%" height="100%"><feTurbulence type="fractalNoise" baseFrequency="0.85" numOctaves="2" stitchTiles="stitch"/><feColorMatrix type="saturate" values="0"/><feComponentTransfer><feFuncA type="linear" slope="${gr * 0.12}" intercept="0.06"/></feComponentTransfer><feComposite in2="SourceGraphic" operator="in"/></filter>`);
      art._noise[gr] = nz;
    }
    const gg = u("grn");
    c.def(`<linearGradient id="${gg}" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="${W}" y2="${H}"><stop offset="0" stop-color="${hi}"/><stop offset="1" stop-color="${bg1}"/></linearGradient>`);
    c.push(`<rect x="0" y="0" width="${W}" height="${H}" fill="url(#${gg})" filter="url(#${nz})"/>`);
  }

  s.put(`<g clip-path="url(#${cid})"><g transform="translate(${R(Rc.x)} ${R(Rc.y)}) scale(${R(Rc.w / W)} ${R(Rc.h / H)})">${c.join("")}</g></g>`);
  return s;
}
module.exports = { art, pal, NEON };
