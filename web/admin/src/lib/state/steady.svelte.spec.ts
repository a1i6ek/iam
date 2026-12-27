// @vitest-environment jsdom
import { flushSync } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { AFTER, LEAST, steady } from './steady.svelte';

describe('a loading state', () => {
	let busy = $state(false);
	let loading: { readonly shown: boolean };
	let stop: () => void;

	const set = (now: boolean) => {
		busy = now;
		flushSync();
	};

	beforeEach(() => {
		vi.useFakeTimers();
		busy = false;
		stop = $effect.root(() => {
			loading = steady(() => busy);
		});
		flushSync();
	});

	afterEach(() => {
		stop();
		vi.useRealTimers();
	});

	it('is never shown for an answer that comes at once', () => {
		set(true);
		vi.advanceTimersByTime(AFTER - 1);
		set(false);
		vi.advanceTimersByTime(AFTER + LEAST);
		expect(loading.shown).toBe(false);
	});

	it('is shown for a slow one, and long enough to be read', () => {
		set(true);
		vi.advanceTimersByTime(AFTER);
		expect(loading.shown).toBe(true);

		flushSync();
		set(false);
		vi.advanceTimersByTime(LEAST - 1);
		expect(loading.shown).toBe(true);
		vi.advanceTimersByTime(1);
		expect(loading.shown).toBe(false);
	});

	it('stays through a second load that begins before the first is put away', () => {
		set(true);
		vi.advanceTimersByTime(AFTER);
		flushSync();
		set(false);
		vi.advanceTimersByTime(LEAST / 2);
		set(true);
		vi.advanceTimersByTime(LEAST * 2);
		expect(loading.shown).toBe(true);
	});
});
