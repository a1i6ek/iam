import { defineEnvVars } from '@sveltejs/kit/env';

export const variables = defineEnvVars({
	API_URL: { schema: (input) => input || 'http://localhost:8080' },
	MY_URL: { schema: (input) => input || 'http://localhost:5174' }
});
