import type { Locale } from '$lib/paraglide/runtime';

export type User = {
	id: string;
	username: string;
	passwordHash?: string;
	displayName?: string;
	email?: string;
	roles: string[];
	effectiveRoles?: string[];
	permissions?: string[];
	scopes?: string[];
	eligibleRoles?: string[];
	activeElevations?: string[];
	canRequestElevation?: boolean;
	canDelete?: boolean;
	createdAt: string;
	lastLogin?: string;
	updatedAt?: string;
	oidcSubjectId?: string;
	locale?: Locale;
	requiresPasswordChange?: boolean;
};

export type CreateUser = Omit<
	User,
	// Omit computed RBAC fields and server-managed identifiers from create payloads.
	| 'id'
	| 'createdAt'
	| 'updatedAt'
	| 'lastLogin'
	| 'oidcSubjectId'
	| 'passwordHash'
	| 'requiresPasswordChange'
	| 'roles'
	| 'effectiveRoles'
	| 'permissions'
	| 'scopes'
	| 'eligibleRoles'
	| 'activeElevations'
	| 'canRequestElevation'
> & {
	password: string;
	roles?: string[];
};
