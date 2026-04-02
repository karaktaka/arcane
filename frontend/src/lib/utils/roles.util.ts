import type { AuthorizationRole, RoleBadgeVariant, RoleGroup, RoleOption } from '$lib/types/authorization.type';
import type { User } from '$lib/types/user.type';
import { m } from '$lib/paraglide/messages';

const LEGACY_ROLE_MAP: Record<string, string> = {
	admin: 'super-admin',
	super_admin: 'super-admin',
	user: 'basic-user',
	operator: 'basic-user',
	basic_user: 'basic-user',
	viewer: 'read-only',
	read_only: 'read-only',
	readonly: 'read-only'
};

const ROLE_VARIANTS: Record<string, RoleBadgeVariant> = {
	'read-only': 'gray',
	'basic-user': 'blue',
	'super-admin': 'red',
	'environment-admin': 'purple',
	'security-admin': 'amber',
	'system-admin': 'rose'
};

const BUILTIN_ROLES = [
	{
		id: 'read-only',
		name: m.rbac_role_read_only_label(),
		description: m.rbac_role_read_only_description(),
		permissions: [
			'dashboard.read',
			'environments.read',
			'projects.read',
			'containers.read',
			'images.read',
			'volumes.read',
			'networks.read',
			'ports.read',
			'builds.read',
			'templates.read',
			'git.read',
			'logs.read'
		],
		builtIn: true
	},
	{
		id: 'basic-user',
		name: m.rbac_role_basic_user_label(),
		description: m.rbac_role_basic_user_description(),
		permissions: [
			'dashboard.read',
			'environments.read',
			'projects.read',
			'projects.manage',
			'projects.deploy',
			'containers.read',
			'containers.manage',
			'containers.exec',
			'containers.terminal',
			'images.read',
			'images.manage',
			'volumes.read',
			'volumes.manage',
			'networks.read',
			'networks.manage',
			'ports.read',
			'ports.manage',
			'builds.read',
			'builds.manage',
			'templates.read',
			'templates.manage',
			'git.read',
			'git.manage',
			'gitops.manage',
			'logs.read'
		],
		builtIn: true
	},
	{
		id: 'super-admin',
		name: m.rbac_role_super_admin_label(),
		description: m.rbac_role_super_admin_description(),
		permissions: ['*'],
		builtIn: true
	}
] satisfies AuthorizationRole[];

const COMPATIBILITY_ROLES = [
	{
		id: 'environment-admin',
		name: m.rbac_role_environment_admin_label(),
		description: m.rbac_role_environment_admin_description(),
		permissions: ['environments.manage', 'swarm.manage'],
		hidden: true
	},
	{
		id: 'security-admin',
		name: m.rbac_role_security_admin_label(),
		description: m.rbac_role_security_admin_description(),
		permissions: ['security.manage', 'notifications.manage', 'registries.manage'],
		hidden: true
	},
	{
		id: 'system-admin',
		name: m.rbac_role_system_admin_label(),
		description: m.rbac_role_system_admin_description(),
		permissions: [
			'admin.access',
			'users.manage',
			'authentication.manage',
			'settings.manage',
			'api-keys.manage',
			'events.read',
			'notifications.manage',
			'registries.manage',
			'updater.manage',
			'diagnostics.read',
			'system.manage',
			'security.manage',
			'swarm.manage',
			'authorization.manage'
		],
		hidden: true
	}
] satisfies AuthorizationRole[];

export const DEFAULT_ROLE = 'basic-user';

export function getBuiltinRoles(): AuthorizationRole[] {
	return BUILTIN_ROLES.map((role) => ({ ...role, permissions: [...role.permissions] }));
}

export function getVisibleRoles(customRoles: AuthorizationRole[] | undefined | null): AuthorizationRole[] {
	return getAllRoles(customRoles).filter((role) => !role.hidden);
}

export function getAllRoles(customRoles: AuthorizationRole[] | undefined | null): AuthorizationRole[] {
	const merged = [...getBuiltinRoles(), ...normalizeAuthorizationRoles(customRoles), ...COMPATIBILITY_ROLES];
	const deduped: AuthorizationRole[] = [];
	const seen = new Set<string>();

	for (const role of merged) {
		if (seen.has(role.id)) continue;
		seen.add(role.id);
		deduped.push({ ...role, permissions: [...role.permissions] });
	}

	return deduped;
}

export function getRoleOptions(customRoles: AuthorizationRole[] | undefined | null = []): RoleOption[] {
	return getVisibleRoles(customRoles).map((role) => ({
		value: role.id,
		label: role.name,
		description: role.description || role.name,
		variant: getRoleVariant(role.id)
	}));
}

export function getRoleOptionsWithAssigned(
	customRoles: AuthorizationRole[] | undefined | null = [],
	assignedRoles: string[] | undefined | null = []
): RoleOption[] {
	const options = getRoleOptions(customRoles);
	const seen = new Set(options.map((option) => option.value));

	for (const role of normalizeRoles(assignedRoles)) {
		if (seen.has(role)) continue;
		options.push(getRoleOption(role, customRoles));
		seen.add(role);
	}

	return options;
}

export function getBuiltinRoleGroups(): RoleGroup[] {
	return [
		{
			id: 'read-only',
			name: m.rbac_builtin_group_read_only_name(),
			description: m.rbac_builtin_group_read_only_description(),
			roles: ['read-only'],
			builtIn: true
		},
		{
			id: 'basic-user',
			name: m.rbac_builtin_group_basic_user_name(),
			description: m.rbac_builtin_group_basic_user_description(),
			roles: ['basic-user'],
			builtIn: true
		},
		{
			id: 'super-admin',
			name: m.rbac_builtin_group_super_admin_name(),
			description: m.rbac_builtin_group_super_admin_description(),
			roles: ['super-admin'],
			builtIn: true
		}
	];
}

