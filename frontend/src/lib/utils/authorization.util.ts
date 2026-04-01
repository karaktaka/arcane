import type { User } from '$lib/types/user.type';

export const ADMIN_ACCESS_PERMISSION = 'admin.access';

export function hasPermission(user: User | null | undefined, permission: string): boolean {
	return !!user?.permissions?.includes('*') || !!user?.permissions?.includes(permission);
}

export function hasAnyPermission(user: User | null | undefined, permissions: string[]): boolean {
	return permissions.some((permission) => hasPermission(user, permission));
}

export function isAdministrator(user: User | null | undefined): boolean {
	return hasPermission(user, ADMIN_ACCESS_PERMISSION);
}
