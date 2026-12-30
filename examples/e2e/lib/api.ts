/** One of the protected APIs, called as an app calls it. */
export class Api {
	constructor(
		readonly url: string,
		readonly accessToken?: string,
	) {}

	async call(method: string, path: string, body?: object) {
		const response = await fetch(this.url + path, {
			method,
			headers: {
				...(this.accessToken ? { Authorization: `Bearer ${this.accessToken}` } : {}),
				...(body ? { 'Content-Type': 'application/json' } : {}),
			},
			body: body && JSON.stringify(body),
		});
		const text = await response.text();
		return {
			status: response.status,
			body: (text ? JSON.parse(text) : undefined) as any,
			challenge: response.headers.get('www-authenticate') ?? '',
		};
	}

	get = (path: string) => this.call('GET', path);
	post = (path: string, body: object) => this.call('POST', path, body);
	patch = (path: string, body: object) => this.call('PATCH', path, body);
	delete = (path: string, body?: object) => this.call('DELETE', path, body);
}
