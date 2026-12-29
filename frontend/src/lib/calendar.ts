const IST_OFFSET_MS = 5.5 * 60 * 60 * 1000;
const DAY_MS = 24 * 60 * 60 * 1000;

export function istDateKey(now = new Date()): string {
  return new Date(now.getTime() + IST_OFFSET_MS).toISOString().slice(0, 10);
}

export function millisecondsToISTMidnight(now = Date.now()): number {
  return DAY_MS - ((((now + IST_OFFSET_MS) % DAY_MS) + DAY_MS) % DAY_MS);
}
