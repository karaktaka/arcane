export type RoleBadgeVariant =
	| 'red'
	| 'purple'
	| 'green'
	| 'blue'
	| 'gray'
	| 'amber'
	| 'pink'
	| 'indigo'
	| 'cyan'
	| 'lime'
	| 'emerald'
	| 'teal'
	| 'sky'
	| 'violet'
	| 'fuchsia'
	| 'rose'
	| 'orange';

export type RoleOption = {
	value: string;
	label: string;
	description: string;
	variant: RoleBadgeVariant;
};

export type AuthorizationRole = {
	id: string;
	name: string;
	description?: string;
	permissions: string[];
	builtIn?: boolean;
	hidden?: boolean;
};

export type RoleGroup = {
	id: string;
	name: string;
	description?: string;
	roles: string[];
	builtIn?: boolean;
};
