export type Viewport = { scale: number; tx: number; ty: number };

const MIN_SCALE = 0.2;
export const MAX_SCALE = 2.5;
const ICON_ONLY_BELOW = 0.55;
export const MIN_FIT_SCALE = 0.8;

export type Size = { w: number; h: number };

const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v));

export function fitViewport(content: Size, view: Size, margin = 16): Viewport {
  if (content.w <= 0 || content.h <= 0 || view.w <= 0 || view.h <= 0) return { scale: 1, tx: 0, ty: 0 };
  const whole = Math.min((view.w - margin * 2) / content.w, (view.h - margin * 2) / content.h);
  const scale = clamp(whole, MIN_FIT_SCALE, 1);
  const spareW = view.w - content.w * scale;
  const spareH = (view.h - content.h * scale) / 2;
  return {
    scale,
    tx: spareW < 0 ? spareW : spareW / 2,
    ty: spareH < margin && scale > whole ? 0 : Math.max(margin, spareH),
  };
}

export function zoomAt(v: Viewport, factor: number, px: number, py: number): Viewport {
  const scale = clamp(v.scale * factor, MIN_SCALE, MAX_SCALE);
  const k = scale / v.scale;
  return { scale, tx: px - (px - v.tx) * k, ty: py - (py - v.ty) * k };
}

export function panBy(v: Viewport, dx: number, dy: number): Viewport {
  return { ...v, tx: v.tx + dx, ty: v.ty + dy };
}

export function toContent(v: Viewport, px: number, py: number): { x: number; y: number } {
  return { x: (px - v.tx) / v.scale, y: (py - v.ty) / v.scale };
}

export function centerOn(v: Viewport, view: Size, cx: number, cy: number): Viewport {
  return { ...v, tx: view.w / 2 - cx * v.scale, ty: view.h / 2 - cy * v.scale };
}

export function visibleRect(v: Viewport, view: Size): { x: number; y: number; w: number; h: number } {
  return { x: 0 - v.tx / v.scale + 0, y: 0 - v.ty / v.scale + 0, w: view.w / v.scale, h: view.h / v.scale };
}

export function isIconOnly(v: Viewport): boolean {
  return v.scale <= ICON_ONLY_BELOW;
}
