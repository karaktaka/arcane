import type { AuthorizationRole, RoleGroup } from './authorization.type';

export type RBACOverview = {
	roles: AuthorizationRole[];
	roleGroups: RoleGroup[];
};
