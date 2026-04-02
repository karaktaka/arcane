<script lang="ts">
	import { goto } from '$app/navigation';
	import ArcaneTable from '$lib/components/arcane-table/arcane-table.svelte';
	import { UniversalMobileCard } from '$lib/components/arcane-table';
	import { ArcaneButton } from '$lib/components/arcane-button/index.js';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu/index.js';
	import StatusBadge from '$lib/components/badges/status-badge.svelte';
	import type { ColumnSpec, MobileFieldVisibility } from '$lib/components/arcane-table';
	import { ShieldCheckIcon, EllipsisIcon, EditIcon } from '$lib/icons';
	import { m } from '$lib/paraglide/messages';
	import type { AuthorizationRole } from '$lib/types/authorization.type';
	import type { Paginated, SearchPaginationSortRequest } from '$lib/types/pagination.type';
	import { getRoleBadgeVariant } from '$lib/utils/roles.util';
	import { getRolePermissionCount } from '$lib/utils/rbac.util';
	import { buildLocalPage } from './rbac-table.util';

	type RoleRow = AuthorizationRole & {
		permissionCount: number;
	};

	let {
		roles,
		requestOptions = $bindable()
	}: {
		roles: AuthorizationRole[];
		requestOptions: SearchPaginationSortRequest;
	} = $props();

	let mobileFieldVisibility = $state<Record<string, boolean>>({});
	let roleRows = $derived.by<RoleRow[]>(() =>
		roles.map((role) => ({
			...role,
			permissionCount: getRolePermissionCount(role.id, roles)
		}))
	);
	let rolePage = $derived(buildRolePage(roleRows, requestOptions));

	async function refreshRoles(options: SearchPaginationSortRequest = requestOptions) {
		requestOptions = options;
		return buildRolePage(roleRows, options);
	}

	function openRole(role: RoleRow) {
		goto(`/settings/rbac/roles/${role.id}`);
	}

	function buildRolePage(rows: RoleRow[], options: SearchPaginationSortRequest): Paginated<RoleRow> {
		return buildLocalPage(
			rows,
			options,
			(role) => `${role.name} ${role.description ?? ''} ${role.id}`,
			(role, column) => {
				switch (column) {
					case 'name':
						return role.name;
					case 'description':
						return role.description ?? '';
					case 'permissionCount':
						return role.permissionCount;
					default:
						return role.name;
				}
			}
		);
	}

	const columns = [
		{ accessorKey: 'name', title: m.common_name(), sortable: true, cell: NameCell },
		{ accessorKey: 'description', title: m.common_description(), sortable: true, cell: DescriptionCell },
		{ accessorKey: 'permissionCount', title: m.rbac_role_permissions_column(), sortable: true, cell: PermissionCountCell }
	] satisfies ColumnSpec<RoleRow>[];

	const mobileFields = [
		{ id: 'description', label: m.common_description(), defaultVisible: true },
		{ id: 'permissionCount', label: m.rbac_role_permissions_column(), defaultVisible: true }
	];
</script>

{#snippet NameCell({ item }: { item: RoleRow })}
	<button class="flex flex-wrap items-center gap-2 text-left" onclick={() => openRole(item)}>
		<span class="font-medium">{item.name}</span>
		<StatusBadge text={item.name} variant={getRoleBadgeVariant(item.id)} size="sm" minWidth="none" />
		{#if item.builtIn}
			<StatusBadge text={m.rbac_builtin_badge()} variant="gray" size="sm" minWidth="none" />
		{/if}
	</button>
{/snippet}

{#snippet DescriptionCell({ item }: { item: RoleRow })}
	<span class="text-muted-foreground">{item.description || '-'}</span>
{/snippet}

{#snippet PermissionCountCell({ item }: { item: RoleRow })}
	<StatusBadge
		text={m.rbac_permissions_count({ count: String(item.permissionCount) })}
		variant="indigo"
		size="sm"
		minWidth="none"
	/>
{/snippet}

{#snippet RoleMobileCardSnippet({ item, mobileFieldVisibility }: { item: RoleRow; mobileFieldVisibility: MobileFieldVisibility })}
	<UniversalMobileCard
		{item}
		icon={{ component: ShieldCheckIcon, variant: 'blue' }}
		title={(item: RoleRow) => item.name}
		subtitle={(item: RoleRow) => ((mobileFieldVisibility.description ?? true) ? item.description || null : null)}
		badges={[
			(item: RoleRow) => ({
				variant: getRoleBadgeVariant(item.id),
				text: m.rbac_permissions_count({ count: String(item.permissionCount) })
			}),
			(item: RoleRow) => (item.builtIn ? { variant: 'gray' as const, text: m.rbac_builtin_badge() } : null)
		]}
		fields={[]}
		rowActions={RowActions}
	/>
{/snippet}

{#snippet RowActions({ item }: { item: RoleRow })}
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
				<DropdownMenu.Item onclick={() => openRole(item)}>
					<EditIcon class="size-4" />
					{m.rbac_open_details()}
				</DropdownMenu.Item>
			</DropdownMenu.Group>
		</DropdownMenu.Content>
	</DropdownMenu.Root>
{/snippet}

<ArcaneTable
	persistKey="arcane-rbac-roles-table"
	items={rolePage}
	bind:requestOptions
	selectionDisabled={true}
	onRefresh={refreshRoles}
	{columns}
	{mobileFields}
	bind:mobileFieldVisibility
	rowActions={RowActions}
	mobileCard={RoleMobileCardSnippet}
/>
