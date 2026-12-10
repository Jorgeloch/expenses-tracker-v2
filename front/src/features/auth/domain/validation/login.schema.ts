import { z } from 'zod';

// Messages are keys (ADR 0033); the View translates them.
const email = z.string().trim().toLowerCase().min(1, 'validation.required');

export const loginSchema = z.object({
  email,
  password: z.string().min(1, 'validation.required'),
});

export type LoginInput = z.infer<typeof loginSchema>;
