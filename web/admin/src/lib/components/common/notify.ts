import { messageOf } from '#lib/api/index.js';
import { notify as toast } from '#lib/ui/index.js';

export const notify = {
	success: toast.success,

	/** Something failed: the server's sentence when it sent one, the
	    fallback otherwise — never a stack trace or a status code. */
	error(err: unknown, fallback: string) {
		toast.error(messageOf(err, fallback));
	},

	problem(message: string) {
		toast.error(message);
	}
};
