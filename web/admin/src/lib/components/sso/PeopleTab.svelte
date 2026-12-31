<script module lang="ts">
	const matchings = [
		{ value: 'link', label: 'Link it to the provider' },
		{ value: 'deny', label: 'Refuse: it signs in as before' }
	];

	const usual = {
		oidc: { email: 'email', groups: 'groups', firstName: 'given_name', lastName: 'family_name' },
		saml: { email: 'mail', groups: 'memberOf', firstName: 'givenName', lastName: 'surname' }
	} as const;
</script>

<script lang="ts">
	import type { Role } from '#lib/api/index.js';
	import { FieldGrid, FormSection, Select, SwitchField, TextField } from '#lib/ui/index.js';
	import type { SSOForm } from './form.svelte';
	import RoleMappings from './RoleMappings.svelte';
	import { givableRoles } from './state';

	type Props = {
		form: SSOForm;
		roles: Role[];
		canReadRoles: boolean;
		readOnly: boolean;
	};

	let { form, roles, canReadRoles, readOnly }: Props = $props();

	const placeholders = $derived(usual[form.protocol]);
</script>

<FormSection
	title="Accounts"
	description="What happens to an account when somebody signs in through it."
>
	<Select
		label="An address that already has an account"
		bind:value={form.matching}
		options={matchings}
		hint="An account is linked only once its address is verified."
		readonly={readOnly}
	/>
	<SwitchField
		label="Create accounts on first sign-in"
		description="Just-in-time provisioning. Off, only people who already have an account here can sign in."
		bind:checked={form.createUsers}
		disabled={readOnly}
	/>
	<SwitchField
		label="Update names on every sign-in"
		description="The provider is where they are kept, so a change there reaches here."
		bind:checked={form.syncProfile}
		disabled={readOnly}
	/>
</FormSection>

<FormSection
	title="Attributes"
	description="The claim or attribute names. Empty reads the usual ones."
>
	<FieldGrid>
		<TextField
			label="Email"
			bind:value={form.emailAttribute}
			placeholder={placeholders.email}
			readonly={readOnly}
		/>
		<TextField
			label="Groups"
			bind:value={form.groupsAttribute}
			placeholder={placeholders.groups}
			readonly={readOnly}
		/>
		<TextField
			label="First name"
			bind:value={form.firstNameAttribute}
			placeholder={placeholders.firstName}
			readonly={readOnly}
		/>
		<TextField
			label="Last name"
			bind:value={form.lastNameAttribute}
			placeholder={placeholders.lastName}
			readonly={readOnly}
		/>
	</FieldGrid>
</FormSection>

<FormSection
	title="Roles from groups"
	description="Everybody the provider puts in a group gets the role, at every sign-in."
>
	<RoleMappings
		bind:mappings={() => form.mappings, (mappings) => (form.mappings = mappings)}
		roles={givableRoles(roles, form.mappings)}
		canRead={canReadRoles}
		{readOnly}
	/>
	<SwitchField
		label="Take mapped roles away too"
		description="Someone no longer in a group loses its role at their next sign-in. Off, mapped roles are only ever added."
		bind:checked={form.syncRoles}
		disabled={readOnly}
	/>
</FormSection>
