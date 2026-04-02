<script lang="ts">
	import { goto, invalidateAll } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import { ArcaneButton } from '$lib/components/arcane-button/index.js';
	import FormInput from '$lib/components/form/form-input.svelte';
	import Checkbox from '$lib/components/ui/checkbox/checkbox.svelte';
	import StatusBadge from '$lib/components/badges/status-badge.svelte';
	import { SettingsPageLayout, type SettingsActionButton } from '$lib/layouts/index.js';
	import { openConfirmDialog } from '$lib/components/confirm-dialog';
	import { rbacService } from '$lib/services/rbac-service';
	import { createForm, preventDefault } from '$lib/utils/form.utils';
	import {
		createRoleGroupId,
		ensureUniqueRoleGroupId,
		getAllRoleGroups,
		getRoleBadgeVariant,
		getRoleLabel,
		getRoleOptionsWithAssigned,
		normalizeRoleGroups,
		normalizeRoles
	} from '$lib/utils/roles.util';
	import { getPermissionCategoriesForRoles, getPermissionCountForRoles } from '$lib/utils/rbac.util';
	import type { AuthorizationRole, RoleGroup } from '$lib/types/authorization.type';
	import type { RBACOverview } from '$lib/types/rbac.type';
	import { LayersIcon, ArrowLeftIcon } from '$lib/icons';
	import { m } from '$lib/paraglide/messages';
	import { z } from 'zod/v4';

	type Props = {
		data: {
			rbac: RBACOverview;
		};
		bundleId?: string;
	};

	let { data, bundleId }: Props = $props();

	let customRoles = $derived(data.rbac.roles ?? []);
	let customGroups = $derived(normalizeRoleGroups(data.rbac.roleGroups ?? []));
	let allGroups = $derived(getAllRoleGroups(customGroups));
	let existingGroup = $derived(bundleId ? (allGroups.find((group) => group.id === bundleId) ?? null) : null);
	let isNew = $derived(!bundleId);
	let isBuiltIn = $derived(existingGroup?.builtIn === true);
	let isMissing = $derived(!isNew && !existingGroup);
	let isLoading = $state(false);

	const formSchema = z.object({
		name: z.string().trim().min(1, m.rbac_bundle_name_required()),
		description: z.string().optional(),
		roles: z.array(z.string()).min(1, m.rbac_select_at_least_one_role())
	});

	let formData = $derived({
		name: existingGroup?.name || '',
		description: existingGroup?.description || '',
		roles: existingGroup?.roles || []
	});

	let { inputs, ...form } = $derived(createForm<typeof formSchema>(formSchema, formData));
	let roleOptions = $derived(getRoleOptionsWithAssigned(customRoles, $inputs.roles.value));
	let permissionPreview = $derived(getPermissionCategoriesForRoles($inputs.roles.value, customRoles));
	let permissionCount = $derived(getPermissionCountForRoles($inputs.roles.value, customRoles));

	function goBack() {
		goto('/settings/rbac');
	}

	function toggleRole(role: string, checked: boolean) {
		if (isBuiltIn) return;

		const current = $inputs.roles.value ?? [];
		const next = checked ? [...current, role] : current.filter((value) => value !== role);
		form.setValue('roles', normalizeRoles(next));
	}

	async function handleSubmit() {
		if (isBuiltIn || isMissing) return;

		const values = form.validate();
		if (!values) return;

		isLoading = true;

		try {
			const nextBundleId =
				existingGroup?.id ||
				ensureUniqueRoleGroupId(
					createRoleGroupId(values.name),
					allGroups.map((group) => group.id)
				);

			const payload = {
				id: nextBundleId,
				name: values.name,
				description: values.description || undefined,
				roles: normalizeRoles(values.roles)
			};

			if (existingGroup) {
				await rbacService.updateBundle(existingGroup.id, payload);
			} else {
				await rbacService.createBundle(payload);
			}
			await invalidateAll();
			toast.success(isNew ? m.rbac_bundles_updated_success() : m.common_update_success({ resource: m.rbac_bundles_title() }));
			await goto(`/settings/rbac/bundles/${nextBundleId}`);
		} catch (error) {
			console.error('Failed to save RBAC bundle:', error);
			toast.error(m.rbac_bundles_updated_error());
		} finally {
			isLoading = false;
		}
	}

	function handleDelete() {
		if (!existingGroup || isBuiltIn) return;

		openConfirmDialog({
			title: m.rbac_delete_bundle_title({ name: existingGroup.name }),
			message: m.rbac_delete_bundle_message(),
			confirm: {
				label: m.rbac_delete_bundle_action(),
				destructive: true,
				action: async () => {
					isLoading = true;
					try {
						await rbacService.deleteBundle(existingGroup.id);
						await invalidateAll();
						toast.success(m.common_delete_success({ resource: `${m.rbac_bundles_title()} "${existingGroup.name}"` }));
						await goto('/settings/rbac');
					} catch (error) {
						console.error('Failed to delete RBAC bundle:', error);
						toast.error(m.common_delete_failed({ resource: `${m.rbac_bundles_title()} "${existingGroup.name}"` }));
					} finally {
						isLoading = false;
					}
				}
			}
		});
	}

	const actionButtons = $derived.by<SettingsActionButton[]>(() => {
		if (isMissing || isBuiltIn) return [];

		const buttons: SettingsActionButton[] = [
			{
				id: 'save',
				action: isNew ? 'create' : 'save',
				label: isNew ? m.rbac_create_bundle() : m.rbac_save_bundle(),
				onclick: handleSubmit,
				loading: isLoading,
				disabled: isLoading
			}
		];

		if (!isNew && existingGroup) {
			buttons.unshift({
				id: 'delete',
				action: 'remove',
				label: m.rbac_delete_bundle_action(),
				onclick: handleDelete,
				disabled: isLoading,
				loading: false
			});
		}

		return buttons;
	});
