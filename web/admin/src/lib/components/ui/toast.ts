import { toast } from 'svelte-sonner';
import { messageOf } from '#lib/api/index.js';

const DURATION = 5000;
const ERROR_DURATION = 8000;

export const notify = {
	success(title: string, description?: string) {
		toast.success(title, { description, duration: DURATION });
	},

	/** Something failed: the server's sentence when it sent one, the
	    fallback otherwise — never a stack trace or a status code. */
	error(err: unknown, fallback: string) {
		toast.error(messageOf(err, fallback), { duration: ERROR_DURATION });
	},

	problem(message: string) {
		toast.error(message, { duration: ERROR_DURATION });
	}
};
