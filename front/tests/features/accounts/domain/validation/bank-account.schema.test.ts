import { describe, expect, it } from 'vitest';
import type { z } from 'zod';
import messages from '@messages/pt-BR.json';
import {
  createBankAccountSchema,
  updateBankAccountSchema,
} from '@/features/accounts/domain/validation/bank-account.schema';

const base = { bankCode: 'nubank', nickname: '', closingDay: '1', dueDay: '9' };

function issues(input: unknown, schema: z.ZodType = createBankAccountSchema) {
  const result = schema.safeParse(input);
  return result.success ? [] : result.error.issues.map((i) => `${i.path.join('.')}:${i.message}`);
}

describe('createBankAccountSchema', () => {
  it.each(['1', '31', ' 9 ', '09'])('accepts the day %j', (day) => {
    const result = createBankAccountSchema.safeParse({ ...base, closingDay: day, dueDay: day });
    expect(result.success).toBe(true);
    if (result.success) expect(result.data.closingDay).toBe(Number(day.trim()));
  });

  it('asks for the days when empty', () => {
    expect(issues({ ...base, closingDay: '', dueDay: '  ' })).toEqual([
      'closingDay:validation.required',
      'dueDay:validation.required',
    ]);
  });

  it.each(['0', '32', '1.5', '1a', '-1', '١', '1e1'])(
    'rejects the day %j as out of range',
    (day) => {
      expect(issues({ ...base, closingDay: day })).toEqual(['closingDay:validation.day.range']);
    },
  );

  it('requires a bank', () => {
    expect(issues({ ...base, bankCode: '' })).toEqual(['bankCode:validation.required']);
    expect(issues({ ...base, bankCode: '   ' })).toEqual(['bankCode:validation.required']);
  });

  it('counts the nickname in code points: 60 emoji pass, 61 fail', () => {
    expect(issues({ ...base, nickname: '😀'.repeat(60) })).toEqual([]);
    expect(issues({ ...base, nickname: '😀'.repeat(61) })).toEqual([
      'nickname:validation.nickname.tooLong',
    ]);
  });

  it('parses its own output again to the same values (use cases re-validate)', () => {
    const once = createBankAccountSchema.parse({ ...base, nickname: ' Pessoal ' });
    expect(createBankAccountSchema.parse(once)).toEqual(once);
    expect(issues({ ...base, closingDay: 1.5 })).toEqual(['closingDay:validation.day.range']);
  });

  it('trims the nickname, and blank means none', () => {
    const named = createBankAccountSchema.parse({ ...base, nickname: '  Pessoal ' });
    expect(named.nickname).toBe('Pessoal');
    const blank = createBankAccountSchema.parse({ ...base, nickname: '   ' });
    expect(blank.nickname).toBe('');
  });
});

describe('updateBankAccountSchema', () => {
  it('has no bank code and drops it from the output', () => {
    const parsed = updateBankAccountSchema.parse({ ...base });
    expect('bankCode' in parsed).toBe(false);
    expect(parsed).toEqual({ nickname: '', closingDay: 1, dueDay: 9 });
  });

  it('validates days and nickname like create', () => {
    expect(issues({ nickname: '', closingDay: '32', dueDay: '' }, updateBankAccountSchema)).toEqual(
      ['closingDay:validation.day.range', 'dueDay:validation.required'],
    );
  });
});

describe('account validation messages', () => {
  const lookup = (key: string) =>
    key
      .split('.')
      .reduce<unknown>(
        (node, part) => (node as Record<string, unknown> | undefined)?.[part],
        messages,
      );

  it('has a pt-BR message for every key the account schemas can produce', () => {
    const keys = new Set<string>();
    for (const input of [
      { bankCode: '', nickname: '😀'.repeat(61), closingDay: '', dueDay: '' },
      { bankCode: 'x', nickname: '', closingDay: '0', dueDay: '99' },
    ]) {
      for (const schema of [createBankAccountSchema, updateBankAccountSchema]) {
        const result = schema.safeParse(input);
        if (!result.success) result.error.issues.forEach((issue) => keys.add(issue.message));
      }
    }
    expect([...keys].sort()).toEqual([
      'validation.day.range',
      'validation.nickname.tooLong',
      'validation.required',
    ]);
    for (const key of keys) expect(typeof lookup(key), key).toBe('string');
  });
});
