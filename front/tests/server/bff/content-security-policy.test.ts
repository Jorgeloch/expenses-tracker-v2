// @vitest-environment node
import { describe, expect, it } from 'vitest';
import { buildCsp } from '@/server/bff/content-security-policy';

const directive = (csp: string, name: string) =>
  csp
    .split(';')
    .map((d) => d.trim())
    .find((d) => d.startsWith(`${name} `)) ?? '';

describe('buildCsp (ADR 0032)', () => {
  it('has the nonce and strict-dynamic in script-src and no unsafe-inline', () => {
    const script = directive(buildCsp('abc123', false), 'script-src');
    expect(script).toContain("'nonce-abc123'");
    expect(script).toContain("'strict-dynamic'");
    expect(script).not.toContain("'unsafe-inline'");
    expect(script).not.toContain("'unsafe-eval'");
  });
  it('allows unsafe-eval in development only', () => {
    expect(directive(buildCsp('n', true), 'script-src')).toContain("'unsafe-eval'");
    expect(directive(buildCsp('n', false), 'script-src')).not.toContain("'unsafe-eval'");
  });
  it('locks down the rest', () => {
    const csp = buildCsp('n', false);
    expect(directive(csp, 'default-src')).toBe("default-src 'self'");
    expect(directive(csp, 'object-src')).toBe("object-src 'none'");
    expect(directive(csp, 'base-uri')).toBe("base-uri 'none'");
    expect(directive(csp, 'frame-ancestors')).toBe("frame-ancestors 'none'");
    expect(directive(csp, 'form-action')).toBe("form-action 'self'");
    expect(directive(csp, 'connect-src')).toBe("connect-src 'self'");
    expect(directive(csp, 'style-src')).toBe("style-src 'self' 'unsafe-inline'");
  });
});
