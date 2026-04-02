package models

type AuthorizationRole struct {
	BaseModel
	RoleID      string      `json:"roleId" gorm:"column:role_id;type:text;not null;uniqueIndex"`
	Name        string      `json:"name" gorm:"column:name;type:text;not null"`
	Description *string     `json:"description,omitempty" gorm:"column:description;type:text"`
	Permissions StringSlice `json:"permissions" gorm:"column:permissions;type:text;not null"`
}

func (AuthorizationRole) TableName() string {
	return "authorization_roles"
}

type AuthorizationRoleGroup struct {
	BaseModel
	GroupID     string      `json:"groupId" gorm:"column:group_id;type:text;not null;uniqueIndex"`
	Name        string      `json:"name" gorm:"column:name;type:text;not null"`
	Description *string     `json:"description,omitempty" gorm:"column:description;type:text"`
	Roles       StringSlice `json:"roles" gorm:"column:roles;type:text;not null"`
}

func (AuthorizationRoleGroup) TableName() string {
	return "authorization_role_groups"
}
