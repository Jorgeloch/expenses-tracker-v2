/** `?next=` must be a same-origin path: `/` followed by anything but `/` or `\`. */
export function safeNext(value: string | null | undefined): string {
  if (!value || !value.startsWith('/')) return '/';
  if (value[1] === '/' || value[1] === '\\') return '/';
  // Backslashes and control characters (browsers strip tabs/newlines, turning `/\t/x` into `//x`).
  if (/[\\\u0000-\u001f\u007f]/.test(value)) return '/';
  return value;
}
