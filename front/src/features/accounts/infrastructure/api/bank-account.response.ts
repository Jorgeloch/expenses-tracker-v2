import { z } from 'zod';
import type { components } from '@/shared/infrastructure/api/core-schema';

// Stricter than the OpenAPI doc (every field is optional there). The nickname is omitted or
// empty when the account has none.
export const bankAccountResponseSchema = z.object({
  id: z.string(),
  bankCode: z.string(),
  nickname: z.string().optional(),
  closingDay: z.number().int(),
  dueDay: z.number().int(),
});
export type BankAccountResponse = z.infer<typeof bankAccountResponseSchema>;

const _alignedWithCore: components['schemas']['BankAccount'] = {} as BankAccountResponse;
void _alignedWithCore;
