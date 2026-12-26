import type { UserField } from '#lib/api/index.js';

export function builtins(fields: UserField[]): UserField[] {
	return fields.filter((field) => field.is_builtin);
}

export function additional(fields: UserField[]): UserField[] {
	return fields.filter((field) => !field.is_builtin);
}
