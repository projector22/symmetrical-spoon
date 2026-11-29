// SPDX-License-Identifier: GPL-3.0-or-later
import { defineConfig, devices } from '@playwright/test';

// End-to-end tests run against the real Go binary with the frontend
// embedded (see `make e2e`), using a throwaway database.
const port = 8099;

export default defineConfig({
	testDir: 'tests',
	testMatch: '**/*.e2e.ts',
	fullyParallel: false,
	retries: process.env.CI ? 1 : 0,
	reporter: process.env.CI ? 'github' : 'list',
	use: {
		baseURL: `http://127.0.0.1:${port}`,
		trace: 'retain-on-failure'
	},
	projects: [
		{ name: 'mobile', use: { ...devices['Pixel 7'] } },
		{ name: 'desktop', use: { ...devices['Desktop Chrome'] } }
	],
	webServer: {
		command: '../backend/bin/mastermind',
		url: `http://127.0.0.1:${port}/healthz`,
		reuseExistingServer: false,
		env: {
			PORT: String(port),
			DB_PATH: `${process.env.TMPDIR ?? '/tmp'}/mastermind-e2e-${Date.now()}.db`,
			AUTH_RATE_LIMIT: '1000',
			LOG_LEVEL: 'warn'
		}
	}
});
