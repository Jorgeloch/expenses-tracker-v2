import { describe, expect, it } from 'vitest';
import {
  addMonths,
  currentYearMonth,
  formatYearMonth,
  formatYearMonthShort,
  parseYearMonth,
} from '@/shared/domain/year-month';

describe('year-month', () => {
  it('parses valid and rejects invalid', () => {
    expect(parseYearMonth('2026-12')).toBe('2026-12');
    for (const v of ['2026-13', '2026-00', '2026-1', '26-12', '2026-12-01', '']) {
      expect(() => parseYearMonth(v)).toThrow();
    }
  });
  it('adds months across years, forwards and backwards', () => {
    expect(addMonths(parseYearMonth('2026-11'), 3)).toBe('2027-02');
    expect(addMonths(parseYearMonth('2026-01'), -1)).toBe('2025-12');
    expect(addMonths(parseYearMonth('2026-01'), -13)).toBe('2024-12');
    expect(addMonths(parseYearMonth('2026-05'), 0)).toBe('2026-05');
  });
  it('formats in pt-BR', () => {
    expect(formatYearMonth(parseYearMonth('2026-12'), 'pt-BR')).toBe('dezembro de 2026');
    expect(formatYearMonthShort(parseYearMonth('2026-03'), 'pt-BR')).toMatch(/mar/i);
  });
  it('computes the current month in the given time zone', () => {
    const now = new Date('2026-12-01T02:00:00Z');
    expect(currentYearMonth(now, 'America/Sao_Paulo')).toBe('2026-11');
    expect(currentYearMonth(now, 'UTC')).toBe('2026-12');
  });
});
