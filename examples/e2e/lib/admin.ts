import { administrator, adminUrl } from './environment.ts';

/** What an administrator does in the panel, through the API the panel uses. */
export class Admin {
	private constructor(private readonly cookie: string) {}

	static async signIn(): Promise<Admin> {
		const response = await fetch(`${adminUrl}/api/v1/admin/auth/login`, {
			method: 'POST',
			headers: { 'Content-Type': 'application/json', Origin: adminUrl },
			body: JSON.stringify(administrator),
		});
		if (!response.ok)
			throw new Error(`the administrator did not sign in: ${response.status} ${await response.text()}`);
		return new Admin(
			response.headers
				.getSetCookie()
				.map((cookie) => cookie.split(';')[0])
				.join('; '),
		);
	}

	private async call(method: string, path: string, body?: object): Promise<any> {
		const response = await fetch(`${adminUrl}/api/v1/admin${path}`, {
			method,
			headers: { 'Content-Type': 'application/json', Origin: adminUrl, Cookie: this.cookie },
			body: body && JSON.stringify(body),
		});
		const text = await response.text();
		if (!response.ok) throw new Error(`${method} ${path}: ${response.status} ${text}`);
		return text ? JSON.parse(text) : undefined;
	}

	/** A person with a password and a proved address; new accounts hold notes-user by default. */
	async createUser(email: string, password: string): Promise<string> {
		const { user } = await this.call('POST', '/users', {
			email,
			password,
			confirm_password: password,
			is_email_verified: true,
			is_password_temporary: false,
			is_active: true,
		});
		return user.id;
	}

	async userId(email: string): Promise<string> {
		const { users } = await this.call('GET', `/users?search=${encodeURIComponent(email)}`);
		const user = users.find((user: { email: string }) => user.email === email);
		if (!user) throw new Error(`no account ${email}`);
		return user.id;
	}

	private async roleId(name: string): Promise<string> {
		const { roles } = await this.call('GET', `/user-roles?search=${name}&limit=50`);
		return roles.find((role: { name: string }) => role.name === name).id;
	}

	async giveRole(userId: string, role: string) {
		await this.call('POST', `/users/${userId}/role-mappings`, { roles: [await this.roleId(role)] });
	}

	async takeRole(userId: string, role: string) {
		await this.call('DELETE', `/users/${userId}/role-mappings/${await this.roleId(role)}`);
	}

	async block(userId: string) {
		await this.call('PUT', `/users/${userId}/block`);
	}

	/** How long an application's access tokens last, in seconds. */
	async setTokenLifetime(application: string, seconds: number) {
		const { applications } = await this.call(
			'GET',
			`/applications?search=${encodeURIComponent(application)}&limit=50`,
		);
		const { id } = applications.find((app: { name: string }) => app.name === application);
		await this.call('PATCH', `/applications/${id}`, { access_token_lifetime: seconds });
	}
}
