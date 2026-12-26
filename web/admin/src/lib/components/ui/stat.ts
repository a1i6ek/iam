export type Delta = {
	text: string;
	direction: 'up' | 'down' | 'flat';
	good: boolean | null;
	title: string;
};
