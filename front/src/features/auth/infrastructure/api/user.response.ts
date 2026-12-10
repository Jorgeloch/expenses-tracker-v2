import { z } from 'zod';
import type { components } from '@/shared/infrastructure/api/core-schema';

// Stricter than the OpenAPI doc (every response field is optional there): the front relies on
// these three (ADR 0027).
export const userResponseSchema = z.object({
  id: z.string(),
  name: z.string(),
  email: z.string(),
});

export type UserResponse = z.infer<typeof userResponseSchema>;

// Compile-time check: the schema's output must be assignable to the generated core DTO.
const _alignedWithCore: components['schemas']['User'] = {} as UserResponse;
void _alignedWithCore;
