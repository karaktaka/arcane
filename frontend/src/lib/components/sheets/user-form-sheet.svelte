<script lang="ts">
	import * as ResponsiveDialog from '$lib/components/ui/responsive-dialog/index.js';
	import { ArcaneButton } from '$lib/components/arcane-button/index.js';
	import StatusBadge from '$lib/components/badges/status-badge.svelte';
	import FormInput from '$lib/components/form/form-input.svelte';
	import Checkbox from '$lib/components/ui/checkbox/checkbox.svelte';
	import type { AuthorizationRole, RoleGroup } from '$lib/types/authorization.type';
	import type { User } from '$lib/types/user.type';
	import { z } from 'zod/v4';
	import { createForm, preventDefault } from '$lib/utils/form.utils';
	import { isValidUserEmail } from '$lib/utils/email.utils';
	import { m } from '$lib/paraglide/messages';
	import {
		getAllRoleGroups,
		getEditableUserRoles,
		getRoleBadgeVariant,
		getRoleLabel,
		getRoleOptionsWithAssigned,
		normalizeRoles
	} from '$lib/utils/roles.util';

	type UserFormProps = {
		open: boolean;
		userToEdit: User | null;
		customRoles?: AuthorizationRole[];
		roleGroups?: RoleGroup[];
		onSubmit: (data: { user: Partial<User> & { password?: string }; isEditMode: boolean; userId?: string }) => void;
		isLoading: boolean;
		allowUsernameEdit?: boolean;
	};

	let {
		open = $bindable(false),
		userToEdit = $bindable(),
		customRoles = [],
		roleGroups = [],
		onSubmit,
		isLoading,
		allowUsernameEdit = false
	}: UserFormProps = $props();
	void open;

	let isEditMode = $derived(!!userToEdit);
	let canEditUsername = $derived(!isEditMode || allowUsernameEdit);

	let isOidcUser = $derived(!!userToEdit?.oidcSubjectId);

	const formSchema = z.object({
		username: z.string().min(1, m.common_username_required()),
		password: z.string().optional(),
		displayName: z.string().optional(),
		email: z
			.string()
			.trim()
			.refine((value) => value === '' || isValidUserEmail(value), m.common_invalid_email()),
		roles: z.array(z.string()).min(1, m.rbac_select_at_least_one_role())
	});

	let formData = $derived({
		username: userToEdit?.username || '',
		password: '',
		displayName: userToEdit?.displayName || '',
		email: userToEdit?.email || '',
		roles: getEditableUserRoles(userToEdit)
	});

	let { inputs, ...form } = $derived(createForm<typeof formSchema>(formSchema, formData));
	let availableRoleGroups = $derived(getAllRoleGroups(roleGroups));
	let roleOptions = $derived(getRoleOptionsWithAssigned(customRoles, $inputs.roles.value));

	function handleSubmit() {
		const data = form.validate();
		if (!data) return;

		// For OIDC users, only allow role changes
		if (isOidcUser) {
			onSubmit({
				user: { roles: data.roles },
				isEditMode,
				userId: userToEdit?.id
			});
			return;
		}

		const userData: Partial<User> & { password?: string } = {
			displayName: data.displayName,
			roles: data.roles
		};

		if (data.email) {
			userData.email = data.email;
		}

		// Only include username if we're creating a new user or if editing is allowed
		if (!isEditMode || canEditUsername) {
			userData.username = data.username;
		}

		// Only include password if it's provided (for create) or if editing and password is not empty
		if (!isEditMode || (isEditMode && data.password)) {
			userData.password = data.password;
		}

		onSubmit({ user: userData, isEditMode, userId: userToEdit?.id });
	}

	function handleOpenChange(newOpenState: boolean) {
		open = newOpenState;
		if (!newOpenState) {
			userToEdit = null;
		}
	}

	function toggleRole(role: string, checked: boolean) {
		const currentRoles = $inputs.roles.value ?? [];
		let nextRoles = currentRoles;

		if (checked) {
			if (!currentRoles.includes(role)) {
				nextRoles = [...currentRoles, role];
			}
		} else {
			nextRoles = currentRoles.filter((value) => value !== role);
		}

		form.setValue('roles', normalizeRoles(nextRoles));
	}

	function applyRoleGroup(group: RoleGroup) {
		form.setValue('roles', normalizeRoles([...($inputs.roles.value ?? []), ...group.roles]));
	}
</script>

<ResponsiveDialog.Root
	bind:open
	onOpenChange={handleOpenChange}
	variant="sheet"
	title={isEditMode ? m.users_edit_title() : m.users_create_new_title()}
	description={isEditMode
		? m.users_edit_description({ username: userToEdit?.username ?? m.common_unknown() })
		: m.users_create_description()}
	contentClass="sm:max-w-[500px]"
