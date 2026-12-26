import type { AdminAssignment, AdminAssignmentInput } from '#lib/api/index.js';

export const PANEL = 'panel';

export type Row = { key: number; role: string; scope: string };

export function rowsFrom(assignments: AdminAssignment[], next: () => number): Row[] {
	return assignments.map((assignment) => ({
		key: next(),
		role: assignment.role.id,
		scope: assignment.application?.id ?? PANEL
	}));
}

export function assignmentsOf(rows: Row[]): AdminAssignmentInput[] {
	return rows.map((row) => ({
		role_id: row.role,
		application_id: row.scope === PANEL ? null : row.scope
	}));
}

export function withRole(rows: Row[], key: number, role: string, superRole?: string): Row[] {
	return rows.map((row) =>
		row.key === key ? { ...row, role, scope: role === superRole ? PANEL : row.scope } : row
	);
}
