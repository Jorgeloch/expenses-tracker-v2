import { describe, expect, it } from 'vitest';
import { registerSchema } from '@/features/auth/domain/validation/register.schema';

const valid = { name: 'Maria', email: 'maria@example.test', password: 'abcdefgh' };
const messages = (value: unknown) => {
  const result = registerSchema.safeParse(value);
  return result.success ? [] : result.error.issues.map((i) => `${i.path.join('.')}:${i.message}`);
};

describe('registerSchema', () => {
  it('accepts a valid input', () => {
    expect(registerSchema.parse(valid)).toEqual(valid);
  });
  it('trims the name and rejects a blank one', () => {
    expect(registerSchema.parse({ ...valid, name: '  Maria  ' }).name).toBe('Maria');
    expect(messages({ ...valid, name: '   ' })).toEqual(['name:validation.required']);
  });
  it('trims and lowercases the email, and validates its format', () => {
    expect(registerSchema.parse({ ...valid, email: ' Maria@Example.TEST ' }).email).toBe(
      'maria@example.test',
    );
    expect(messages({ ...valid, email: 'not-an-email' })).toEqual(['email:validation.email']);
    expect(messages({ ...valid, email: '' })).toEqual(['email:validation.required']);
  });
  it('counts the password in code points: 7 fails, 8 passes, 256 passes, 257 fails', () => {
    expect(messages({ ...valid, password: 'a'.repeat(7) })).toEqual([
      'password:validation.password.tooShort',
    ]);
    expect(messages({ ...valid, password: 'a'.repeat(8) })).toEqual([]);
    expect(messages({ ...valid, password: 'a'.repeat(256) })).toEqual([]);
    expect(messages({ ...valid, password: 'a'.repeat(257) })).toEqual([
      'password:validation.password.tooLong',
    ]);
  });
  it('counts an emoji as one character', () => {
    expect(messages({ ...valid, password: '😀'.repeat(8) })).toEqual([]);
    expect(messages({ ...valid, password: '😀'.repeat(7) })).toEqual([
      'password:validation.password.tooShort',
    ]);
    expect(messages({ ...valid, password: '😀'.repeat(256) })).toEqual([]);
    expect(messages({ ...valid, password: '😀'.repeat(257) })).toEqual([
      'password:validation.password.tooLong',
    ]);
  });
  it('requires the password', () => {
    expect(messages({ ...valid, password: '' })).toEqual(['password:validation.required']);
  });
});
