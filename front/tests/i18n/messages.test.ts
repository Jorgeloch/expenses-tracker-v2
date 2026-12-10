import { describe, expect, it } from 'vitest';
import { createTranslator } from 'next-intl';
import messages from '@messages/pt-BR.json';
import { loginSchema } from '@/features/auth/domain/validation/login.schema';
import { registerSchema } from '@/features/auth/domain/validation/register.schema';

function leaves(node: unknown, prefix = ''): Array<[string, string]> {
  if (typeof node === 'string') return [[prefix, node]];
  return Object.entries(node as Record<string, unknown>).flatMap(([key, value]) =>
    leaves(value, prefix ? `${prefix}.${key}` : key),
  );
}

const lookup = (key: string) =>
  key
    .split('.')
    .reduce<unknown>(
      (node, part) => (node as Record<string, unknown> | undefined)?.[part],
      messages,
    );

describe('pt-BR messages', () => {
  const all = leaves(messages);
  it('has no empty strings', () => {
    for (const [key, text] of all) expect(text.trim(), key).not.toBe('');
  });
  it('parses every message as ICU', () => {
    const problems: string[] = [];
    const t = createTranslator({
      locale: 'pt-BR',
      messages,
      onError: (error) => problems.push(error.message),
    }) as unknown as (key: string, values: Record<string, unknown>) => string;
    for (const [key, text] of all) {
      // Every argument the message names gets the value 1 (fine for plain, plural, number, date).
      const values: Record<string, unknown> = {};
      for (const match of text.matchAll(/\{\s*([A-Za-z_]\w*)\s*[,}]/g)) values[match[1]!] = 1;
      t(key, values);
    }
    expect(problems).toEqual([]);
  });
  it('contains every validation key the schemas can produce', () => {
    const keys = new Set<string>();
    for (const schema of [loginSchema, registerSchema]) {
      for (const input of [
        { name: '', email: '', password: '' },
        { name: ' ', email: 'x', password: 'a' },
        { name: 'a', email: 'a@b.co', password: 'a'.repeat(300) },
      ]) {
        const result = schema.safeParse(input);
        if (!result.success) result.error.issues.forEach((i) => keys.add(i.message));
      }
    }
    expect(keys.size).toBeGreaterThan(0);
    for (const key of keys) expect(typeof lookup(key), key).toBe('string');
  });
});
