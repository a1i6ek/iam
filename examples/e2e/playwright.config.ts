import { defineConfig, devices } from '@playwright/test';

// Run by run.sh, which starts IAM and the examples and says where they are.
export default defineConfig({
	testDir: 'tests',
	fullyParallel: true,
	// A test that passes only the second time is a bug to find, not to hide.
	retries: 0,
	forbidOnly: !!process.env.CI,
	workers: process.env.CI ? 2 : 4,
	timeout: 30_000,
	expect: { timeout: 10_000 },
	reporter: process.env.CI ? [['list'], ['github'], ['html', { open: 'never' }]] : 'list',
	projects: [
		{ name: 'api', testMatch: 'api/**/*.spec.ts' },
		{
			name: 'web',
			testMatch: 'web/**/*.spec.ts',
			use: {
				...devices['Desktop Chrome'],
				// The Chrome already on this machine, and on GitHub's runners.
				channel: 'chrome',
				locale: 'en-US',
				trace: 'retain-on-failure',
				screenshot: 'only-on-failure',
			},
		},
	],
});
