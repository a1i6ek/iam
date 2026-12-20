import type { Session } from '#lib/server/session.js';

declare global {
	namespace App {
		interface Locals {
			/** The signed-in person's tokens, fresh; null when signed out. */
			session: Session | null;
		}
	}
}

export {};
