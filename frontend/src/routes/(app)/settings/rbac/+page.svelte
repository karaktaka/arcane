<script lang="ts">
	import { goto } from '$app/navigation';
	import { untrack } from 'svelte';
	import * as Tabs from '$lib/components/ui/tabs';
	import * as ResponsiveDialog from '$lib/components/ui/responsive-dialog/index.js';
	import { SettingsPageLayout, type SettingsActionButton, type SettingsStatCard } from '$lib/layouts/index.js';
	import { TabBar, type TabItem } from '$lib/components/tab-bar';
	import { ShieldCheckIcon, LayersIcon, SearchIcon, UsersIcon } from '$lib/icons';
	import { m } from '$lib/paraglide/messages';
	import type { AuthorizationRole, RoleGroup } from '$lib/types/authorization.type';
	import type { SearchPaginationSortRequest } from '$lib/types/pagination.type';
	import { getAllPermissions } from '$lib/utils/rbac.util';
	import { getVisibleRoles } from '$lib/utils/roles.util';
	import PermissionMatrix from './permission-matrix.svelte';
	import RolesTable from './roles-table.svelte';
	import BundlesTable from './bundles-table.svelte';

	let { data } = $props();

	let customRoles = $state<AuthorizationRole[]>(untrack(() => data.rbac.roles ?? []));
	let roleGroups = $state<RoleGroup[]>(untrack(() => data.rbac.roleGroups ?? []));
	let activeView = $state<'roles' | 'bundles'>('roles');
	let permissionMatrixOpen = $state(false);
	let permissionSearch = $state('');
	let roleRequestOptions = $state<SearchPaginationSortRequest>({
		pagination: { page: 1, limit: 20 },
		sort: { column: 'name', direction: 'asc' }
	});
	let bundleRequestOptions = $state<SearchPaginationSortRequest>({
		pagination: { page: 1, limit: 20 },
		sort: { column: 'name', direction: 'asc' }
	});

	let visibleRoles = $derived(getVisibleRoles(customRoles));
	let permissionDefinitions = $derived(getAllPermissions());

	const tabItems: TabItem[] = [
		{
			value: 'roles',
			label: m.rbac_tab_roles(),
			icon: ShieldCheckIcon
		},
		{
			value: 'bundles',
			label: m.rbac_tab_bundles(),
			icon: LayersIcon
		}
	];

	const statCards = $derived<SettingsStatCard[]>([
		{
			title: m.rbac_roles_stat_title(),
			value: visibleRoles.length,
			icon: ShieldCheckIcon,
			iconColor: 'text-primary'
		},
		{
			title: m.rbac_permission_keys_stat_title(),
			value: permissionDefinitions.length,
			icon: LayersIcon,
			iconColor: 'text-indigo-500'
		},
		{
			title: m.rbac_saved_bundles_stat_title(),
			value: roleGroups.length,
			icon: UsersIcon,
			iconColor: 'text-emerald-500'
		}
	]);

	const actionButtons = $derived.by<SettingsActionButton[]>(() => [
		{
			id: 'permission-matrix',
			action: 'base',
			label: m.rbac_open_permission_matrix(),
			onclick: () => {
				permissionSearch = '';
				permissionMatrixOpen = true;
			}
		},
		{
			id: 'create',
			action: 'create',
			label: activeView === 'roles' ? m.rbac_create_role() : m.rbac_create_bundle(),
			onclick: () => goto(activeView === 'roles' ? '/settings/rbac/roles/new' : '/settings/rbac/bundles/new')
		}
	]);
</script>

<SettingsPageLayout
	title={m.rbac_title()}
	description={m.rbac_page_description()}
	icon={ShieldCheckIcon}
	pageType="management"
	{statCards}
	{actionButtons}
>
	{#snippet mainContent()}
		<div class="space-y-4">
			<Tabs.Root bind:value={activeView}>
				<div class="space-y-4">
					<div class="w-fit">
						<TabBar items={tabItems} value={activeView} onValueChange={(value) => (activeView = value as 'roles' | 'bundles')} />
					</div>

					<Tabs.Content value="roles" class="space-y-4">
						<div class="space-y-1">
							<h2 class="text-lg font-semibold">{m.rbac_roles_title()}</h2>
							<p class="text-muted-foreground text-sm">{m.rbac_roles_table_description()}</p>
						</div>

						<RolesTable roles={visibleRoles} bind:requestOptions={roleRequestOptions} />
					</Tabs.Content>

					<Tabs.Content value="bundles" class="space-y-4">
						<div class="space-y-1">
							<h2 class="text-lg font-semibold">{m.rbac_bundles_title()}</h2>
							<p class="text-muted-foreground text-sm">{m.rbac_bundles_table_description()}</p>
						</div>

						<BundlesTable {roleGroups} {customRoles} bind:requestOptions={bundleRequestOptions} />
					</Tabs.Content>
				</div>
			</Tabs.Root>
		</div>
	{/snippet}
	{#snippet additionalContent()}
		<ResponsiveDialog.Root
			bind:open={permissionMatrixOpen}
			variant="dialog"
			title={m.rbac_permission_matrix_title()}
			description={m.rbac_permission_matrix_description()}
			contentClass="w-[min(96vw,1400px)] max-w-none"
			class="pb-4 md:pb-6"
			onOpenChange={(open) => {
				if (!open) {
					permissionSearch = '';
				}
			}}
		>
			<div class="space-y-6 px-4 md:px-0">
				<div class="w-full md:max-w-xs">
					<div
						class="border-input bg-background ring-offset-background focus-within:ring-ring flex h-10 w-full items-center rounded-md border px-3 py-2 text-sm focus-within:ring-2 focus-within:ring-offset-2"
					>
						<input
							class="placeholder:text-muted-foreground flex-1 bg-transparent outline-none"
							placeholder={m.rbac_search_permissions_placeholder()}
							value={permissionSearch}
							oninput={(event) => {
								permissionSearch = event.currentTarget.value;
							}}
						/>
						<SearchIcon class="text-muted-foreground size-4" />
					</div>
				</div>

				<PermissionMatrix search={permissionSearch} {customRoles} />
			</div>
		</ResponsiveDialog.Root>
	{/snippet}
</SettingsPageLayout>
