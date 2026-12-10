import { z } from 'zod';

const PASSWORD_MIN = 8;
const PASSWORD_MAX = 256;

// Mirrors core: the password length is counted in code points (utf8.RuneCountInString).
const password = z.string().superRefine((value, ctx) => {
  const length = [...value].length;
  if (length === 0) ctx.addIssue({ code: 'custom', message: 'validation.required' });
  else if (length < PASSWORD_MIN)
    ctx.addIssue({ code: 'custom', message: 'validation.password.tooShort' });
  else if (length > PASSWORD_MAX)
    ctx.addIssue({ code: 'custom', message: 'validation.password.tooLong' });
});

export const registerSchema = z.object({
  name: z.string().trim().min(1, 'validation.required'),
  email: z
    .string()
    .trim()
    .toLowerCase()
    .min(1, 'validation.required')
    .pipe(z.email({ error: 'validation.email' })),
  password,
});

export type RegisterInput = z.infer<typeof registerSchema>;
