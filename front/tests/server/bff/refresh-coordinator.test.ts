// @vitest-environment node
import { describe, expect, it } from 'vitest';
import { createRefreshCoordinator, type RefreshOutcome } from '@/server/bff/refresh-coordinator';

const ok = (label: string): RefreshOutcome => ({
  kind: 'ok',
  tokens: {
    accessToken: `a-${label}`,
    accessExpiresAt: '2026-12-09T12:15:00Z',
    refreshToken: `r-${label}`,
    refreshExpiresAt: '2026-12-10T12:00:00Z',
  },
});

function setup(outcomes: Array<RefreshOutcome | Error>) {
  let clock = 0;
  let calls = 0;
  const seen: Array<{ token: string; ip: string | undefined }> = [];
  let release: (() => void) | undefined;
  const gate = new Promise<void>((resolve) => (release = resolve));
  const coordinator = createRefreshCoordinator({
    now: () => new Date(clock),
    refresh: async (token, ip) => {
      seen.push({ token, ip });
      const outcome = outcomes[Math.min(calls, outcomes.length - 1)]!;
      calls += 1;
      await gate;
      if (outcome instanceof Error) throw outcome;
      return outcome;
    },
  });
  return {
    coordinator,
    seen,
    calls: () => calls,
    advance: (ms: number) => (clock += ms),
    release: () => release?.(),
  };
}

describe('refresh coordinator', () => {
  it('shares one in-flight call between concurrent requests', async () => {
    const t = setup([ok('1')]);
    const a = t.coordinator.refresh('tok', '1.1.1.1');
    const b = t.coordinator.refresh('tok', '2.2.2.2');
    t.release();
    expect(await a).toEqual(await b);
    expect(t.calls()).toBe(1);
  });
  it('reuses a finished result for 30 s, then calls core again', async () => {
    const t = setup([ok('1'), ok('2')]);
    t.release();
    const first = await t.coordinator.refresh('tok', undefined);
    t.advance(10_000);
    expect(await t.coordinator.refresh('tok', undefined)).toEqual(first);
    expect(t.calls()).toBe(1);
    t.advance(21_000);
    const third = await t.coordinator.refresh('tok', undefined);
    expect(t.calls()).toBe(2);
    expect(third).not.toEqual(first);
  });
  it('does not cache failures', async () => {
    const t = setup([{ kind: 'rejected' }, ok('2')]);
    t.release();
    expect((await t.coordinator.refresh('tok', undefined)).kind).toBe('rejected');
    expect((await t.coordinator.refresh('tok', undefined)).kind).toBe('ok');
    expect(t.calls()).toBe(2);
  });
  it('does not cache a 429 and passes retryAfter through', async () => {
    const t = setup([{ kind: 'transient', status: 429, retryAfter: '42' }, ok('2')]);
    t.release();
    expect(await t.coordinator.refresh('tok', undefined)).toEqual({
      kind: 'transient',
      status: 429,
      retryAfter: '42',
    });
    expect((await t.coordinator.refresh('tok', undefined)).kind).toBe('ok');
  });
  it('keeps different tokens independent', async () => {
    const t = setup([ok('1'), ok('2')]);
    t.release();
    await t.coordinator.refresh('one', undefined);
    await t.coordinator.refresh('two', undefined);
    expect(t.calls()).toBe(2);
  });
  it('forwards the client ip of the first caller', async () => {
    const t = setup([ok('1')]);
    t.release();
    await t.coordinator.refresh('tok', '9.9.9.9');
    expect(t.seen).toEqual([{ token: 'tok', ip: '9.9.9.9' }]);
  });
  it('does not leak the token in thrown errors and forgets the failed call', async () => {
    const t = setup([new Error('network down'), ok('2')]);
    t.release();
    const error = await t.coordinator.refresh('secret-token', undefined).catch((e: Error) => e);
    expect(error).toBeInstanceOf(Error);
    expect(String((error as Error).message)).not.toContain('secret-token');
    expect((await t.coordinator.refresh('secret-token', undefined)).kind).toBe('ok');
  });
  it('forget evicts a cached result so the next call goes to core', async () => {
    const t = setup([ok('1'), ok('2')]);
    t.release();
    await t.coordinator.refresh('tok', undefined);
    t.coordinator.forget('tok');
    await t.coordinator.refresh('tok', undefined);
    expect(t.calls()).toBe(2);
  });
});
