import { defineConfig, devices } from '@playwright/test';

const CORE_PORT = 8081;
const APP_PORT = 3100;

// ADR 0029: E2E runs against a real core (database expenses_e2e) and `next start`.
export default defineConfig({
  testDir: './e2e',
  fullyParallel: true,
  retries: 0,
  reporter: [['list']],
  use: { baseURL: `http://localhost:${APP_PORT}`, trace: 'retain-on-failure' },
  projects: [
    { name: 'mobile', use: { ...devices['Pixel 7'] } },
    {
      name: 'desktop',
      use: { ...devices['Desktop Chrome'], viewport: { width: 1280, height: 800 } },
    },
  ],
  webServer: [
    {
      command: 'go run ./cmd/api',
      cwd: '../core',
      url: `http://localhost:${CORE_PORT}/healthz`,
      reuseExistingServer: true,
      timeout: 120_000,
      env: {
        PORT: String(CORE_PORT),
        DATABASE_URL:
          process.env.E2E_DATABASE_URL ??
          'postgres://expenses:expenses@localhost:5432/expenses_e2e?sslmode=disable',
        JWT_SECRET: 'e2e-secret-e2e-secret-e2e-secret-e2e-secret',
        JWT_TTL: '20s',
        RATE_LIMIT_LOGIN_IP: '10000/1m',
        RATE_LIMIT_LOGIN_EMAIL: '10000/1m',
        RATE_LIMIT_REGISTER_IP: '10000/1m',
        RATE_LIMIT_REFRESH_IP: '10000/1m',
        TRUSTED_PROXIES: '127.0.0.1,::1',
      },
    },
    {
      command: `pnpm build && pnpm exec next start -p ${APP_PORT}`,
      url: `http://localhost:${APP_PORT}/login`,
      reuseExistingServer: true,
      timeout: 240_000,
      env: {
        CORE_API_URL: `http://localhost:${CORE_PORT}`,
        SESSION_COOKIE_SECURE: 'false',
        APP_ORIGIN: `http://localhost:${APP_PORT}`,
      },
    },
  ],
});
