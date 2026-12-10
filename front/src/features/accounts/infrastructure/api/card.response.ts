import { z } from 'zod';
import type { components } from '@/shared/infrastructure/api/core-schema';

export const cardResponseSchema = z.object({
  id: z.string(),
  bankAccountId: z.string(),
  lastDigits: z.string(),
  nickname: z.string().optional(),
});
export type CardResponse = z.infer<typeof cardResponseSchema>;

const _alignedWithCore: components['schemas']['Card'] = {} as CardResponse;
void _alignedWithCore;
