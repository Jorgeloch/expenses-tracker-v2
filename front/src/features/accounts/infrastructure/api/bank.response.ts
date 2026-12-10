import { z } from 'zod';
import type { components } from '@/shared/infrastructure/api/core-schema';

export const bankResponseSchema = z.object({ code: z.string(), name: z.string() });
export type BankResponse = z.infer<typeof bankResponseSchema>;

// Compile-time check against the generated core DTO (ADR 0027).
const _alignedWithCore: components['schemas']['Bank'] = {} as BankResponse;
void _alignedWithCore;
