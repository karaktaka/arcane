<script lang="ts">
	import * as ResponsiveDialog from '$lib/components/ui/responsive-dialog/index.js';
	import { ArcaneButton } from '$lib/components/arcane-button/index.js';
	import FormInput from '$lib/components/form/form-input.svelte';
	import Checkbox from '$lib/components/ui/checkbox/checkbox.svelte';
	import StatusBadge from '$lib/components/badges/status-badge.svelte';
	import { createForm, preventDefault } from '$lib/utils/form.utils';
	import { ROLE_OPTIONS, getRoleBadgeVariant, normalizeRoles } from '$lib/utils/roles.util';
	import type { RoleGroup } from '$lib/types/authorization.type';
	import { z } from 'zod/v4';

	type RoleGroupFormProps = {
		open: boolean;
		roleGroupToEdit: RoleGroup | null;
		onSubmit: (detail: { roleGroup: Omit<RoleGroup, 'builtIn'>; isEditMode: boolean }) => void;
		isLoading: boolean;
	};

	let { open = $bindable(false), roleGroupToEdit = $bindable(), onSubmit, isLoading }: RoleGroupFormProps = $props();

	const formSchema = z.object({
		name: z.string().trim().min(1, 'Group name is required'),
		description: z.string().optional(),
		roles: z.array(z.string()).min(1, 'Select at least one role')
	});

	let isEditMode = $derived(!!roleGroupToEdit);
	let formData = $derived({
		name: roleGroupToEdit?.name || '',
		description: roleGroupToEdit?.description || '',
		roles: roleGroupToEdit?.roles || []
	});

	let { inputs, ...form } = $derived(createForm<typeof formSchema>(formSchema, formData));

	function toggleRole(role: string, checked: boolean) {
		const current = $inputs.roles.value ?? [];
		const next = checked ? [...current, role] : current.filter((value) => value !== role);
		form.setValue('roles', normalizeRoles(next));
	}

	function handleSubmit() {
		const data = form.validate();
		if (!data) return;

		onSubmit({
			roleGroup: {
				id: roleGroupToEdit?.id || '',
				name: data.name,
				description: data.description || undefined,
				roles: normalizeRoles(data.roles)
			},
			isEditMode
		});
	}

	function handleOpenChange(nextOpen: boolean) {
		open = nextOpen;
		if (!nextOpen) {
			roleGroupToEdit = null;
		}
	}
</script>

<ResponsiveDialog.Root
	bind:open
	onOpenChange={handleOpenChange}
	variant="sheet"
	title={isEditMode ? 'Edit role group' : 'Create role group'}
	description={isEditMode
		? `Update the reusable role bundle for ${roleGroupToEdit?.name ?? 'this group'}.`
		: 'Create a reusable bundle of roles to speed up user access assignment.'}
	contentClass="sm:max-w-[560px]"
>
	{#snippet children()}
		<form onsubmit={preventDefault(handleSubmit)} class="grid gap-4 py-6">
			<FormInput label="Group name" type="text" description="Shown when assigning access to a user." bind:input={$inputs.name} />
			<FormInput
				label="Description"
				type="text"
				description="Optional helper text for administrators."
				bind:input={$inputs.description}
			/>

			<div class="space-y-3">
				<div>
					<div class="text-sm font-medium">Roles</div>
					<div class="text-muted-foreground text-xs">Choose one or more built-in roles to include in this group.</div>
				</div>

				<div class="grid gap-3 md:grid-cols-2">
					{#each ROLE_OPTIONS as role}
						<label class="border-border bg-card flex cursor-pointer items-start gap-3 rounded-xl border p-3">
							<Checkbox
								checked={$inputs.roles.value.includes(role.value)}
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
				customLabel={isEditMode ? 'Save group' : 'Create group'}
			/>
		</div>
	{/snippet}
</ResponsiveDialog.Root>
