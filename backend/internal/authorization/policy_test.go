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

func TestResolveAccess_LegacyUserGetsBasicUserPermissions(t *testing.T) {
	user := &models.User{
		BaseModel: models.BaseModel{ID: "u-2"},
		Roles:     models.StringSlice{"user"},
	}

	access := ResolveAccess(user)

	require.Contains(t, access.EffectiveRoles, RoleBasicUser)
	require.Contains(t, access.Permissions, PermissionProjectsManage)
	require.NotContains(t, access.Permissions, PermissionAdminAccess)
	require.False(t, access.CanRequestElevation)
}

func TestResolveAccessWithSettings_CustomRolePermissions(t *testing.T) {
	user := &models.User{
		BaseModel: models.BaseModel{ID: "u-3"},
		Roles:     models.StringSlice{"auditor"},
	}

	settings := &models.Settings{
		AuthorizationRoles: models.SettingVariable{
			Value: `[{"id":"auditor","name":"Auditor","permissions":["dashboard.read","logs.read"]}]`,
		},
	}

	access := ResolveAccessWithSettings(user, settings)

	require.Contains(t, access.EffectiveRoles, "auditor")
	require.Equal(t, []string{PermissionDashboardRead, PermissionLogsRead}, access.Permissions)
}

func TestHasPermission_Wildcard(t *testing.T) {
	require.True(t, HasPermission([]string{"*"}, PermissionAdminAccess))
	require.True(t, HasAnyPermission([]string{PermissionProjectsRead}, PermissionAdminAccess, PermissionProjectsRead))
}
