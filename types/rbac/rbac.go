package rbac

type Role struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Permissions []string `json:"permissions"`
	BuiltIn     bool     `json:"builtIn,omitempty"`
	Hidden      bool     `json:"hidden,omitempty"`
}

type RoleGroup struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Roles       []string `json:"roles"`
	BuiltIn     bool     `json:"builtIn,omitempty"`
}

type Overview struct {
	Roles      []Role      `json:"roles"`
	RoleGroups []RoleGroup `json:"roleGroups"`
}
