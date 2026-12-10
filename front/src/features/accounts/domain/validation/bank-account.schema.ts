import { z } from 'zod';
import { dayOfMonth, nickname } from './fields';

export const createBankAccountSchema = z.object({
  bankCode: z.string().trim().min(1, 'validation.required'),
  nickname,
  closingDay: dayOfMonth,
  dueDay: dayOfMonth,
});

/** The bank of an account can't change (core's PATCH has no `bankCode`). */
export const updateBankAccountSchema = z.object({
  nickname,
  closingDay: dayOfMonth,
  dueDay: dayOfMonth,
});

export type CreateBankAccountFormValues = z.input<typeof createBankAccountSchema>;
export type CreateBankAccountInput = z.output<typeof createBankAccountSchema>;
export type UpdateBankAccountFormValues = z.input<typeof updateBankAccountSchema>;
export type UpdateBankAccountInput = z.output<typeof updateBankAccountSchema>;
