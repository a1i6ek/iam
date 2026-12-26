export function providerAddresses(issuer: string, identifier: string) {
	const base = `${issuer.replace(/\/+$/, '')}/oauth2/sso/${identifier}`;
	return {
		callback: `${base}/callback`,
		acs: `${base}/acs`,
		metadata: `${base}/metadata`,
		entityId: `${base}/metadata`
	};
}
