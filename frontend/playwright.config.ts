import { defineConfig } from '@playwright/test';

// E2E berjalan terhadap stack penuh (docker compose up). Contoh lokal:
//   CREATE_RATE_LIMIT=1000 API_RATE_LIMIT=1000 docker compose up --build -d
//   npm run e2e
// Lokal memakai Google Chrome yang terpasang (tanpa mengunduh browser). CI memakai Chromium bawaan Playwright.
// Ubah dengan E2E_CHANNEL (mis. "msedge") atau E2E_CHANNEL="" untuk Chromium bawaan.
const channel = process.env.E2E_CHANNEL ?? (process.env.CI ? '' : 'chrome');

export default defineConfig({
  testDir: './e2e',
  timeout: 45_000,
  expect: { timeout: 10_000 },
  // Semua tes berbagi satu backend dan satu IP, jadi berjalan berurutan
  fullyParallel: false,
  workers: 1,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [['github'], ['html', { open: 'never' }]] : 'list',
  use: {
    baseURL: process.env.E2E_BASE_URL ?? 'http://localhost:3000',
    ...(channel ? { channel } : {}),
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
});
