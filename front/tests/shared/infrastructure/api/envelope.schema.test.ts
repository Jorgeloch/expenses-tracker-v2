import { describe, expect, it } from 'vitest';
import { z } from 'zod';
import { envelopeSchema } from '@/shared/infrastructure/api/envelope.schema';

const schema = envelopeSchema(z.object({ id: z.string() }));
const base = { status: 'success', message: 'OK', timestamp: '2026-12-09T12:00:00Z' };

describe('envelopeSchema', () => {
  it('accepts a valid envelope', () => {
    expect(schema.safeParse({ ...base, data: { id: 'a' } }).success).toBe(true);
  });
  it.each([
    ['missing data', { ...base }],
    ['wrong data type', { ...base, data: { id: 1 } }],
    ['error status', { ...base, status: 'error', data: { id: 'a' } }],
    ['missing status', { message: 'OK', timestamp: 't', data: { id: 'a' } }],
    ['not an object', 'x'],
  ])('rejects %s', (_label, value) => {
    expect(schema.safeParse(value).success).toBe(false);
  });
});