</script>

<SettingsPageLayout
	title={isNew ? m.rbac_bundle_create_title() : existingGroup?.name || m.rbac_bundle_not_found_title()}
	description={isNew
		? m.rbac_bundle_create_description()
		: isBuiltIn
			? m.rbac_builtin_bundle_detail_description()
			: existingGroup?.description || m.rbac_bundle_description_help()}
	icon={LayersIcon}
	pageType="management"
	{actionButtons}
>
	{#snippet mainContent()}
		<div class="space-y-6">
			<ArcaneButton action="base" tone="ghost" class="w-fit gap-2" onclick={goBack}>
				<ArrowLeftIcon class="size-4" />
				{m.rbac_back_to_overview()}
			</ArcaneButton>

			{#if isMissing}
				<div class="rounded-2xl border border-dashed p-6">
					<h2 class="text-lg font-semibold">{m.rbac_bundle_not_found_title()}</h2>
					<p class="text-muted-foreground mt-2 text-sm">{m.rbac_bundle_not_found_description()}</p>
				</div>
			{:else}
				<form onsubmit={preventDefault(handleSubmit)} class="grid gap-6">
					{#if isBuiltIn}
						<div class="bg-muted/30 rounded-2xl border p-4">
							<div class="flex items-center gap-2">
								<StatusBadge text={m.rbac_builtin_badge()} variant="gray" size="sm" minWidth="none" />
								<span class="text-sm font-medium">{m.rbac_builtin_bundle_notice_title()}</span>
							</div>
							<p class="text-muted-foreground mt-2 text-sm">{m.rbac_builtin_bundle_notice_description()}</p>
						</div>
					{/if}

					<div class="grid gap-4 md:grid-cols-2">
						<FormInput
							label={m.rbac_bundle_name_label()}
							type="text"
							description={m.rbac_bundle_name_help()}
							disabled={isBuiltIn}
							bind:input={$inputs.name}
						/>
						<FormInput
							label={m.common_description()}
							type="text"
							description={m.rbac_bundle_description_help()}
							disabled={isBuiltIn}
							bind:input={$inputs.description}
						/>
					</div>

					<div class="grid gap-5 xl:grid-cols-[1.1fr_0.9fr]">
						<div class="space-y-3">
							<div>
								<div class="text-sm font-medium">{m.rbac_roles_title()}</div>
								<div class="text-muted-foreground text-xs">{m.rbac_bundle_role_picker_description()}</div>
							</div>

							<div class="grid gap-3 md:grid-cols-2">
								{#each roleOptions as role (role.value)}
									<label class="border-border bg-card flex items-start gap-3 rounded-2xl border p-4">
										<Checkbox
											checked={$inputs.roles.value.includes(role.value)}
											disabled={isBuiltIn}
											onCheckedChange={(checked) => toggleRole(role.value, checked === true)}
										/>
										<div class="min-w-0 space-y-1">
											<div class="flex flex-wrap items-center gap-2">
												<span class="text-sm font-medium">{role.label}</span>
												<StatusBadge text={role.label} variant={getRoleBadgeVariant(role.value)} minWidth="none" size="sm" />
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

						<div class="rounded-2xl border p-4">
							<div class="mb-4 flex items-start justify-between gap-3">
								<div>
									<h3 class="text-sm font-semibold">{m.rbac_permission_preview_title()}</h3>
									<p class="text-muted-foreground mt-1 text-xs">
										{m.rbac_bundle_permission_preview({ count: String(permissionCount) })}
									</p>
								</div>
								<StatusBadge
									text={m.rbac_permissions_count({ count: String(permissionCount) })}
									variant="indigo"
									size="sm"
									minWidth="none"
								/>
							</div>

							<div class="space-y-4">
								{#if permissionPreview.length === 0}
									<div class="text-muted-foreground rounded-xl border border-dashed p-4 text-sm">
										{m.rbac_bundle_permission_preview_empty()}
									</div>
								{:else}
									{#each permissionPreview as category (category.id)}
										<div class="space-y-2">
											<div class="flex items-center justify-between gap-2">
												<div>
													<div class="text-sm font-medium">{category.label}</div>
													<p class="text-muted-foreground text-xs">{category.description}</p>
												</div>
												<StatusBadge text={`${category.permissions.length}`} variant="gray" size="sm" minWidth="none" />
											</div>

											<div class="flex flex-wrap gap-2">
												{#each category.permissions as permission (permission.value)}
													<StatusBadge text={permission.label} variant="gray" size="sm" minWidth="none" />
												{/each}
											</div>
										</div>
									{/each}
								{/if}
							</div>
						</div>
					</div>

					{#if existingGroup}
						<div class="bg-muted/20 rounded-2xl border p-4">
							<div class="text-sm font-medium">{m.rbac_bundle_assigned_roles_title()}</div>
							<p class="text-muted-foreground mt-1 text-xs">{m.rbac_bundle_assigned_roles_description()}</p>
							<div class="mt-3 flex flex-wrap gap-2">
								{#each $inputs.roles.value as role (role)}
									<StatusBadge
										text={getRoleLabel(role, customRoles)}
										variant={getRoleBadgeVariant(role)}
										size="sm"
										minWidth="none"
									/>
								{/each}
							</div>
						</div>
					{/if}
				</form>
			{/if}
		</div>
	{/snippet}
</SettingsPageLayout>