export function normalizeRoles(roles: string[] | undefined | null): string[] {
	const normalized = new Set<string>();

	for (const role of roles ?? []) {
		const key = normalizeRoleId(role);
		if (!key) continue;
		normalized.add(LEGACY_ROLE_MAP[key] ?? key);
	}

	return [...normalized];
}

export function normalizeAuthorizationRoles(roles: AuthorizationRole[] | undefined | null): AuthorizationRole[] {
	const normalized: AuthorizationRole[] = [];
	const seen = new Set<string>([...BUILTIN_ROLES, ...COMPATIBILITY_ROLES].map((role) => role.id));

	for (const role of roles ?? []) {
		const id = normalizeRoleId(role.id || createRoleId(role.name));
		const permissions = normalizePermissions(role.permissions);
		if (!id || permissions.length === 0 || seen.has(id)) continue;

		seen.add(id);
		normalized.push({
			id,
			name: role.name?.trim() || humanizeRole(id),
			description: role.description?.trim() || undefined,
			permissions,
			builtIn: false
		});
	}

	return normalized;
}

export function getEditableUserRoles(user: User | null | undefined): string[] {
	const effective = normalizeRoles(user?.effectiveRoles);
	if (effective.length > 0) return effective;

	const assigned = normalizeRoles(user?.roles);
	if (assigned.length > 0) return assigned;

	return [DEFAULT_ROLE];
}

export function getRoleOption(role: string, customRoles: AuthorizationRole[] | undefined | null = []): RoleOption {
	const normalized = normalizeRoles([role])[0] ?? normalizeRoleId(role);
	const resolved = getAllRoles(customRoles).find((option) => option.id === normalized);
	if (resolved) {
		return {
			value: resolved.id,
			label: resolved.name,
			description: resolved.description || resolved.name,
			variant: getRoleVariant(resolved.id)
		};
	}

	return {
		value: normalized,
		label: humanizeRole(normalized),
		description: normalized,
		variant: getRoleVariant(normalized)
	};
}

export function getRoleLabel(role: string, customRoles: AuthorizationRole[] | undefined | null = []): string {
	return getRoleOption(role, customRoles).label;
}

export function getRoleDescription(role: string, customRoles: AuthorizationRole[] | undefined | null = []): string {
	return getRoleOption(role, customRoles).description;
}

export function getRoleBadgeVariant(role: string) {
	return getRoleVariant(normalizeRoles([role])[0] ?? normalizeRoleId(role));
}

export function getAllRoleGroups(customGroups: RoleGroup[] | undefined | null): RoleGroup[] {
	return [...getBuiltinRoleGroups(), ...normalizeRoleGroups(customGroups)];
}

export function normalizeRoleGroups(groups: RoleGroup[] | undefined | null): RoleGroup[] {
	return (groups ?? [])
		.map((group) => ({
			id: group.id?.trim() || createRoleGroupId(group.name),
			name: group.name?.trim() || m.rbac_untitled_bundle(),
			description: group.description?.trim() || undefined,
			roles: normalizeRoles(group.roles),
			builtIn: false
		}))
		.filter((group) => group.roles.length > 0);
}

export function createRoleId(name: string): string {
	const base = slugify(name);
	return base || `role-${Date.now().toString(36)}`;
}

export function ensureUniqueRoleId(baseId: string, existingIds: string[]): string {
	return ensureUniqueId(baseId, existingIds);
}

export function createRoleGroupId(name: string): string {
	const base = slugify(name);
	return base || `group-${Date.now().toString(36)}`;
}

export function ensureUniqueRoleGroupId(baseId: string, existingIds: string[]): string {
	return ensureUniqueId(baseId, existingIds);
}

function ensureUniqueId(baseId: string, existingIds: string[]): string {
	const existingIdSet = new Set(existingIds);
	if (!existingIdSet.has(baseId)) return baseId;

	let counter = 2;
	while (existingIdSet.has(`${baseId}-${counter}`)) {
		counter++;
	}

	return `${baseId}-${counter}`;
}

function normalizeRoleId(value: string | undefined): string {
	return value?.trim().toLowerCase() ?? '';
}

function normalizePermissions(permissions: string[] | undefined | null): string[] {
	const normalized = new Set<string>();

	for (const permission of permissions ?? []) {
		const key = permission.trim().toLowerCase();
		if (!key) continue;
		normalized.add(key);
	}

	return [...normalized];
}

function getRoleVariant(roleId: string): RoleBadgeVariant {
	if (ROLE_VARIANTS[roleId]) {
		return ROLE_VARIANTS[roleId];
	}

	const variants: RoleBadgeVariant[] = ['indigo', 'cyan', 'emerald', 'teal', 'orange', 'violet', 'sky', 'green'];
	const hash = [...roleId].reduce((total, char) => total + char.charCodeAt(0), 0);
	return variants[hash % variants.length] ?? 'gray';
}

function slugify(value: string): string {
	return value
		.trim()
		.toLowerCase()
		.replace(/[^a-z0-9]+/g, '-')
		.replace(/^-+|-+$/g, '');
}

function humanizeRole(role: string): string {
	if (!role) {
		return m.rbac_unknown_role();
	}

	return role
		.split('-')
		.filter(Boolean)
		.map((part) => part.charAt(0).toUpperCase() + part.slice(1))
		.join(' ');
}
