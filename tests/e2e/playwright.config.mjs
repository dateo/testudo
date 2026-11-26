// The console's browser tests (docs/testing/adr-testing.md, T1 layers 6
// to 10). global-setup.mjs builds and starts a throwaway console with
// --test-hooks and --topology-fixtures; every test signs in to it.
//
//   make test-e2e        light, every spec but visual and perf
//   make test-visual     screenshots against the committed baselines
//   make test-perf       the performance budgets (nightly)
//
// No retries: a test that fails now and then is fixed or quarantined
// (test.fixme with its issue, docs/testing/quarantine.md).
import { defineConfig, devices } from '@playwright/test';

const chromium = { ...devices['Desktop Chrome'], viewport: { width: 1440, height: 900 } };
export default defineConfig({
  testDir: '.',
  globalSetup: './global-setup.mjs',
  globalTeardown: './global-teardown.mjs',
  retries: 0,
  fullyParallel: false,
  workers: 1,
  timeout: 90_000,
  expect: { timeout: 10_000, toHaveScreenshot: { maxDiffPixelRatio: 0.002, animations: 'disabled' } },
  reporter: process.env.CI ? [['github'], ['html', { open: 'never' }]] : [['list']],
  use: { trace: 'retain-on-failure', screenshot: 'only-on-failure' },
  projects: [
    { name: 'light', testMatch: /(specs|live)\/.*\.spec\.mjs/, use: { ...chromium, colorScheme: 'light' } },
    { name: 'dark', testMatch: /(specs|live)\/.*\.spec\.mjs/, use: { ...chromium, colorScheme: 'dark' } },
    { name: 'visual', testMatch: /visual\/.*\.spec\.mjs/, use: { ...chromium, colorScheme: 'light' } },
    { name: 'perf', testMatch: /perf\/.*\.spec\.mjs/, use: chromium },
  ],
});
