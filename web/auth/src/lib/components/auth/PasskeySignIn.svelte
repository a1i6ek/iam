<script lang="ts">
	import { onMount } from 'svelte';
	import {
		browserSupportsWebAuthn,
		browserSupportsWebAuthnAutofill,
		startAuthentication
	} from '@simplewebauthn/browser';
	import { requiredSSO, signIn, type SignedIn } from '#lib/api/index.js';
	import { messageOf, useTranslator } from '#lib/i18n/index.js';
	import { Button } from '#lib/ui/index.js';

	type Props = {
		request: string | null;
		disabled?: boolean;
		onsignedin: (result: SignedIn) => unknown;
		onerror: (message: string) => void;
		/** The passkey's account signs in only through its company. */
		onsso: (connection: { slug: string; name: string }) => void;
		/** Offer the account's passkeys in the address field's autofill too
		 *  (conditional mediation): the field must say `username webauthn`. */
		autofill?: boolean;
	};

	let { request, disabled = false, onsignedin, onerror, onsso, autofill = false }: Props = $props();

	const t = useTranslator();

	let supported = $state(false);
	let signingIn = $state(false);

	onMount(() => {
		supported = browserSupportsWebAuthn();
		if (supported && autofill) void offerInAutofill();
	});

	function failed(err: unknown) {
		signingIn = false;
		const sso = requiredSSO(err);
		if (sso) onsso(sso);
		else onerror(messageOf(err, t));
	}

	async function offerInAutofill() {
		if (!(await browserSupportsWebAuthnAutofill())) return;

		let picked = false;
		try {
			const offer = await signIn.beginPasskey({ request: request ?? '' });
			const response = await startAuthentication({
				optionsJSON: offer.passkey,
				useBrowserAutofill: true
			});
			picked = signingIn = true;
			await onsignedin(await signIn.finishPasskey({ handle: offer.handle, response }));
		} catch (err) {
			// Cancelled for the button's own request, or never picked: nothing to say. A
			// sign-in that failed after a pick is.
			if (picked) {
				failed(err);
			}
		}
	}

	async function signInWithPasskey() {
		signingIn = true;

		try {
			const offer = await signIn.beginPasskey({ request: request ?? '' });

			let response;
			try {
				response = await startAuthentication({ optionsJSON: offer.passkey });
			} catch {
				onerror(t('login.passkey_cancelled'));
				signingIn = false;
				return;
			}

			await onsignedin(await signIn.finishPasskey({ handle: offer.handle, response }));
		} catch (err) {
			failed(err);
		}
	}
</script>

{#if supported}
	<Button
		icon="ri-fingerprint-line"
		block
		variant="outline"
		loading={signingIn}
		disabled={disabled || signingIn}
		onclick={signInWithPasskey}
	>
		{t('login.passkey')}
	</Button>
{/if}
