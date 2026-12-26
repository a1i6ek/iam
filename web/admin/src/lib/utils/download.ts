export function saveFile(name: string, text: string, type = 'application/json'): void {
	const url = URL.createObjectURL(new Blob([text], { type }));
	const link = Object.assign(document.createElement('a'), { href: url, download: name });
	link.click();
	URL.revokeObjectURL(url);
}

export function saveJson(name: string, value: unknown): void {
	saveFile(name, JSON.stringify(value, null, 2));
}

export function datedName(subject: string, now = new Date()): string {
	return `${subject}-${now.toISOString().slice(0, 10)}.json`;
}
