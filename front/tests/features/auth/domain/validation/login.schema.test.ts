import { describe, expect, it } from 'vitest';
import { loginSchema } from '@/features/auth/domain/validation/login.schema';

const messages = (value: unknown) => {
  const result = loginSchema.safeParse(value);
  return result.success ? [] : result.error.issues.map((i) => `${i.path.join('.')}:${i.message}`);
};

describe('loginSchema', () => {
  it('accepts and normalizes the email (trim, lowercase)', () => {
    const result = loginSchema.parse({ email: '  Maria@Example.TEST ', password: 'x' });
    expect(result).toEqual({ email: 'maria@example.test', password: 'x' });
  });
  it('requires both fields, with message keys', () => {
    expect(messages({ email: '', password: '' })).toEqual([
      'email:validation.required',
      'password:validation.required',
    ]);
    expect(messages({ email: '   ', password: 'x' })).toEqual(['email:validation.required']);
  });
  it('does not trim the password', () => {
    expect(loginSchema.parse({ email: 'a@b.co', password: ' x ' }).password).toBe(' x ');
  });
});
