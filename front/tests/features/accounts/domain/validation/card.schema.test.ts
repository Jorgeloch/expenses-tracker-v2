import { describe, expect, it } from 'vitest';
import ptBR from '@messages/pt-BR.json';
import { cardSchema } from '@/features/accounts/domain/validation/card.schema';

const messages = (input: unknown) => {
  const result = cardSchema.safeParse(input);
  return result.success ? [] : result.error.issues.map((i) => `${i.path.join('.')}:${i.message}`);
};

describe('cardSchema', () => {
  it.each(['9420', ' 9420 '])('accepts %j', (lastDigits) => {
    expect(cardSchema.parse({ lastDigits, nickname: '' }).lastDigits).toBe('9420');
  });

  it.each(['942', '94201', '94a0', '９４２０'])('rejects %j', (lastDigits) => {
    expect(messages({ lastDigits, nickname: '' })).toEqual(['lastDigits:validation.lastDigits']);
  });

  it('asks for the digits when empty', () => {
    expect(messages({ lastDigits: '', nickname: '' })).toEqual(['lastDigits:validation.required']);
  });

  it('trims the nickname and limits it to 60 code points', () => {
    expect(cardSchema.parse({ lastDigits: '9420', nickname: '  Virtual ' }).nickname).toBe(
      'Virtual',
    );
    expect(messages({ lastDigits: '9420', nickname: '😀'.repeat(61) })).toEqual([
      'nickname:validation.nickname.tooLong',
    ]);
  });
});

describe('card validation messages', () => {
  it('has a pt-BR message for every key the card schema can produce', () => {
    const keys = new Set<string>();
    for (const input of [
      { lastDigits: '', nickname: '' },
      { lastDigits: '12', nickname: '😀'.repeat(61) },
    ]) {
      const result = cardSchema.safeParse(input);
      if (!result.success) result.error.issues.forEach((issue) => keys.add(issue.message));
    }
    expect([...keys].sort()).toEqual([
      'validation.lastDigits',
      'validation.nickname.tooLong',
      'validation.required',
    ]);
    const validation = ptBR.validation as Record<string, unknown>;
    expect(typeof validation.lastDigits).toBe('string');
    expect(typeof validation.required).toBe('string');
    expect(typeof (validation.nickname as Record<string, unknown>).tooLong).toBe('string');
  });
});
