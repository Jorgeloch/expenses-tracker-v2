import { timeZone } from '@/i18n/config';
import { today as todayIn, type CalendarDate } from '@/shared/domain/calendar-date';
import { billFor } from '../../domain/services/bill-schedule';
import { dayOfMonth } from '../../domain/validation/fields';

export interface BillExample {
  today: CalendarDate;
  closesOn: CalendarDate;
  dueOn: CalendarDate;
}

/** The live example of a bill for a purchase made today; null while a day is not valid. */
export function billExample(
  closingDay: unknown,
  dueDay: unknown,
  now: Date = new Date(),
): BillExample | null {
  const closing = dayOfMonth.safeParse(closingDay);
  const due = dayOfMonth.safeParse(dueDay);
  if (!closing.success || !due.success) return null;
  const date = todayIn(now, timeZone);
  const bill = billFor(date, closing.data, due.data);
  return { today: date, closesOn: bill.closesOn, dueOn: bill.dueOn };
}
