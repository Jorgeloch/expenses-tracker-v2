import { z } from 'zod';

const MAX_NICKNAME_LENGTH = 60;

/** Mirrors core: trimmed, at most 60 code points, empty means none. */
export const nickname = z
  .string()
  .trim()
  .refine((value) => [...value].length <= MAX_NICKNAME_LENGTH, {
    message: 'validation.nickname.tooLong',
  });

/**
 * Trimmed digits only (ASCII), integer 1-31. The form field is text and the output a number; a
 * number is accepted as input too, so parsing the output again gives the same result (the use
 * cases re-validate what the form already parsed).
 */
export const dayOfMonth = z.union([z.string(), z.number()]).transform((raw, ctx) => {
  const value = String(raw).trim();
  if (value === '') {
    ctx.addIssue({ code: 'custom', message: 'validation.required' });
    return z.NEVER;
  }
  if (!/^[0-9]+$/.test(value) || Number(value) < 1 || Number(value) > 31) {
    ctx.addIssue({ code: 'custom', message: 'validation.day.range' });
    return z.NEVER;
  }
  return Number(value);
});
