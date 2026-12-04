import { defineConfig } from '@playwright/test';
import { tmpdir, networkInterfaces } from 'node:os';
import { join } from 'node:path';
import { randomUUID } from 'node:crypto';
const baseURL = 'http://127.0.0.1:8087';
const databasePath = join(tmpdir(), `gowatch-e2e-${randomUUID()}.db`);
export default defineConfig({
  testDir: './tests/e2e',
  workers: 1,
  projects: [
    { name: 'chromium', use: { browserName: 'chromium' } },
    { name: 'firefox', use: { browserName: 'firefox' } },
    { name: 'webkit', use: { browserName: 'webkit' } },
  ],
  reporter: 'list',
  webServer: {
    command: `${process.env.GOWATCH_GO || 'go'} run -buildvcs=false ./cmd/gowatch`,
    url: `${baseURL}/healthz`,
    reuseExistingServer: false,
    timeout: 120_000,
    env: {
      GOWATCH_ADDR: '127.0.0.1:8087',
      GOWATCH_DATABASE_PATH: databasePath,
      GOWATCH_ALLOWED_CIDRS: `${Object.values(networkInterfaces()).flat().find(item => item && item.family === 'IPv4' && !item.internal && !item.address.startsWith('169.254.'))?.address}/32`,
    },
  },
  use: {
    baseURL,
    viewport: { width: 1440, height: 900 },
    trace: 'retain-on-failure',
    ...(process.env.PLAYWRIGHT_EXECUTABLE ? { launchOptions: { executablePath: process.env.PLAYWRIGHT_EXECUTABLE } } : {}),
  },
});
