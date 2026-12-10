// Money is a decimal string end to end (ADR 0028). Arithmetic uses bigint cents, never number.
export type Money = string & { readonly __brand: 'Money' };

const API_MONEY = /^-?\d+(\.\d{1,2})?$/;

export function parseMoney(value: string): Money {
  if (!API_MONEY.test(value)) throw new Error('invalid money');
  return value as Money;
}

/** Parses pt-BR user input ("1.234,56", "R$ 10", "-3,00"). Returns null when invalid. */
export function parseMoneyInput(input: string): Money | null {
  let text = input
    .replace(/[\s ]/g, '')
    .replace(/^(-?)R\$/, '$1')
    .replace(/^R\$(-?)/, '$1');
  if (text === '') return null;
  const negative = text.startsWith('-');
  if (negative) text = text.slice(1);
  const [integerPart, decimalPart, ...rest] = text.split(',');
  if (rest.length > 0 || integerPart === undefined) return null;
  const integerOk = /^\d+$/.test(integerPart) || /^\d{1,3}(\.\d{3})+$/.test(integerPart);
  if (!integerOk) return null;
  if (decimalPart !== undefined && !/^\d{1,2}$/.test(decimalPart)) return null;
  const digits = integerPart.replace(/\./g, '');
  const cents = (decimalPart ?? '').padEnd(2, '0');
  return `${negative ? '-' : ''}${digits}.${cents}` as Money;
}

export function toCents(money: Money): bigint {
  const negative = money.startsWith('-');
  const [integerPart = '0', decimalPart = ''] = (negative ? money.slice(1) : money).split('.');
  const cents = BigInt(integerPart) * 100n + BigInt(decimalPart.padEnd(2, '0'));
  return negative ? -cents : cents;
}

export function fromCents(cents: bigint): Money {
  const negative = cents < 0n;
  const abs = negative ? -cents : cents;
  const integerPart = abs / 100n;
  const decimalPart = (abs % 100n).toString().padStart(2, '0');
  return `${negative ? '-' : ''}${integerPart}.${decimalPart}` as Money;
}

export function addMoney(a: Money, b: Money): Money {
  return fromCents(toCents(a) + toCents(b));
}

/** Exact: Intl.NumberFormat receives the decimal string, not a number. */
export function formatMoney(money: Money, locale: string): string {
  const formatter = new Intl.NumberFormat(locale, { style: 'currency', currency: 'BRL' });
  return formatter.format(money as unknown as number);
}
