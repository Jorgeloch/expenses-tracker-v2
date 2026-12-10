import { z } from 'zod';
import { nickname } from './fields';

export const cardSchema = z.object({
  lastDigits: z
    .string()
    .trim()
    .superRefine((value, ctx) => {
      if (value === '') ctx.addIssue({ code: 'custom', message: 'validation.required' });
      else if (!/^[0-9]{4}$/.test(value))
        ctx.addIssue({ code: 'custom', message: 'validation.lastDigits' });
    }),
  nickname,
});

export type CardFormValues = z.input<typeof cardSchema>;
export type CardInput = z.output<typeof cardSchema>;
