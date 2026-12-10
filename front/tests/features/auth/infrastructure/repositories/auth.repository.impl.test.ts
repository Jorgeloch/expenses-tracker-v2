import { describe, expect, it, vi } from 'vitest';
import { AuthApi } from '@/features/auth/infrastructure/api/auth.api';
import { AuthRepositoryImpl } from '@/features/auth/infrastructure/repositories/auth.repository.impl';
import { FetchHttpClient } from '@/shared/infrastructure/http/http-client';

const user = { id: 'u1', name: 'Maria', email: 'm@x.co' };
const envelope = (data: unknown, status = 'success') => ({
  status,
  message: 'm',
  data,
  timestamp: 't',
});
const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });

function setup(response: () => Response) {
  const fetchMock = vi.fn(async (...args: [string, RequestInit?]) => (void args, response()));
  const repository = new AuthRepositoryImpl(
    new AuthApi(new FetchHttpClient('/bff', fetchMock as unknown as typeof fetch)),
  );
  return { repository, fetchMock };
}

describe('AuthRepositoryImpl', () => {
  it('logs in through the BFF and returns the user', async () => {
    const { repository, fetchMock } = setup(() => json(200, envelope({ user })));
    expect(await repository.login({ email: 'm@x.co', password: 'pw' })).toEqual(user);
    const [url, init] = fetchMock.mock.calls[0]!;
    expect(url).toBe('/bff/auth/login');
    expect(init?.method).toBe('POST');
    expect(JSON.parse(init?.body as string)).toEqual({ email: 'm@x.co', password: 'pw' });
  });
  it('maps a login 401 to InvalidCredentialsError (credentials context)', async () => {
    const { repository } = setup(() => json(401, envelope({ code: 'unauthorized' }, 'error')));
    await expect(repository.login({ email: 'a@b.co', password: 'x' })).rejects.toMatchObject({
      kind: 'invalid_credentials',
    });
  });
  it('registers through the BFF', async () => {
    const { repository, fetchMock } = setup(() => json(201, envelope({ user })));
    expect(
      await repository.register({ name: 'Maria', email: 'm@x.co', password: 'abcdefgh' }),
    ).toEqual(user);
    const [url, init] = fetchMock.mock.calls[0]!;
    expect(url).toBe('/bff/auth/register');
    expect(JSON.parse(init?.body as string)).toEqual({
      name: 'Maria',
      email: 'm@x.co',
      password: 'abcdefgh',
    });
  });
  it('maps a register 409 to ConflictError', async () => {
    const { repository } = setup(() => json(409, envelope({ code: 'conflict' }, 'error')));
    await expect(
      repository.register({ name: 'M', email: 'm@x.co', password: 'abcdefgh' }),
    ).rejects.toMatchObject({ kind: 'conflict' });
  });
  it('logs out through the BFF', async () => {
    const { repository, fetchMock } = setup(() => new Response(null, { status: 204 }));
    await repository.logout();
    const [url, init] = fetchMock.mock.calls[0]!;
    expect(url).toBe('/bff/auth/logout');
    expect(init?.method).toBe('POST');
  });
  it('reads the current user through the proxy and maps a 401 to session_expired', async () => {
    const ok = setup(() => json(200, envelope(user)));
    expect(await ok.repository.currentUser()).toEqual(user);
    expect(ok.fetchMock.mock.calls[0]![0]).toBe('/bff/core/me');
    const expired = setup(() => json(401, envelope({ code: 'unauthorized' }, 'error')));
    await expect(expired.repository.currentUser()).rejects.toMatchObject({
      kind: 'session_expired',
    });
  });
  it('rejects a malformed user with UnexpectedResponseError', async () => {
    const { repository } = setup(() => json(200, envelope({ user: { name: 'x' } })));
    await expect(repository.login({ email: 'a@b.co', password: 'x' })).rejects.toMatchObject({
      kind: 'unexpected',
    });
  });
});
