/** What a field hands its control, so the label, hint and error name it. */
export type FieldControl = {
	id: string;
	'aria-describedby'?: string;
	'aria-invalid'?: 'true';
	required?: boolean;
	disabled?: boolean;
};