>
	{#snippet children()}
		<form onsubmit={preventDefault(handleSubmit)} novalidate class="grid gap-4 py-6">
			<FormInput
				label={m.common_username()}
				type="text"
				description={m.users_username_description()}
				disabled={!canEditUsername || isOidcUser}
				bind:input={$inputs.username}
			/>
			<FormInput
				label={isEditMode ? m.common_password() : m.users_password_required_label()}
				type="password"
				placeholder={isOidcUser
					? m.users_password_managed_oidc()
					: isEditMode
						? m.users_password_leave_empty()
						: m.users_password_enter()}
				description={isOidcUser
					? m.users_password_description_oidc()
					: isEditMode
						? m.users_password_description_edit()
						: m.users_password_description_create()}
				disabled={isOidcUser}
				bind:input={$inputs.password}
			/>
			<FormInput
				label={m.common_display_name()}
				type="text"
				placeholder={m.users_display_name_placeholder()}
				description={m.users_display_name_description()}
				disabled={isOidcUser}
				bind:input={$inputs.displayName}
			/>
			<FormInput
				label={m.common_email()}
				type="text"
				placeholder={m.users_email_placeholder()}
				description={m.users_email_description()}
				autocomplete="email"
				disabled={isOidcUser}
				bind:input={$inputs.email}
			/>

			<div class="space-y-3">
				<div>
					<div class="text-sm font-medium">{m.rbac_user_bundles_title()}</div>
					<div class="text-muted-foreground text-xs">{m.rbac_user_bundles_description()}</div>
				</div>

				<div class="grid gap-2">
					{#each availableRoleGroups as group (group.id)}
						<div class="border-border bg-card flex flex-col gap-3 rounded-xl border p-3">
							<div class="flex flex-col gap-1 sm:flex-row sm:items-start sm:justify-between">
								<div class="min-w-0">
									<div class="text-sm font-medium">{group.name}</div>
									<p class="text-muted-foreground text-xs">
										{group.description || m.rbac_user_bundle_fallback_description()}
									</p>
								</div>
								<ArcaneButton action="base" tone="outline" type="button" class="shrink-0" onclick={() => applyRoleGroup(group)}>
									{m.rbac_apply_bundle()}
								</ArcaneButton>
							</div>
							<div class="flex flex-wrap gap-2">
								{#each group.roles as role (role)}
									<StatusBadge
										text={getRoleLabel(role, customRoles)}
										variant={getRoleBadgeVariant(role)}
										size="sm"
										minWidth="none"
									/>
								{/each}
							</div>
						</div>
					{/each}
				</div>
			</div>

			<div class="space-y-3">
				<div>
					<div class="text-sm font-medium">{m.rbac_roles_title()}</div>
					<div class="text-muted-foreground text-xs">{m.rbac_user_roles_description()}</div>
				</div>

				<div class="grid gap-3 md:grid-cols-2">
					{#each roleOptions as role (role.value)}
						<label class="border-border bg-card flex cursor-pointer items-start gap-3 rounded-xl border p-3">
							<Checkbox
								checked={$inputs.roles.value.includes(role.value)}
								onCheckedChange={(checked) => toggleRole(role.value, checked === true)}
							/>
							<div class="min-w-0 space-y-1">
								<div class="flex flex-wrap items-center gap-2">
									<span class="text-sm font-medium">{role.label}</span>
									<StatusBadge text={role.label} variant={role.variant} size="sm" minWidth="none" />
								</div>
								<p class="text-muted-foreground text-xs">{role.description}</p>
							</div>
						</label>
					{/each}
				</div>

				{#if $inputs.roles.error}
					<p class="text-destructive text-xs">{$inputs.roles.error}</p>
				{/if}
			</div>
		</form>
	{/snippet}

	{#snippet footer()}
		<div class="flex w-full flex-row gap-2">
			<ArcaneButton
				action="cancel"
				tone="outline"
				type="button"
				class="flex-1"
				onclick={() => (open = false)}
				disabled={isLoading}
			/>
			<ArcaneButton
				action={isEditMode ? 'save' : 'create'}
				type="submit"
				class="flex-1"
				disabled={isLoading}
				loading={isLoading}
				onclick={handleSubmit}
				customLabel={isEditMode ? m.users_save_changes() : m.common_create_button({ resource: m.resource_user_cap() })}
			/>
		</div>
	{/snippet}
</ResponsiveDialog.Root>
