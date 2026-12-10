// Months are "YYYY-MM" strings; formatting uses UTC only so it never shifts (ADR 0028).
export type YearMonth = string & { readonly __brand: 'YearMonth' };

const YEAR_MONTH = /^(\d{4})-(0[1-9]|1[0-2])$/;

export function parseYearMonth(value: string): YearMonth {
  if (!YEAR_MONTH.test(value)) throw new Error('invalid year-month');
  return value as YearMonth;
}

function parts(ym: YearMonth): [number, number] {
  const match = YEAR_MONTH.exec(ym);
  return [Number(match?.[1]), Number(match?.[2])];
}

function build(year: number, month: number): YearMonth {
  return `${String(year).padStart(4, '0')}-${String(month).padStart(2, '0')}` as YearMonth;
}

export function addMonths(ym: YearMonth, months: number): YearMonth {
  const [year, month] = parts(ym);
  const index = year * 12 + (month - 1) + months;
  return build(Math.floor(index / 12), (((index % 12) + 12) % 12) + 1);
}

function utcDate(ym: YearMonth): Date {
  const [year, month] = parts(ym);
  return new Date(Date.UTC(year, month - 1, 1));
}

export function formatYearMonth(ym: YearMonth, locale: string): string {
  return new Intl.DateTimeFormat(locale, {
    month: 'long',
    year: 'numeric',
    timeZone: 'UTC',
  }).format(utcDate(ym));
}

export function formatYearMonthShort(ym: YearMonth, locale: string): string {
  return new Intl.DateTimeFormat(locale, {
    month: 'short',
    year: '2-digit',
    timeZone: 'UTC',
  }).format(utcDate(ym));
}

export function currentYearMonth(now: Date, timeZone: string): YearMonth {
  const formatted = new Intl.DateTimeFormat('en-CA', {
    timeZone,
    year: 'numeric',
    month: '2-digit',
  }).formatToParts(now);
  const year = formatted.find((p) => p.type === 'year')?.value ?? '';
  const month = formatted.find((p) => p.type === 'month')?.value ?? '';
  return parseYearMonth(`${year}-${month}`);
}
