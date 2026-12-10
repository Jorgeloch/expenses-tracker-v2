import { describe, expect, it } from 'vitest';
import { billFor, invoiceCompetence } from '@/features/accounts/domain/services/bill-schedule';
import { parseCalendarDate } from '@/shared/domain/calendar-date';

// Copied case for case from core/tests/internal/domain/entity/bank_account_test.go
// (TestInvoiceCompetence). When that table changes, this one changes in the same change
// (ADR 0036).
const CORE_TABLE: Array<[string, number, number, string, string]> = [
  ['nubank, mid month', 1, 9, '2026-10-05', '2026-11'],
  ['nubank, on closing day', 1, 9, '2026-11-01', '2026-12'],
  ['inter, day before closing', 8, 15, '2026-11-07', '2026-11'],
  ['inter, on closing day', 8, 15, '2026-11-08', '2026-12'],
  ['due next month', 25, 5, '2026-11-20', '2026-12'],
  ['due next month, year turn', 25, 5, '2026-12-26', '2027-02'],
  ['december closing goes to january', 1, 9, '2026-12-03', '2027-01'],
  ['closing clamped to february', 31, 10, '2026-02-28', '2026-04'],
  ['before clamped closing', 31, 10, '2026-02-27', '2026-03'],
];

describe('invoiceCompetence (core table)', () => {
  it.each(CORE_TABLE)('%s', (_name, closing, due, purchase, want) => {
    expect(invoiceCompetence(parseCalendarDate(purchase), closing, due)).toBe(want);
  });
});

describe('billFor', () => {
  const bill = (purchase: string, closing: number, due: number) =>
    billFor(parseCalendarDate(purchase), closing, due);

  it('a purchase on the closing day goes to the bill that closes next month', () => {
    expect(bill('2026-11-01', 1, 9)).toEqual({
      competence: '2026-12',
      closesOn: '2026-12-01',
      dueOn: '2026-12-09',
    });
  });

  it('the day before closing stays in this month', () => {
    expect(bill('2026-11-07', 8, 15)).toEqual({
      competence: '2026-11',
      closesOn: '2026-11-08',
      dueOn: '2026-11-15',
    });
  });

  it('closing day 31 closes on the 28th in February', () => {
    expect(bill('2026-02-27', 31, 10)).toEqual({
      competence: '2026-03',
      closesOn: '2026-02-28',
      dueOn: '2026-03-10',
    });
    expect(bill('2026-02-28', 31, 10)).toEqual({
      competence: '2026-04',
      closesOn: '2026-03-31',
      dueOn: '2026-04-10',
    });
  });

  it('closing day 31 closes on the 30th in April', () => {
    expect(bill('2026-04-29', 31, 10)).toEqual({
      competence: '2026-05',
      closesOn: '2026-04-30',
      dueOn: '2026-05-10',
    });
    expect(bill('2026-04-30', 31, 10).closesOn).toBe('2026-05-31');
  });

  it('a due day before the closing day is due the month after it closes', () => {
    expect(bill('2026-12-10', 25, 5)).toEqual({
      competence: '2027-01',
      closesOn: '2026-12-25',
      dueOn: '2027-01-05',
    });
  });

  it('clamps the due day to the month', () => {
    expect(bill('2026-01-10', 1, 31)).toEqual({
      competence: '2026-02',
      closesOn: '2026-02-01',
      dueOn: '2026-02-28',
    });
  });
});
