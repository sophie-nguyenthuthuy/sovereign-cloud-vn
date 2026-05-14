/**
 * Format a VND amount per Vietnamese convention.
 *
 * Examples:
 *   formatVND(0)        -> "0 ₫"
 *   formatVND(1_000)    -> "1.000 ₫"
 *   formatVND(1_250_000) -> "1.250.000 ₫"
 *
 * The system currency is VND (đồng); we never present minor units because
 * none exist. Input is expected as integer đồng (no decimals).
 */
export function formatVND(amountDong: number): string {
  if (!Number.isFinite(amountDong)) return "—";
  const sign = amountDong < 0 ? "-" : "";
  const s = Math.abs(Math.trunc(amountDong)).toString();
  const grouped = s.replace(/\B(?=(\d{3})+(?!\d))/g, ".");
  return `${sign}${grouped} ₫`;
}

/**
 * VAT-inclusive total for an amount and rate (e.g. 10 for 10%). Rounded half-up.
 */
export function withVAT(amountDong: number, ratePct: number): number {
  const vat = Math.floor((amountDong * ratePct + 50) / 100);
  return amountDong + vat;
}
