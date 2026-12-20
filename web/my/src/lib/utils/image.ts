import type { Attachment } from 'svelte/attachments';

/**
 * Calls `failed` when an image cannot be shown. Never `onerror={…}` on an
 * `<img>`: Svelte's server render writes it as an inline `onerror` attribute,
 * to replay an error from before hydration, and the CSP refuses inline
 * handlers. Attached here instead, an image that already failed before
 * hydration is found by decoding it.
 */
export function onImageError(failed: () => void): Attachment<HTMLImageElement> {
	return (image) => {
		if (image.complete) image.decode().catch(failed);
		image.addEventListener('error', failed);
		return () => image.removeEventListener('error', failed);
	};
}
