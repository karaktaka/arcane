import type { AuthorizationRole, RoleOption } from '$lib/types/authorization.type';
import { m } from '$lib/paraglide/messages';
import { getAllRoles, getRoleOptions, normalizeRoles } from './roles.util';

export type PermissionDefinition = {
	value: string;
	label: string;
	description: string;
	category: string;
};

export type PermissionCategory = {
	id: string;
	label: string;
	description: string;
	permissions: PermissionDefinition[];
};

export function getPermissionCategories(): PermissionCategory[] {
	return [
		{
			id: 'observability',
			label: m.rbac_category_observability_label(),
			description: m.rbac_category_observability_description(),
			permissions: [
				{
					value: 'dashboard.read',
					label: m.rbac_permission_dashboard_read_label(),
					description: m.rbac_permission_dashboard_read_description(),
					category: 'observability'
				},
				{
					value: 'logs.read',
					label: m.rbac_permission_logs_read_label(),
					description: m.rbac_permission_logs_read_description(),
					category: 'observability'
				},
				{
					value: 'events.read',
					label: m.rbac_permission_events_read_label(),
					description: m.rbac_permission_events_read_description(),
					category: 'observability'
				},
				{
					value: 'diagnostics.read',
					label: m.rbac_permission_diagnostics_read_label(),
					description: m.rbac_permission_diagnostics_read_description(),
					category: 'observability'
				}
			]
		},
		{
			id: 'projects',
			label: m.rbac_category_projects_label(),
			description: m.rbac_category_projects_description(),
			permissions: [
				{
					value: 'projects.read',
					label: m.rbac_permission_projects_read_label(),
					description: m.rbac_permission_projects_read_description(),
					category: 'projects'
				},
				{
					value: 'projects.manage',
					label: m.rbac_permission_projects_manage_label(),
					description: m.rbac_permission_projects_manage_description(),
					category: 'projects'
				},
				{
					value: 'projects.deploy',
					label: m.rbac_permission_projects_deploy_label(),
					description: m.rbac_permission_projects_deploy_description(),
					category: 'projects'
				},
				{
					value: 'templates.read',
					label: m.rbac_permission_templates_read_label(),
					description: m.rbac_permission_templates_read_description(),
					category: 'projects'
				},
				{
					value: 'templates.manage',
					label: m.rbac_permission_templates_manage_label(),
					description: m.rbac_permission_templates_manage_description(),
					category: 'projects'
				},
				{
					value: 'builds.read',
					label: m.rbac_permission_builds_read_label(),
					description: m.rbac_permission_builds_read_description(),
					category: 'projects'
				},
				{
					value: 'builds.manage',
					label: m.rbac_permission_builds_manage_label(),
					description: m.rbac_permission_builds_manage_description(),
					category: 'projects'
				},
				{
					value: 'git.read',
					label: m.rbac_permission_git_read_label(),
					description: m.rbac_permission_git_read_description(),
					category: 'projects'
				},
				{
					value: 'git.manage',
					label: m.rbac_permission_git_manage_label(),
					description: m.rbac_permission_git_manage_description(),
					category: 'projects'
				},
				{
					value: 'gitops.manage',
					label: m.rbac_permission_gitops_manage_label(),
					description: m.rbac_permission_gitops_manage_description(),
					category: 'projects'
				}
			]
		},
		{
			id: 'runtime',
			label: m.rbac_category_runtime_label(),
			description: m.rbac_category_runtime_description(),
			permissions: [
				{
					value: 'containers.read',
					label: m.rbac_permission_containers_read_label(),
					description: m.rbac_permission_containers_read_description(),
					category: 'runtime'
				},
				{
					value: 'containers.manage',
					label: m.rbac_permission_containers_manage_label(),
					description: m.rbac_permission_containers_manage_description(),
					category: 'runtime'
				},
				{
					value: 'containers.exec',
					label: m.rbac_permission_containers_exec_label(),
					description: m.rbac_permission_containers_exec_description(),
					category: 'runtime'
				},
				{
					value: 'containers.terminal',
					label: m.rbac_permission_containers_terminal_label(),
					description: m.rbac_permission_containers_terminal_description(),
					category: 'runtime'
				},
				{
					value: 'images.read',
					label: m.rbac_permission_images_read_label(),
					description: m.rbac_permission_images_read_description(),
					category: 'runtime'
				},
				{
					value: 'images.manage',
					label: m.rbac_permission_images_manage_label(),
					description: m.rbac_permission_images_manage_description(),
					category: 'runtime'
				},
				{
					value: 'volumes.read',
					label: m.rbac_permission_volumes_read_label(),
					description: m.rbac_permission_volumes_read_description(),
					category: 'runtime'
				},
				{
					value: 'volumes.manage',
					label: m.rbac_permission_volumes_manage_label(),
					description: m.rbac_permission_volumes_manage_description(),
					category: 'runtime'
				},
				{
					value: 'networks.read',
					label: m.rbac_permission_networks_read_label(),
					description: m.rbac_permission_networks_read_description(),
					category: 'runtime'
				},
				{
					value: 'networks.manage',
					label: m.rbac_permission_networks_manage_label(),
					description: m.rbac_permission_networks_manage_description(),
					category: 'runtime'
				},
				{
					value: 'ports.read',
					label: m.rbac_permission_ports_read_label(),
					description: m.rbac_permission_ports_read_description(),
					category: 'runtime'
				},
				{
					value: 'ports.manage',
					label: m.rbac_permission_ports_manage_label(),
					description: m.rbac_permission_ports_manage_description(),
					category: 'runtime'
				}
			]
		},
		{
			id: 'infrastructure',
			label: m.rbac_category_infrastructure_label(),
			description: m.rbac_category_infrastructure_description(),
			permissions: [
				{
					value: 'environments.read',
					label: m.rbac_permission_environments_read_label(),
					description: m.rbac_permission_environments_read_description(),
					category: 'infrastructure'
				},
				{
					value: 'environments.manage',
					label: m.rbac_permission_environments_manage_label(),
					description: m.rbac_permission_environments_manage_description(),
					category: 'infrastructure'
				},
				{
					value: 'swarm.manage',
					label: m.rbac_permission_swarm_manage_label(),
					description: m.rbac_permission_swarm_manage_description(),
					category: 'infrastructure'
				},
				{
					value: 'registries.manage',
					label: m.rbac_permission_registries_manage_label(),
					description: m.rbac_permission_registries_manage_description(),
					category: 'infrastructure'
				}
			]
		},
		{
			id: 'security',
			label: m.rbac_category_security_label(),
			description: m.rbac_category_security_description(),
			permissions: [
				{
					value: 'admin.access',
					label: m.rbac_permission_admin_access_label(),
					description: m.rbac_permission_admin_access_description(),
					category: 'security'
				},
				{
					value: 'users.manage',
					label: m.rbac_permission_users_manage_label(),
					description: m.rbac_permission_users_manage_description(),
					category: 'security'
				},
				{
					value: 'authentication.manage',
					label: m.rbac_permission_authentication_manage_label(),
					description: m.rbac_permission_authentication_manage_description(),
					category: 'security'
				},
				{
					value: 'settings.manage',
					label: m.rbac_permission_settings_manage_label(),
					description: m.rbac_permission_settings_manage_description(),
					category: 'security'
				},
				{
					value: 'api-keys.manage',
					label: m.rbac_permission_api_keys_manage_label(),
					description: m.rbac_permission_api_keys_manage_description(),
					category: 'security'
				},
				{
					value: 'notifications.manage',
					label: m.rbac_permission_notifications_manage_label(),
					description: m.rbac_permission_notifications_manage_description(),
					category: 'security'
				},
				{
					value: 'updater.manage',
					label: m.rbac_permission_updater_manage_label(),
					description: m.rbac_permission_updater_manage_description(),
					category: 'security'
				},
				{
					value: 'system.manage',
					label: m.rbac_permission_system_manage_label(),
					description: m.rbac_permission_system_manage_description(),
					category: 'security'
				},
				{
					value: 'security.manage',
					label: m.rbac_permission_security_manage_label(),
					description: m.rbac_permission_security_manage_description(),
					category: 'security'
				},
				{
					value: 'authorization.manage',
					label: m.rbac_permission_authorization_manage_label(),
					description: m.rbac_permission_authorization_manage_description(),
					category: 'security'
				},
				{
					value: 'elevations.activate',
					label: m.rbac_permission_elevations_activate_label(),
					description: m.rbac_permission_elevations_activate_description(),
					category: 'security'
				},
				{
					value: 'elevations.approve',
					label: m.rbac_permission_elevations_approve_label(),
					description: m.rbac_permission_elevations_approve_description(),
					category: 'security'
				}
			]
		}
	];
}

