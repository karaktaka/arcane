import type { User } from '$lib/types/user.type';
import type { RoleGroup, RoleOption } from '$lib/types/authorization.type';

const LEGACY_ROLE_MAP: Record<string, string> = {
	admin: 'super-admin',
	super_admin: 'super-admin',
	user: 'operator'
};

// Keep in sync with backend/internal/authorization/policy.go legacyRoleMap so
// legacy assignments render consistently in the frontend role picker.

export const ROLE_OPTIONS: RoleOption[] = [
	{
		value: 'viewer',
		label: 'Viewer',
		description: 'Read-only access to dashboards, resources, and logs.',
		variant: 'gray'
	},
	{
		value: 'operator',
		label: 'Operator',
		description: 'Operate projects, containers, images, builds, networks, volumes, and terminals.',
		variant: 'blue'
	},
	{
		value: 'environment-admin',
		label: 'Environment Admin',
		description: 'Manage environments and swarm-level administration tasks.',
		variant: 'purple'
	},
	{
		value: 'security-admin',
		label: 'Security Admin',
		description: 'Manage security-sensitive workflows such as registries and notifications.',
		variant: 'amber'
	},
	{
		value: 'system-admin',
		label: 'System Admin',
		description: 'Manage users, authentication, system settings, API keys, updater, and diagnostics.',
		variant: 'rose'
	},
	{
		value: 'super-admin',
		label: 'Super Admin',
		description: 'Unrestricted access to every permission in Arcane.',
		variant: 'red'
	}
];

export const DEFAULT_ROLE = 'operator';

export const BUILTIN_ROLE_GROUPS: RoleGroup[] = [
	{
		id: 'viewer',
		name: 'Read-only access',
		description: 'Good for dashboards, inventory, and troubleshooting without write access.',
		roles: ['viewer'],
		builtIn: true
	},
	{
		id: 'operations',
		name: 'Operations team',
		description: 'Everyday operational access for projects, containers, images, and builds.',
		roles: ['operator'],
		builtIn: true
	},
	{
		id: 'environment-admin',
		name: 'Environment admin',
		description: 'Operations access plus environment and swarm administration.',
		roles: ['operator', 'environment-admin'],
		builtIn: true
	},
	{
		id: 'security-admin',
		name: 'Security admin',
		description: 'Read access plus security and registry management tasks.',
		roles: ['viewer', 'security-admin'],
		builtIn: true
	},
	{
		id: 'system-admin',
		name: 'System admin',
		description: 'Operations access plus global administration features.',
		roles: ['operator', 'system-admin'],
		builtIn: true
	},
	{
		id: 'super-admin',
		name: 'Super admin',
		description: 'Unrestricted access across all Arcane capabilities.',
		roles: ['super-admin'],
		builtIn: true
	}
];

export function normalizeRoles(roles: string[] | undefined | null): string[] {
	const normalized = new Set<string>();

	for (const role of roles ?? []) {
		const key = role.trim().toLowerCase();
		if (!key) continue;
		normalized.add(LEGACY_ROLE_MAP[key] ?? key);
	}

	return [...normalized];
}

export function getEditableUserRoles(user: User | null | undefined): string[] {
	const effective = normalizeRoles(user?.effectiveRoles);
	if (effective.length > 0) return effective;

	const assigned = normalizeRoles(user?.roles);
	if (assigned.length > 0) return assigned;

	return [DEFAULT_ROLE];
}

export function getRoleOption(role: string): RoleOption {
	const normalized = normalizeRoles([role])[0] ?? role;
	return (
		ROLE_OPTIONS.find((option) => option.value === normalized) ?? {
			value: normalized,
			label: humanizeRole(normalized),
			description: normalized,
			variant: 'gray'
		}
	);
}

export function getRoleLabel(role: string): string {
	return getRoleOption(role).label;
}

export function getRoleDescription(role: string): string {
	return getRoleOption(role).description;
}

export function getRoleBadgeVariant(role: string) {
	return getRoleOption(role).variant;
}

export function getAllRoleGroups(customGroups: RoleGroup[] | undefined | null): RoleGroup[] {
	return [...BUILTIN_ROLE_GROUPS, ...normalizeRoleGroups(customGroups)];
}

export function normalizeRoleGroups(groups: RoleGroup[] | undefined | null): RoleGroup[] {
	return (groups ?? [])
		.map((group) => ({
			id: group.id?.trim() || createRoleGroupId(group.name),
			name: group.name?.trim() || 'Untitled group',
			description: group.description?.trim() || undefined,
			roles: normalizeRoles(group.roles),
			builtIn: false
		}))
		.filter((group) => group.roles.length > 0);
}

export function createRoleGroupId(name: string): string {
	const base = name
		.trim()
		.toLowerCase()
		.replace(/[^a-z0-9]+/g, '-')
		.replace(/^-+|-+$/g, '');

	return base || `group-${Date.now().toString(36)}`;
}

export function ensureUniqueRoleGroupId(baseId: string, existingIds: string[]): string {
	const existingIdSet = new Set(existingIds);
	if (!existingIdSet.has(baseId)) return baseId;

	let counter = 2;
	while (existingIdSet.has(`${baseId}-${counter}`)) {
		counter++;
	}

	return `${baseId}-${counter}`;
}

function humanizeRole(role: string): string {
	if (!role) {
		return 'Unknown Role';
	}

	return role
		.split('-')
		.filter(Boolean)
		.map((part) => part.charAt(0).toUpperCase() + part.slice(1))
		.join(' ');
}
