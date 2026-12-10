import 'server-only';
import { z } from 'zod';
import type { components } from '@/shared/infrastructure/api/core-schema';
import type { BffConfig } from './bff-config';
import { forwardedFor } from './client-ip';
import type { RefreshOutcome } from './refresh-coordinator';
import type { SessionTokens } from './session-cookies';

// Response schemas follow ADR 0031 and are stricter than the doc; the compile-time checks below
// keep them assignable to core's generated types (ADR 0027).
const tokenFields = {
  token: z.string().min(1),
  expiresAt: z.string().min(1),
  refreshToken: z.string().min(1),
  refreshExpiresAt: z.string().min(1),
};
const sessionEnvelope = z.object({
  data: z.object({ ...tokenFields, user: z.looseObject({ id: z.string() }) }),
});
const refreshEnvelope = z.object({ data: z.object(tokenFields) });

// Compile-time check against the generated core types (ADR 0027): a contract change breaks here.
type SchemaOf<S extends z.ZodType> = z.infer<S>;
export type RefreshAligned = SchemaOf<
  typeof refreshEnvelope
>['data'] extends components['schemas']['RefreshResponse']
  ? true
  : never;
export type SessionAligned = SchemaOf<
  typeof sessionEnvelope
>['data'] extends components['schemas']['LoginResponse']
  ? true
  : never;
export const _aligned: [RefreshAligned, SessionAligned] = [true, true];

type TokenFields = z.infer<z.ZodObject<typeof tokenFields>>;

function toTokens(data: TokenFields): SessionTokens {
  return {
    accessToken: data.token,
    accessExpiresAt: data.expiresAt,
    refreshToken: data.refreshToken,
    refreshExpiresAt: data.refreshExpiresAt,
  };
}

export type AuthCall =
  | { kind: 'ok'; status: number; tokens: SessionTokens; user: unknown }
  | { kind: 'passthrough'; status: number; body: string; retryAfter: string | null }
  | { kind: 'invalid' };

export interface CoreAuthClient {
  login(body: string, ip: string | undefined): Promise<AuthCall>;
  register(body: string, ip: string | undefined): Promise<AuthCall>;
  refresh(refreshToken: string, ip: string | undefined): Promise<RefreshOutcome>;
  logout(refreshToken: string, ip: string | undefined): Promise<void>;
}

export function createCoreAuthClient(deps: {
  fetch: typeof fetch;
  config: BffConfig;
}): CoreAuthClient {
  const url = (path: string) => `${deps.config.coreApiUrl}/api/v1/auth/${path}`;
  const post = (path: string, body: string, ip: string | undefined) =>
    deps.fetch(url(path), {
      method: 'POST',
      headers: {
        'content-type': 'application/json',
        accept: 'application/json',
        ...forwardedFor(ip),
      },
      body,
      cache: 'no-store',
      redirect: 'manual',
    });

  async function authenticate(
    path: string,
    body: string,
    ip: string | undefined,
  ): Promise<AuthCall> {
    const response = await post(path, body, ip);
    const text = await response.text();
    if (response.status === 200 || response.status === 201) {
      let parsed: z.infer<typeof sessionEnvelope>;
      try {
        parsed = sessionEnvelope.parse(JSON.parse(text));
      } catch {
        return { kind: 'invalid' };
      }
      return {
        kind: 'ok',
        status: response.status,
        tokens: toTokens(parsed.data),
        user: parsed.data.user,
      };
    }
    return {
      kind: 'passthrough',
      status: response.status,
      body: text,
      retryAfter: response.headers.get('retry-after'),
    };
  }

  return {
    login: (body, ip) => authenticate('login', body, ip),
    register: (body, ip) => authenticate('register', body, ip),
    async refresh(refreshToken, ip) {
      let response: Response;
      try {
        response = await post('refresh', JSON.stringify({ refreshToken }), ip);
      } catch {
        return { kind: 'transient', status: 502 };
      }
      if (response.status === 200) {
        try {
          const parsed = refreshEnvelope.parse(await response.json());
          return { kind: 'ok', tokens: toTokens(parsed.data) };
        } catch {
          return { kind: 'transient', status: 502 };
        }
      }
      await response.body?.cancel();
      if (response.status === 400 || response.status === 401) return { kind: 'rejected' };
      if (response.status === 429) {
        const retryAfter = response.headers.get('retry-after');
        return retryAfter
          ? { kind: 'transient', status: 429, retryAfter }
          : { kind: 'transient', status: 429 };
      }
      return { kind: 'transient', status: 502 };
    },
    async logout(refreshToken, ip) {
      try {
        const response = await post('logout', JSON.stringify({ refreshToken }), ip);
        await response.body?.cancel();
      } catch {
        // failures are ignored: the cookies are deleted anyway
      }
    },
  };
}
