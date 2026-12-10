import { afterEach, describe, expect, it } from 'vitest';
import {
  formatDate,
  formatDateLong,
  parseCalendarDate,
  today,
} from '@/shared/domain/calendar-date';

const originalTz = process.env.TZ;
afterEach(() => {
  if (originalTz === undefined) delete process.env.TZ;
  else process.env.TZ = originalTz;
});

describe('calendar-date', () => {
  it('rejects invalid dates', () => {
    for (const v of ['2026-02-30', '2026-13-01', '2026-1-1', '', '09/12/2026']) {
      expect(() => parseCalendarDate(v)).toThrow();
    }
    expect(parseCalendarDate('2024-02-29')).toBe('2024-02-29');
  });
  it.each(['America/Sao_Paulo', 'Asia/Tokyo', 'Pacific/Honolulu'])(
    'formats without a time zone shift (TZ=%s)',
    (tz) => {
      process.env.TZ = tz;
      expect(formatDate(parseCalendarDate('2026-12-09'), 'pt-BR')).toBe('09/12/2026');
      expect(formatDateLong(parseCalendarDate('2026-12-09'), 'pt-BR')).toBe(
        '9 de dezembro de 2026',
      );
    },
  );
  it('computes today in the configured time zone at the boundary', () => {
    const now = new Date('2026-12-09T02:30:00Z');
    expect(today(now, 'America/Sao_Paulo')).toBe('2026-12-08');
    expect(today(now, 'Asia/Tokyo')).toBe('2026-12-09');
  });
});
