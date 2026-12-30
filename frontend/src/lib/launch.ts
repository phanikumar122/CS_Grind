// January 1, 2027, immediately after December 31 at 11:59 PM in India.
export const LAUNCH_AT = Date.parse("2027-01-01T00:00:00+05:30");

export function isLaunchLocked(now: number): boolean {
  return now < LAUNCH_AT;
}

export function countdownParts(now: number) {
  const seconds = Math.max(0, Math.ceil((LAUNCH_AT - now) / 1000));
  return [
    { label: "Days", value: Math.floor(seconds / 86400) },
    { label: "Hours", value: Math.floor((seconds % 86400) / 3600) },
    { label: "Minutes", value: Math.floor((seconds % 3600) / 60) },
    { label: "Seconds", value: seconds % 60 },
  ];
}
