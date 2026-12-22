import { describe, expect, it } from "vitest";
import { centerOn, fitViewport, isIconOnly, MAX_SCALE, MIN_FIT_SCALE, panBy, toContent, visibleRect, zoomAt } from "./viewport";

describe("fitViewport", () => {
  it("shrinks content to fit and never enlarges past 1", () => {
    expect(fitViewport({ w: 1100, h: 200 }, { w: 1000, h: 400 }, 0).scale).toBeCloseTo(1000 / 1100);
    expect(fitViewport({ w: 100, h: 100 }, { w: 1000, h: 400 }, 0).scale).toBe(1);
  });

  it("keeps a wide run readable and opens at its latest end", () => {
    const v = fitViewport({ w: 3000, h: 200 }, { w: 1000, h: 400 }, 16);
    expect(v.scale).toBe(MIN_FIT_SCALE);
    expect(v.tx + 3000 * v.scale).toBe(1000);
  });

  it("keeps a tall run readable and starts it at the top instead of shrinking it", () => {
    const v = fitViewport({ w: 1000, h: 1600 }, { w: 1000, h: 500 });
    expect(v.scale).toBe(MIN_FIT_SCALE);
    expect(v.ty).toBe(0);
    expect(isIconOnly(v)).toBe(false);
  });

  it("handles empty sizes", () => {
    expect(fitViewport({ w: 0, h: 0 }, { w: 10, h: 10 })).toEqual({ scale: 1, tx: 0, ty: 0 });
  });
});

describe("zoomAt", () => {
  it("keeps the content point under the cursor fixed", () => {
    const v = { scale: 1, tx: 10, ty: 20 };
    const before = toContent(v, 300, 200);
    const z = zoomAt(v, 2, 300, 200);
    const after = toContent(z, 300, 200);
    expect(after.x).toBeCloseTo(before.x);
    expect(after.y).toBeCloseTo(before.y);
  });

  it("clamps the scale", () => {
    expect(zoomAt({ scale: 2, tx: 0, ty: 0 }, 10, 0, 0).scale).toBe(MAX_SCALE);
  });
});

describe("pan, center and visible rect", () => {
  it("pans by the delta", () => {
    expect(panBy({ scale: 1, tx: 1, ty: 2 }, 3, 4)).toEqual({ scale: 1, tx: 4, ty: 6 });
  });

  it("centers a content point", () => {
    const v = centerOn({ scale: 2, tx: 0, ty: 0 }, { w: 400, h: 200 }, 100, 50);
    expect(toContent(v, 200, 100)).toEqual({ x: 100, y: 50 });
  });

  it("reports the visible content rectangle", () => {
    expect(visibleRect({ scale: 0.5, tx: -50, ty: 0 }, { w: 100, h: 100 })).toEqual({ x: 100, y: 0, w: 200, h: 200 });
  });

  it("drops to icons at 55 percent and below", () => {
    expect(isIconOnly({ scale: 0.55, tx: 0, ty: 0 })).toBe(true);
    expect(isIconOnly({ scale: 0.56, tx: 0, ty: 0 })).toBe(false);
  });
});
