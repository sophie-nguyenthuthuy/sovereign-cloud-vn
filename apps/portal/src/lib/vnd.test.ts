import { describe, expect, it } from "vitest";
import { formatVND, withVAT } from "./vnd";

describe("formatVND", () => {
  it("handles small amounts", () => {
    expect(formatVND(0)).toBe("0 ₫");
    expect(formatVND(999)).toBe("999 ₫");
  });
  it("inserts dot separators", () => {
    expect(formatVND(1_000)).toBe("1.000 ₫");
    expect(formatVND(1_250_000)).toBe("1.250.000 ₫");
    expect(formatVND(1_234_567_890)).toBe("1.234.567.890 ₫");
  });
  it("handles negative", () => {
    expect(formatVND(-1_000)).toBe("-1.000 ₫");
  });
});

describe("withVAT", () => {
  it("adds 10% rounded half-up", () => {
    expect(withVAT(1_000, 10)).toBe(1_100);
    expect(withVAT(1_234, 10)).toBe(1_357);
  });
});
