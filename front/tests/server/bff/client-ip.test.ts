// @vitest-environment node
import { describe, expect, it } from 'vitest';
import { clientIp, forwardedFor } from '@/server/bff/client-ip';

const h = (init: Record<string, string>) => new Headers(init);

describe('clientIp (ADR 0034)', () => {
  it('takes the right-most X-Forwarded-For entry, not a spoofed left-most one', () => {
    expect(clientIp(h({ 'x-forwarded-for': '6.6.6.6, 203.0.113.9' }))).toBe('203.0.113.9');
    expect(clientIp(h({ 'x-forwarded-for': '6.6.6.6, 7.7.7.7 ,198.51.100.4' }))).toBe(
      '198.51.100.4',
    );
    expect(clientIp(h({ 'x-forwarded-for': '203.0.113.9' }))).toBe('203.0.113.9');
  });
  it('falls back to x-real-ip', () => {
    expect(clientIp(h({ 'x-real-ip': '198.51.100.7' }))).toBe('198.51.100.7');
  });
  it('is undefined with nothing, and the header is omitted', () => {
    expect(clientIp(h({}))).toBeUndefined();
    expect(forwardedFor(undefined)).toEqual({});
  });
  it('builds the header to send to core', () => {
    expect(forwardedFor('203.0.113.9')).toEqual({ 'x-forwarded-for': '203.0.113.9' });
  });
  it('ignores empty entries', () => {
    expect(clientIp(h({ 'x-forwarded-for': ' , ' }))).toBeUndefined();
  });
  it('reads a configured header instead (CLIENT_IP_HEADER, e.g. x-real-ip set by the proxy)', () => {
    const headers = h({ 'x-real-ip': '198.51.100.7', 'x-forwarded-for': '6.6.6.6' });
    expect(clientIp(headers, 'x-real-ip')).toBe('198.51.100.7');
    expect(clientIp(h({ 'x-forwarded-for': '6.6.6.6' }), 'x-real-ip')).toBeUndefined();
    expect(clientIp(h({ 'x-client-ip': '1.1.1.1, 2.2.2.2' }), 'X-Client-IP')).toBe('2.2.2.2');
  });
});
