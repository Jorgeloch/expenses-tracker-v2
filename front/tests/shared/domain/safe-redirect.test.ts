import { describe, expect, it } from 'vitest';
import { safeNext } from '@/shared/domain/safe-redirect';

describe('safeNext', () => {
  it.each([
    ['/', '/'],
    ['/expenses', '/expenses'],
    ['/expenses?tab=a&x=1', '/expenses?tab=a&x=1'],
    ['/a/b#c', '/a/b#c'],
  ])('accepts the same-origin path %s', (input, expected) => {
    expect(safeNext(input)).toBe(expected);
  });
  it.each([
    '//evil.example',
    'https://evil.example',
    'http://evil.example/x',
    '/\\evil.example',
    '\\\\evil.example',
    'javascript:alert(1)',
    'evil',
    '',
    '/\t/evil.example',
    '/\n/evil.example',
  ])('falls back to / for %j', (input) => {
    expect(safeNext(input)).toBe('/');
  });
  it('falls back to / for null and undefined', () => {
    expect(safeNext(null)).toBe('/');
    expect(safeNext(undefined)).toBe('/');
  });
});
