export function safeNext(raw: string | null): string {
  if (
    !raw ||
    !raw.startsWith("/") ||
    raw.startsWith("//") ||
    /[\\\s\u0000-\u001f\u007f]/.test(raw)
  ) {
    return "/dashboard";
  }
  return raw;
}
