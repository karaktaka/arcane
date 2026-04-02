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
	import { getPermissionCategories } from '$lib/utils/rbac.util';
	import { createRoleId, ensureUniqueRoleId, getVisibleRoles, normalizeAuthorizationRoles } from '$lib/utils/roles.util';
	import type { AuthorizationRole } from '$lib/types/authorization.type';
	import type { RBACOverview } from '$lib/types/rbac.type';
	import { ShieldCheckIcon, ArrowLeftIcon } from '$lib/icons';
	import { m } from '$lib/paraglide/messages';
	import { z } from 'zod/v4';

	type Props = {
		data: {
			rbac: RBACOverview;
		};
		roleId?: string;
	};

	let { data, roleId }: Props = $props();

	let customRoles = $derived(normalizeAuthorizationRoles(data.rbac.roles ?? []));
	let visibleRoles = $derived(getVisibleRoles(customRoles));
	let existingRole = $derived(roleId ? (visibleRoles.find((role) => role.id === roleId) ?? null) : null);
	let isNew = $derived(!roleId);
	let isBuiltIn = $derived(existingRole?.builtIn === true);
	let isMissing = $derived(!isNew && !existingRole);
	let isLoading = $state(false);

	const formSchema = z.object({
		name: z.string().trim().min(1, m.rbac_role_name_required()),
		description: z.string().optional(),
		permissions: z.array(z.string()).min(1, m.rbac_select_at_least_one_permission())
	});

	let formData = $derived({
		name: existingRole?.name || '',
		description: existingRole?.description || '',
		permissions: existingRole?.permissions || []
	});

	let permissionCategories = $derived(getPermissionCategories());
	let { inputs, ...form } = $derived(createForm<typeof formSchema>(formSchema, formData));

	function goBack() {
		goto('/settings/rbac');
	}

	function togglePermission(permission: string, checked: boolean) {
		if (isBuiltIn) return;

		const current = $inputs.permissions.value ?? [];
		const next = checked ? [...current, permission] : current.filter((value) => value !== permission);
		form.setValue('permissions', [...new Set(next.map((value) => value.trim().toLowerCase()).filter(Boolean))]);
	}

	async function handleSubmit() {
		if (isBuiltIn || isMissing) return;

		const values = form.validate();
		if (!values) return;

		isLoading = true;

		try {
			const nextRoleId =
				existingRole?.id ||
				ensureUniqueRoleId(
					createRoleId(values.name),
					visibleRoles.map((role) => role.id)
				);

			const payload = {
				id: nextRoleId,
				name: values.name,
				description: values.description || undefined,
				permissions: values.permissions
			};

			if (existingRole) {
				await rbacService.updateRole(existingRole.id, payload);
			} else {
				await rbacService.createRole(payload);
			}
			await invalidateAll();
			toast.success(isNew ? m.rbac_roles_updated_success() : m.common_update_success({ resource: m.rbac_roles_title() }));
			await goto(`/settings/rbac/roles/${nextRoleId}`);
		} catch (error) {
			console.error('Failed to save RBAC role:', error);
			toast.error(m.rbac_roles_updated_error());
		} finally {
			isLoading = false;
		}
	}

	function handleDelete() {
		if (!existingRole || isBuiltIn) return;

		openConfirmDialog({
			title: m.rbac_delete_role_title({ name: existingRole.name }),
			message: m.rbac_delete_role_message(),
			confirm: {
				label: m.rbac_delete_role_action(),
				destructive: true,
				action: async () => {
					isLoading = true;
					try {
						await rbacService.deleteRole(existingRole.id);
						await invalidateAll();
						toast.success(m.common_delete_success({ resource: `${m.rbac_roles_title()} "${existingRole.name}"` }));
						await goto('/settings/rbac');
					} catch (error) {
						console.error('Failed to delete RBAC role:', error);
						toast.error(m.common_delete_failed({ resource: `${m.rbac_roles_title()} "${existingRole.name}"` }));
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
				label: isNew ? m.rbac_create_role() : m.rbac_save_role(),
				onclick: handleSubmit,
				loading: isLoading,
				disabled: isLoading
			}
		];

		if (!isNew && existingRole) {
			buttons.unshift({
				id: 'delete',
				action: 'remove',
				label: m.rbac_delete_role_action(),
				onclick: handleDelete,
				disabled: isLoading,
				loading: false
			});
		}

		return buttons;
	});
</script>

<SettingsPageLayout
	title={isNew ? m.rbac_role_create_title() : existingRole?.name || m.rbac_role_not_found_title()}
	description={isNew
		? m.rbac_role_create_description()
		: isBuiltIn
			? m.rbac_builtin_role_detail_description()
			: existingRole?.description || m.rbac_role_description_help()}
	icon={ShieldCheckIcon}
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
					<h2 class="text-lg font-semibold">{m.rbac_role_not_found_title()}</h2>
					<p class="text-muted-foreground mt-2 text-sm">{m.rbac_role_not_found_description()}</p>
				</div>
			{:else}
				<form onsubmit={preventDefault(handleSubmit)} class="space-y-6">
					{#if isBuiltIn}
						<div class="bg-muted/30 rounded-2xl border p-4">
							<div class="flex items-center gap-2">
								<StatusBadge text={m.rbac_builtin_badge()} variant="gray" size="sm" minWidth="none" />
								<span class="text-sm font-medium">{m.rbac_builtin_role_notice_title()}</span>
							</div>
							<p class="text-muted-foreground mt-2 text-sm">{m.rbac_builtin_role_notice_description()}</p>
						</div>
					{/if}

					<div class="grid gap-4 md:grid-cols-2">
						<FormInput
							label={m.rbac_role_name_label()}
							type="text"
							description={m.rbac_role_name_help()}
							disabled={isBuiltIn}
							bind:input={$inputs.name}
						/>
						<FormInput
							label={m.common_description()}
							type="text"
							description={m.rbac_role_description_help()}
							disabled={isBuiltIn}
							bind:input={$inputs.description}
						/>
					</div>

					<div class="space-y-4">
						<div class="flex items-start justify-between gap-3">
							<div>
								<h2 class="text-lg font-semibold">{m.rbac_role_permissions_title()}</h2>
								<p class="text-muted-foreground text-sm">{m.rbac_role_permissions_description()}</p>
							</div>
							<StatusBadge
								text={m.rbac_permissions_count({ count: String(($inputs.permissions.value ?? []).length) })}
								variant="indigo"
								size="sm"
								minWidth="none"
							/>
						</div>

						<div class="grid gap-4">
							{#each permissionCategories as category (category.id)}
								<div class="rounded-2xl border p-4">
									<div class="mb-3">
										<h3 class="text-sm font-semibold">{category.label}</h3>
										<p class="text-muted-foreground mt-1 text-xs">{category.description}</p>
									</div>

									<div class="grid gap-3 md:grid-cols-2">
										{#each category.permissions as permission (permission.value)}
											<label class="border-border bg-card flex items-start gap-3 rounded-2xl border p-3">
												<Checkbox
													checked={$inputs.permissions.value.includes(permission.value)}
													disabled={isBuiltIn}
													onCheckedChange={(checked) => togglePermission(permission.value, checked === true)}
												/>
												<div class="min-w-0 space-y-1">
													<div class="text-sm font-medium">{permission.label}</div>
													<p class="text-muted-foreground text-xs">{permission.description}</p>
													<code class="text-muted-foreground text-[11px]">{permission.value}</code>
												</div>
											</label>
										{/each}
									</div>
								</div>
							{/each}
						</div>

						{#if $inputs.permissions.error}
							<p class="text-destructive text-xs">{$inputs.permissions.error}</p>
						{/if}
					</div>
				</form>
			{/if}
		</div>
	{/snippet}
</SettingsPageLayout>
