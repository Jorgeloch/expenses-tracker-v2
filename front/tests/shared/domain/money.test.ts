import { describe, expect, it } from 'vitest';
import {
  addMoney,
  formatMoney,
  fromCents,
  parseMoney,
  parseMoneyInput,
  toCents,
} from '@/shared/domain/money';

const plain = (s: string) => s.replace(/[  ]/g, ' ');

describe('parseMoney (API strings)', () => {
  it.each(['0', '10', '10.5', '10.55', '-3.00', '123456789012345678901234567890.12'])(
    'accepts %s',
    (v) => {
      expect(parseMoney(v)).toBe(v);
    },
  );
  it.each(['', 'abc', '1,5', '1.234', '.5', '1.', '--1', '1e3', ' 1'])('rejects %s', (v) => {
    expect(() => parseMoney(v)).toThrow();
  });
});

describe('parseMoneyInput (pt-BR user input)', () => {
  it.each([
    ['1.234,56', '1234.56'],
    ['1234,5', '1234.50'],
    ['R$ 10', '10.00'],
    ['-3,00', '-3.00'],
    ['0,05', '0.05'],
    ['10', '10.00'],
    ['1.234.567,89', '1234567.89'],
  ])('%s -> %s', (input, expected) => {
    expect(parseMoneyInput(input)).toBe(expected);
  });
  it.each(['1,2,3', 'abc', '1,234', '', 'R$', '1..2,00', '--1'])('rejects %s', (input) => {
    expect(parseMoneyInput(input)).toBeNull();
  });
});

describe('cents arithmetic', () => {
  it('converts to bigint cents without floats', () => {
    expect(toCents(parseMoney('0.1'))).toBe(10n);
    expect(toCents(parseMoney('-0.05'))).toBe(-5n);
    expect(toCents(parseMoney('12'))).toBe(1200n);
  });
  it('round trips', () => {
    for (const v of ['0.00', '0.01', '-0.05', '1234.56', '-99999999999.99']) {
      expect(fromCents(toCents(parseMoney(v)))).toBe(v);
    }
  });
  it('adds exactly', () => {
    expect(addMoney(parseMoney('0.1'), parseMoney('0.2'))).toBe('0.30');
    expect(addMoney(parseMoney('-1.00'), parseMoney('0.01'))).toBe('-0.99');
  });
  it('keeps huge values exact', () => {
    const big = parseMoney('123456789012345678901234567890.12');
    expect(addMoney(big, parseMoney('0.01'))).toBe('123456789012345678901234567890.13');
  });
});

describe('formatMoney', () => {
  it('formats BRL for pt-BR', () => {
    expect(plain(formatMoney(parseMoney('1234.56'), 'pt-BR'))).toBe('R$ 1.234,56');
    expect(plain(formatMoney(parseMoney('-10'), 'pt-BR'))).toBe('-R$ 10,00');
    expect(plain(formatMoney(parseMoney('0.1'), 'pt-BR'))).toBe('R$ 0,10');
  });
  it('is exact for huge values', () => {
    expect(plain(formatMoney(parseMoney('123456789012345678.99'), 'pt-BR'))).toBe(
      'R$ 123.456.789.012.345.678,99',
    );
  });
});
