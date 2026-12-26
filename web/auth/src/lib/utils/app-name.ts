import type { Application } from '#lib/api/index.js';
import type { Translate } from '#lib/i18n/index.js';

export function nameOf(application: Application | null | undefined, t: Translate): string {
	if (!application) return '';

	return application.account ? t('shell.account') : application.name;
}
