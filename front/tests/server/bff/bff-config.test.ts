// @vitest-environment node
import { describe, expect, it } from 'vitest';
import { readBffConfig } from '@/server/bff/bff-config';

describe('readBffConfig', () => {
  it('has safe defaults', () => {
    expect(readBffConfig({})).toEqual({
      coreApiUrl: 'http://localhost:8080',
      appOrigin: undefined,
      cookieSecure: true,
      clientIpHeader: 'x-forwarded-for',
    });
  });
  it('reads the environment', () => {
    const config = readBffConfig({
      CORE_API_URL: 'http://core:8080/',
      APP_ORIGIN: 'https://app.example.com/',
      SESSION_COOKIE_SECURE: 'false',
      CLIENT_IP_HEADER: 'X-Real-IP',
    });
    expect(config).toEqual({
      coreApiUrl: 'http://core:8080',
      appOrigin: 'https://app.example.com',
      cookieSecure: false,
      clientIpHeader: 'x-real-ip',
    });
  });
});
