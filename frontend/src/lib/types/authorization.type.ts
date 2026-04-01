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

export type RoleGroup = {
	id: string;
	name: string;
	description?: string;
	roles: string[];
	builtIn?: boolean;
};
