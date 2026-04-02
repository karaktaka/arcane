<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { ArcaneButton } from '$lib/components/arcane-button/index.js';
	import { UsersIcon } from '$lib/icons';
	import { toast } from 'svelte-sonner';
	import { handleApiResultWithCallbacks } from '$lib/utils/api.util';
	import { tryCatch } from '$lib/utils/try-catch';
	import type { AuthorizationRole, RoleGroup } from '$lib/types/authorization.type';
	import UserTable from './user-table.svelte';
	import UserFormSheet from '$lib/components/sheets/user-form-sheet.svelte';
	import type { SearchPaginationSortRequest } from '$lib/types/pagination.type';
	import type { User } from '$lib/types/user.type';
	import type { CreateUser } from '$lib/types/user.type';
	import { m } from '$lib/paraglide/messages';
	import { userService } from '$lib/services/user-service';
	import { DEFAULT_ROLE } from '$lib/utils/roles.util';
	import { untrack } from 'svelte';
	import { SettingsPageLayout, type SettingsActionButton } from '$lib/layouts/index.js';

	let { data } = $props();

	let users = $state(untrack(() => data.users));
	let customRoles = $state<AuthorizationRole[]>(untrack(() => data.settings.authorizationRoles ?? []));
	let roleGroups = $state<RoleGroup[]>(untrack(() => data.settings.authorizationRoleGroups ?? []));
	let selectedIds = $state<string[]>([]);
	let requestOptions = $state<SearchPaginationSortRequest>(untrack(() => data.userRequestOptions));

	let isDialogOpen = $state({
		create: false,
		edit: false
	});

	let userToEdit = $state<User | null>(null);

	let isLoading = $state({
		creating: false,
		editing: false,
		refresh: false
	});

	function openCreateDialog() {
		userToEdit = null;
		isDialogOpen.create = true;
	}

	function openEditDialog(user: User) {
		userToEdit = user;
		isDialogOpen.edit = true;
	}

	async function handleUserSubmit({
		user,
		isEditMode,
		userId
	}: {
		user: Partial<User> & { password?: string };
		isEditMode: boolean;
		userId?: string;
	}) {
		const loading = isEditMode ? 'editing' : 'creating';
		isLoading[loading] = true;

		try {
			if (isEditMode && userId) {
				const safeUsername = userToEdit?.username || m.common_unknown();
				const result = await tryCatch(userService.update(userId, user));
				handleApiResultWithCallbacks({
					result,
					message: m.common_update_failed({ resource: `${m.resource_user()} "${safeUsername}"` }),
					setLoadingState: (value) => (isLoading[loading] = value),
					onSuccess: async () => {
						toast.success(m.common_update_success({ resource: `${m.resource_user()} "${safeUsername}"` }));
						users = await userService.getUsers(requestOptions);
						isDialogOpen.edit = false;
						userToEdit = null;
					}
				});
			} else {
				if (!user.username) {
					toast.error(m.common_username_required());
					isLoading[loading] = false;
					return;
				}

				const safeUsername = user.username!.trim() || m.common_unknown();

				const createUser: CreateUser = {
					username: user.username!,
					displayName: user.displayName,
					email: user.email,
					password: user.password!,
					roles: user.roles ?? [DEFAULT_ROLE]
				};

				const result = await tryCatch(userService.create(createUser));
				handleApiResultWithCallbacks({
					result,
					message: m.common_create_failed({ resource: `${m.resource_user()} "${safeUsername}"` }),
					setLoadingState: (value) => (isLoading[loading] = value),
					onSuccess: async () => {
						toast.success(m.common_create_success({ resource: `${m.resource_user()} "${safeUsername}"` }));
						users = await userService.getUsers(requestOptions);
						isDialogOpen.create = false;
					}
				});
			}
		} catch (error) {
			console.error('Failed to submit user:', error);
		}
	}

	function openRbacPage() {
		goto(resolve('/settings/rbac'));
	}

	const actionButtons: SettingsActionButton[] = $derived.by(() => [
		{
			id: 'rbac',
			action: 'base',
			label: m.rbac_open(),
			onclick: openRbacPage,
			showOnMobile: true
		},
		{
			id: 'create',
			action: 'create',
			label: m.common_create_button({ resource: m.resource_user_cap() }),
			onclick: openCreateDialog,
			loading: isLoading.creating,
			disabled: isLoading.creating
		}
	]);
</script>

<SettingsPageLayout
	title={m.users_title()}
	description={m.rbac_users_page_description()}
	icon={UsersIcon}
	pageType="management"
	{actionButtons}
>
	{#snippet mainContent()}
		<div class="border-border bg-card mb-6 rounded-3xl border p-5 shadow-sm">
			<div class="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
				<div class="space-y-1">
					<h2 class="text-base font-semibold">{m.rbac_account_assignment_title()}</h2>
					<p class="text-muted-foreground text-sm">
						{m.rbac_account_assignment_description()}
					</p>
				</div>

				<ArcaneButton action="base" tone="outline" onclick={openRbacPage} customLabel={m.rbac_open()} />
			</div>
		</div>

		<UserTable
			bind:users
			bind:selectedIds
			bind:requestOptions
			{customRoles}
			onUsersChanged={async () => {
				users = await userService.getUsers(requestOptions);
			}}
			onEditUser={openEditDialog}
		/>
	{/snippet}

	{#snippet additionalContent()}
		<UserFormSheet
			bind:open={isDialogOpen.create}
			userToEdit={null}
			{customRoles}
			{roleGroups}
			onSubmit={handleUserSubmit}
			isLoading={isLoading.creating}
		/>

		<UserFormSheet
			bind:open={isDialogOpen.edit}
			{userToEdit}
			{customRoles}
			{roleGroups}
			onSubmit={handleUserSubmit}
			isLoading={isLoading.editing}
			allowUsernameEdit={true}
		/>
	{/snippet}
</SettingsPageLayout>
