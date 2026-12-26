import { applyAction, type SubmitFunction } from '$app/forms';

import { ApiError } from '#lib/api/index.js';
import type { ActionProblem } from '#lib/server/actions.js';

type Options<T> = {
	input: () => unknown;
	when?: () => boolean;
	pending?: (busy: boolean) => void;
	done: (data: T) => unknown;
	failed?: (error: ApiError) => unknown;
};

export function submit<T>(options: Options<T>): SubmitFunction {
	return ({ formElement, formData, cancel }) => {
		if (options.when && !options.when()) {
			cancel();
			return;
		}

		formData.set('input', JSON.stringify(options.input()));
		options.pending?.(true);
		const release = holdFields(formElement);

		return async ({ result }) => {
			release();
			options.pending?.(false);

			switch (result.type) {
				case 'success':
					await options.done(result.data as T);
					break;
				case 'redirect':
					await applyAction(result);
					break;
				case 'failure': {
					const { error } = result.data as ActionProblem;
					await options.failed?.(
						new ApiError(error.status, error.message, error.code, error.params)
					);
					break;
				}
				case 'error':
					await options.failed?.(
						new ApiError(result.status ?? 500, 'Something went wrong', 'unknown')
					);
			}
		};
	};
}

function holdFields(form: HTMLFormElement): () => void {
	const fields = [
		...form.querySelectorAll<HTMLInputElement | HTMLTextAreaElement>('input, textarea')
	].filter((field) => !field.readOnly);

	form.setAttribute('aria-busy', 'true');
	for (const field of fields) {
		field.readOnly = true;
		field.dataset.held = '';
	}

	return () => {
		form.removeAttribute('aria-busy');
		for (const field of fields) {
			field.readOnly = false;
			delete field.dataset.held;
		}
	};
}
