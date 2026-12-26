import { browser } from '$app/env';
import { QueryClient } from '@tanstack/svelte-query';

export function createQueryClient(): QueryClient {
	return new QueryClient({
		defaultOptions: {
			queries: {
				staleTime: 30_000,
				refetchOnWindowFocus: browser,
				retry: browser ? 1 : false
			}
		}
	});
}
