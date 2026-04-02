<script lang="ts">
	import { goto } from '$app/navigation';
	import ArcaneTable from '$lib/components/arcane-table/arcane-table.svelte';
	import { UniversalMobileCard } from '$lib/components/arcane-table';
	import { ArcaneButton } from '$lib/components/arcane-button/index.js';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu/index.js';
	import StatusBadge from '$lib/components/badges/status-badge.svelte';
	import type { ColumnSpec, MobileFieldVisibility } from '$lib/components/arcane-table';
	import { LayersIcon, EllipsisIcon, EditIcon } from '$lib/icons';
	import { m } from '$lib/paraglide/messages';
	import type { AuthorizationRole, RoleGroup } from '$lib/types/authorization.type';
	import type { Paginated, SearchPaginationSortRequest } from '$lib/types/pagination.type';
	import { getAllRoleGroups } from '$lib/utils/roles.util';
	import { getPermissionCountForRoles } from '$lib/utils/rbac.util';
	import { buildLocalPage } from './rbac-table.util';

	type BundleRow = RoleGroup & {
		roleCount: number;
		permissionCount: number;
	};

	let {
		roleGroups,
		customRoles,
		requestOptions = $bindable()
	}: {
		roleGroups: RoleGroup[];
		customRoles: AuthorizationRole[];
		requestOptions: SearchPaginationSortRequest;
	} = $props();

	let mobileFieldVisibility = $state<Record<string, boolean>>({});
	let bundleRows = $derived.by<BundleRow[]>(() =>
		getAllRoleGroups(roleGroups).map((group) => ({
			...group,
			roleCount: group.roles.length,
			permissionCount: getPermissionCountForRoles(group.roles, customRoles)
		}))
	);
	let bundlePage = $derived(buildBundlePage(bundleRows, requestOptions));

	async function refreshBundles(options: SearchPaginationSortRequest = requestOptions) {
		requestOptions = options;
		return buildBundlePage(bundleRows, options);
	}

	function openBundle(bundle: BundleRow) {
		goto(`/settings/rbac/bundles/${bundle.id}`);
	}

	function buildBundlePage(rows: BundleRow[], options: SearchPaginationSortRequest): Paginated<BundleRow> {
		return buildLocalPage(
			rows,
			options,
			(bundle) => `${bundle.name} ${bundle.description ?? ''} ${bundle.roles.join(' ')}`,
			(bundle, column) => {
				switch (column) {
					case 'name':
						return bundle.name;
					case 'description':
						return bundle.description ?? '';
					case 'roleCount':
						return bundle.roleCount;
					case 'permissionCount':
						return bundle.permissionCount;
					default:
						return bundle.name;
				}
			}
		);
	}

	const columns = [
		{ accessorKey: 'name', title: m.common_name(), sortable: true, cell: NameCell },
		{ accessorKey: 'description', title: m.common_description(), sortable: true, cell: DescriptionCell },
		{ accessorKey: 'roleCount', title: m.rbac_bundle_roles_column(), sortable: true, cell: RoleCountCell },
		{ accessorKey: 'permissionCount', title: m.rbac_role_permissions_column(), sortable: true, cell: PermissionCountCell }
	] satisfies ColumnSpec<BundleRow>[];

	const mobileFields = [
		{ id: 'description', label: m.common_description(), defaultVisible: true },
		{ id: 'roleCount', label: m.rbac_bundle_roles_column(), defaultVisible: true },
		{ id: 'permissionCount', label: m.rbac_role_permissions_column(), defaultVisible: true }
	];
</script>

{#snippet NameCell({ item }: { item: BundleRow })}
	<button class="flex flex-wrap items-center gap-2 text-left" onclick={() => openBundle(item)}>
		<span class="font-medium">{item.name}</span>
		{#if item.builtIn}
			<StatusBadge text={m.rbac_builtin_badge()} variant="gray" size="sm" minWidth="none" />
		{/if}
	</button>
{/snippet}

{#snippet DescriptionCell({ item }: { item: BundleRow })}
	<span class="text-muted-foreground">{item.description || '-'}</span>
{/snippet}

{#snippet RoleCountCell({ item }: { item: BundleRow })}
	<StatusBadge text={m.rbac_bundle_roles_count({ count: String(item.roleCount) })} variant="gray" size="sm" minWidth="none" />
{/snippet}

{#snippet PermissionCountCell({ item }: { item: BundleRow })}
	<StatusBadge
		text={m.rbac_permissions_count({ count: String(item.permissionCount) })}
		variant="indigo"
		size="sm"
		minWidth="none"
	/>
{/snippet}

{#snippet BundleMobileCardSnippet({
	item,
	mobileFieldVisibility
}: {
	item: BundleRow;
	mobileFieldVisibility: MobileFieldVisibility;
})}
	<UniversalMobileCard
		{item}
		icon={{ component: LayersIcon, variant: 'blue' }}
		title={(item: BundleRow) => item.name}
		subtitle={(item: BundleRow) => ((mobileFieldVisibility.description ?? true) ? item.description || null : null)}
		badges={[
			(item: BundleRow) => ({
				variant: 'gray' as const,
				text: m.rbac_bundle_roles_count({ count: String(item.roleCount) })
			}),
			(item: BundleRow) => ({
				variant: 'indigo' as const,
				text: m.rbac_permissions_count({ count: String(item.permissionCount) })
			})
		]}
		fields={[]}
		rowActions={RowActions}
	/>
{/snippet}

{#snippet RowActions({ item }: { item: BundleRow })}
	<DropdownMenu.Root>
		<DropdownMenu.Trigger>
			{#snippet child({ props })}
				<ArcaneButton {...props} action="base" tone="ghost" size="icon" class="size-8">
					<span class="sr-only">{m.common_open_menu()}</span>
					<EllipsisIcon class="size-4" />
				</ArcaneButton>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content align="end">
			<DropdownMenu.Group>
				<DropdownMenu.Item onclick={() => openBundle(item)}>
					<EditIcon class="size-4" />
					{m.rbac_open_details()}
				</DropdownMenu.Item>
			</DropdownMenu.Group>
		</DropdownMenu.Content>
	</DropdownMenu.Root>
{/snippet}

<ArcaneTable
	persistKey="arcane-rbac-bundles-table"
	items={bundlePage}
	bind:requestOptions
	selectionDisabled={true}
	onRefresh={refreshBundles}
	{columns}
	{mobileFields}
	bind:mobileFieldVisibility
	rowActions={RowActions}
	mobileCard={BundleMobileCardSnippet}
/>
