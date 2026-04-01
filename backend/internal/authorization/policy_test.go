package authorization

import (
	"testing"

	"github.com/getarcaneapp/arcane/backend/internal/models"
	"github.com/stretchr/testify/require"
)

func TestResolveAccess_LegacyAdminGetsSuperAdminPermissions(t *testing.T) {
	user := &models.User{
		BaseModel: models.BaseModel{ID: "u-1"},
		Roles:     models.StringSlice{"admin"},
	}

	access := ResolveAccess(user)

	require.Contains(t, access.EffectiveRoles, RoleSuperAdmin)
	require.Equal(t, []string{"*"}, access.Permissions)
	require.Contains(t, access.Scopes, "global")
}

func TestResolveAccess_LegacyUserGetsOperatorPermissions(t *testing.T) {
	user := &models.User{
		BaseModel: models.BaseModel{ID: "u-2"},
		Roles:     models.StringSlice{"user"},
	}

	access := ResolveAccess(user)

	require.Contains(t, access.EffectiveRoles, RoleOperator)
	require.Contains(t, access.Permissions, PermissionProjectsManage)
	require.NotContains(t, access.Permissions, PermissionAdminAccess)
	require.False(t, access.CanRequestElevation)
}

func TestHasPermission_Wildcard(t *testing.T) {
	require.True(t, HasPermission([]string{"*"}, PermissionAdminAccess))
	require.True(t, HasAnyPermission([]string{PermissionProjectsRead}, PermissionAdminAccess, PermissionProjectsRead))
}
