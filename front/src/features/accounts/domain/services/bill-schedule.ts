import { parseCalendarDate, type CalendarDate } from '@/shared/domain/calendar-date';
import { parseYearMonth, type YearMonth } from '@/shared/domain/year-month';

// Port of core's entity.BankAccount.InvoiceCompetence (ADR 0036). It is used only to EXPLAIN the
// closing and due days in the UI; nothing computed here is sent to core or used for amounts.

export interface Bill {
  /** The bill's month: the month it is due (core's competence). */
  readonly competence: YearMonth;
  readonly closesOn: CalendarDate;
  readonly dueOn: CalendarDate;
}

const daysIn = (year: number, month: number) => new Date(Date.UTC(year, month, 0)).getUTCDate();

interface Month {
  year: number;
  month: number;
}

function addMonths({ year, month }: Month, months: number): Month {
  const index = year * 12 + (month - 1) + months;
  return { year: Math.floor(index / 12), month: (index % 12) + 1 };
}

const pad = (value: number, size = 2) => String(value).padStart(size, '0');

function toYearMonth({ year, month }: Month): YearMonth {
  return parseYearMonth(`${pad(year, 4)}-${pad(month)}`);
}

function toDate({ year, month }: Month, day: number): CalendarDate {
  return parseCalendarDate(
    `${pad(year, 4)}-${pad(month)}-${pad(Math.min(day, daysIn(year, month)))}`,
  );
}

function parts(date: CalendarDate): { month: Month; day: number } {
  const [year = 0, month = 1, day = 1] = date.split('-').map(Number);
  return { month: { year, month }, day };
}

/** The month the bill closes in, and the month it is due in. */
function schedule(purchase: CalendarDate, closingDay: number, dueDay: number) {
  const { month, day } = parts(purchase);
  const closing = Math.min(closingDay, daysIn(month.year, month.month));
  const closesIn = day >= closing ? addMonths(month, 1) : month;
  const dueIn = dueDay <= closingDay ? addMonths(closesIn, 1) : closesIn;
  return { closesIn, dueIn };
}

export function invoiceCompetence(
  purchase: CalendarDate,
  closingDay: number,
  dueDay: number,
): YearMonth {
  return toYearMonth(schedule(purchase, closingDay, dueDay).dueIn);
}

export function billFor(purchase: CalendarDate, closingDay: number, dueDay: number): Bill {
  const { closesIn, dueIn } = schedule(purchase, closingDay, dueDay);
  return {
    competence: toYearMonth(dueIn),
    closesOn: toDate(closesIn, closingDay),
    dueOn: toDate(dueIn, dueDay),
  };
}