export function getAllPermissions(): PermissionDefinition[] {
	return getPermissionCategories().flatMap((group) => group.permissions);
}

function getPermissionMap() {
	return new Map(getAllPermissions().map((permission) => [permission.value, permission]));
}

function getRoleMap(customRoles: AuthorizationRole[] | undefined | null = []) {
	return new Map(getAllRoles(customRoles).map((role) => [role.id, role]));
}

export function getPermissionDefinition(permission: string): PermissionDefinition {
	return (
		getPermissionMap().get(permission) ?? {
			value: permission,
			label: permission,
			description: permission,
			category: 'custom'
		}
	);
}

export function getRolePermissions(role: string, customRoles: AuthorizationRole[] | undefined | null = []): string[] {
	const normalizedRole = normalizeRoles([role])[0] ?? role;
	const permissions = getRoleMap(customRoles).get(normalizedRole)?.permissions ?? [];
	if (permissions.includes('*')) {
		return getAllPermissions().map((permission) => permission.value);
	}
	return permissions;
}

export function roleHasPermission(
	role: string,
	permission: string,
	customRoles: AuthorizationRole[] | undefined | null = []
): boolean {
	const permissions = getRolePermissions(role, customRoles);
	return permissions.includes(permission);
}

export function getRolesForPermission(
	permission: string,
	customRoles: AuthorizationRole[] | undefined | null = []
): RoleOption[] {
	return getRoleOptions(customRoles).filter((role) => roleHasPermission(role.value, permission, customRoles));
}

export function getPermissionsForRoles(
	roles: string[] | undefined | null,
	customRoles: AuthorizationRole[] | undefined | null = []
): string[] {
	const resolved = new Set<string>();

	for (const role of normalizeRoles(roles)) {
		for (const permission of getRolePermissions(role, customRoles)) {
			resolved.add(permission);
		}
	}

	return getAllPermissions()
		.map((permission) => permission.value)
		.filter((permission) => resolved.has(permission));
}

export function getPermissionCountForRoles(
	roles: string[] | undefined | null,
	customRoles: AuthorizationRole[] | undefined | null = []
): number {
	return getPermissionsForRoles(roles, customRoles).length;
}

export function getRolePermissionCount(role: string, customRoles: AuthorizationRole[] | undefined | null = []): number {
	return getRolePermissions(role, customRoles).length;
}

export function getPermissionCategoriesForRoles(
	roles: string[] | undefined | null,
	customRoles: AuthorizationRole[] | undefined | null = []
) {
	const resolved = new Set(getPermissionsForRoles(roles, customRoles));

	return getPermissionCategories()
		.map((category) => ({
			...category,
			permissions: category.permissions.filter((permission) => resolved.has(permission.value))
		}))
		.filter((category) => category.permissions.length > 0);
}
