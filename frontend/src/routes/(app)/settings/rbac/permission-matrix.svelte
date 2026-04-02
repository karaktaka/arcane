<script lang="ts">
	import StatusBadge from '$lib/components/badges/status-badge.svelte';
	import { CheckIcon, MinusIcon } from '$lib/icons';
	import type { AuthorizationRole } from '$lib/types/authorization.type';
	import { getAllPermissions, getPermissionCategories, roleHasPermission } from '$lib/utils/rbac.util';
	import { getRoleOptions } from '$lib/utils/roles.util';
	import { m } from '$lib/paraglide/messages';

	type Props = {
		search?: string;
		customRoles?: AuthorizationRole[];
	};

	let { search = '', customRoles = [] }: Props = $props();

	let normalizedSearch = $derived(search.trim().toLowerCase());
	let permissions = $derived(getAllPermissions());
	let roleOptions = $derived(getRoleOptions(customRoles));
	let categoryMap = $derived(
		new Map(
			getPermissionCategories().map((category) => [
				category.id,
				{
					label: category.label,
					variant: getCategoryVariant(category.id)
				}
			])
		)
	);
	let filteredPermissions = $derived.by(() =>
		permissions.filter((permission) => {
			if (!normalizedSearch) return true;
			const haystack = `${permission.label} ${permission.description} ${permission.value}`.toLowerCase();
			return haystack.includes(normalizedSearch);
		})
	);

	function getCategoryVariant(category: string) {
		switch (category) {
			case 'observability':
				return 'violet';
			case 'projects':
				return 'indigo';
			case 'runtime':
				return 'purple';
			case 'infrastructure':
				return 'sky';
			case 'security':
				return 'rose';
			default:
				return 'gray';
		}
	}

	function getCategoryMeta(category: string) {
		return categoryMap.get(category);
	}
</script>

<div class="space-y-4">
	{#if filteredPermissions.length === 0}
		<div class="text-muted-foreground rounded-2xl border border-dashed p-6 text-sm">
			{m.rbac_permission_no_matches()}
		</div>
	{:else}
		<div class="border-border overflow-hidden rounded-3xl border">
			<div class="hidden overflow-x-auto lg:block">
				<table class="min-w-full text-sm">
					<thead class="bg-muted/40">
						<tr class="border-border border-b">
							<th class="w-[28rem] px-5 py-3 text-left font-medium">{m.rbac_permission_column_title()}</th>
							<th class="w-[12rem] px-4 py-3 text-left font-medium">{m.rbac_category_column_title()}</th>
							{#each roleOptions as role (role.value)}
								<th class="px-3 py-3 text-center font-medium">
									<div class="flex flex-col items-center gap-2">
										<StatusBadge text={role.label} variant={role.variant} size="sm" minWidth="none" />
									</div>
								</th>
							{/each}
						</tr>
					</thead>
					<tbody>
						{#each filteredPermissions as permission (permission.value)}
							<tr class="border-border/70 border-b last:border-b-0">
								<td class="px-5 py-4 align-top">
									<div class="space-y-1">
										<div class="font-medium">{permission.label}</div>
										<p class="text-muted-foreground text-xs">{permission.description}</p>
										<code class="text-muted-foreground text-[11px]">{permission.value}</code>
									</div>
								</td>
								<td class="px-4 py-4 align-top">
									{#if getCategoryMeta(permission.category) as permissionCategory}
										<StatusBadge text={permissionCategory.label} variant={permissionCategory.variant} size="sm" minWidth="none" />
									{/if}
								</td>
								{#each roleOptions as role (role.value)}
									<td class="px-3 py-4 text-center align-middle">
										{#if roleHasPermission(role.value, permission.value, customRoles)}
											<div class="bg-primary/10 text-primary mx-auto flex size-8 items-center justify-center rounded-full">
												<CheckIcon class="size-4" />
											</div>
										{:else}
											<div class="text-muted-foreground/60 mx-auto flex size-8 items-center justify-center rounded-full">
												<MinusIcon class="size-4" />
											</div>
										{/if}
									</td>
								{/each}
							</tr>
						{/each}
					</tbody>
				</table>
			</div>

			<div class="grid gap-4 p-4 lg:hidden">
				{#each filteredPermissions as permission (permission.value)}
					<div class="rounded-2xl border p-4">
						<div class="mb-3 space-y-2">
							<div class="flex flex-wrap items-start gap-2">
								<div class="font-medium">{permission.label}</div>
								{#if getCategoryMeta(permission.category) as permissionCategory}
									<StatusBadge text={permissionCategory.label} variant={permissionCategory.variant} size="sm" minWidth="none" />
								{/if}
							</div>
							<p class="text-muted-foreground text-xs">{permission.description}</p>
							<code class="text-muted-foreground text-[11px]">{permission.value}</code>
						</div>

						<div class="flex flex-wrap gap-2">
							{#each roleOptions.filter( (role) => roleHasPermission(role.value, permission.value, customRoles) ) as role (role.value)}
								<StatusBadge text={role.label} variant={role.variant} size="sm" minWidth="none" />
							{/each}
						</div>
					</div>
				{/each}
			</div>
		</div>
	{/if}
</div>
