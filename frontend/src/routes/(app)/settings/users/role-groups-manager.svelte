<script lang="ts">
	import { ArcaneButton } from '$lib/components/arcane-button/index.js';
	import StatusBadge from '$lib/components/badges/status-badge.svelte';
	import { openConfirmDialog } from '$lib/components/confirm-dialog';
	import { EditIcon, LayersIcon, TrashIcon } from '$lib/icons';
	import type { RoleGroup } from '$lib/types/authorization.type';
	import {
		getAllRoleGroups,
		getRoleBadgeVariant,
		getRoleLabel,
		normalizeRoleGroups,
		createRoleGroupId,
		ensureUniqueRoleGroupId
	} from '$lib/utils/roles.util';
	import RoleGroupFormSheet from './role-group-form-sheet.svelte';

	type Props = {
		roleGroups?: RoleGroup[];
		isLoading?: boolean;
		onSave: (roleGroups: RoleGroup[]) => Promise<void>;
	};

	let { roleGroups = [], isLoading = false, onSave }: Props = $props();

	let roleGroupToEdit = $state<RoleGroup | null>(null);
	let isDialogOpen = $state(false);

	const customGroups = $derived(normalizeRoleGroups(roleGroups));
	const allRoleGroups = $derived(getAllRoleGroups(customGroups));

	function openCreateDialog() {
		roleGroupToEdit = null;
		isDialogOpen = true;
	}

	function openEditDialog(group: RoleGroup) {
		roleGroupToEdit = group;
		isDialogOpen = true;
	}

	async function handleSubmit({ roleGroup, isEditMode }: { roleGroup: Omit<RoleGroup, 'builtIn'>; isEditMode: boolean }) {
		const existingGroups = normalizeRoleGroups(roleGroups);
		const nextGroup = {
			...roleGroup,
			id: isEditMode
				? roleGroup.id
				: ensureUniqueRoleGroupId(
						createRoleGroupId(roleGroup.name),
						existingGroups.map((group) => group.id)
					)
		};

		const nextGroups = isEditMode
			? existingGroups.map((group) => (group.id === nextGroup.id ? { ...group, ...nextGroup } : group))
			: [...existingGroups, nextGroup];

		await onSave(nextGroups);
		isDialogOpen = false;
		roleGroupToEdit = null;
	}

	function handleDelete(group: RoleGroup) {
		openConfirmDialog({
			title: `Delete role group "${group.name}"?`,
			message: 'Users keep their currently assigned roles. This only removes the saved shortcut group.',
			confirm: {
				label: 'Delete group',
				destructive: true,
				action: async () => {
					const nextGroups = normalizeRoleGroups(roleGroups).filter((entry) => entry.id !== group.id);
					await onSave(nextGroups);
				}
			}
		});
	}
</script>

<div class="border-border bg-card mb-6 rounded-2xl border p-5">
	<div class="mb-4 flex flex-col gap-3 md:flex-row md:items-start md:justify-between">
		<div class="space-y-1">
			<div class="flex items-center gap-2">
				<LayersIcon class="text-muted-foreground size-5" />
				<h2 class="text-base font-semibold">Role groups</h2>
			</div>
			<p class="text-muted-foreground text-sm">Save reusable bundles of roles and apply them when creating or editing users.</p>
		</div>

		<ArcaneButton
			action="create"
			disabled={isLoading}
			loading={isLoading}
			customLabel="New role group"
			onclick={openCreateDialog}
		/>
	</div>

	<div class="grid gap-4 lg:grid-cols-2">
		{#each allRoleGroups as group}
			<div class="border-border bg-background rounded-xl border p-4">
				<div class="mb-3 flex items-start justify-between gap-3">
					<div class="min-w-0">
						<div class="flex flex-wrap items-center gap-2">
							<h3 class="text-sm font-semibold">{group.name}</h3>
							{#if group.builtIn}
								<StatusBadge text="Built-in" variant="gray" size="sm" minWidth="none" />
							{/if}
						</div>
						<p class="text-muted-foreground mt-1 text-xs">
							{group.description || 'Reusable role bundle for common access patterns.'}
						</p>
					</div>

					{#if !group.builtIn}
						<div class="flex items-center gap-1">
							<ArcaneButton action="base" tone="ghost" size="icon" class="size-8" onclick={() => openEditDialog(group)}>
								<EditIcon class="size-4" />
							</ArcaneButton>
							<ArcaneButton action="base" tone="ghost" size="icon" class="size-8" onclick={() => handleDelete(group)}>
								<TrashIcon class="size-4" />
							</ArcaneButton>
						</div>
					{/if}
				</div>

				<div class="flex flex-wrap gap-2">
					{#each group.roles as role}
						<StatusBadge text={getRoleLabel(role)} variant={getRoleBadgeVariant(role)} size="sm" minWidth="none" />
					{/each}
				</div>
			</div>
		{/each}
	</div>
</div>

<RoleGroupFormSheet bind:open={isDialogOpen} bind:roleGroupToEdit onSubmit={handleSubmit} {isLoading} />
