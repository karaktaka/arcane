package authorization

import (
	"slices"
	"strings"

	"github.com/getarcaneapp/arcane/backend/internal/models"
)

const (
	DefaultRole          = RoleOperator
	RoleViewer           = "viewer"
	RoleOperator         = "operator"
	RoleEnvironmentAdmin = "environment-admin"
	RoleSecurityAdmin    = "security-admin"
	RoleSystemAdmin      = "system-admin"
	RoleSuperAdmin       = "super-admin"
)

const (
	PermissionAdminAccess          = "admin.access"
	PermissionDashboardRead        = "dashboard.read"
	PermissionEnvironmentsRead     = "environments.read"
	PermissionEnvironmentsManage   = "environments.manage"
	PermissionProjectsRead         = "projects.read"
	PermissionProjectsManage       = "projects.manage"
	PermissionContainersRead       = "containers.read"
	PermissionContainersManage     = "containers.manage"
	PermissionImagesRead           = "images.read"
	PermissionImagesManage         = "images.manage"
	PermissionVolumesRead          = "volumes.read"
	PermissionVolumesManage        = "volumes.manage"
	PermissionNetworksRead         = "networks.read"
	PermissionNetworksManage       = "networks.manage"
	PermissionPortsRead            = "ports.read"
	PermissionPortsManage          = "ports.manage"
	PermissionBuildsRead           = "builds.read"
	PermissionBuildsManage         = "builds.manage"
	PermissionTemplatesRead        = "templates.read"
	PermissionTemplatesManage      = "templates.manage"
	PermissionGitRead              = "git.read"
	PermissionGitManage            = "git.manage"
	PermissionGitOpsManage         = "gitops.manage"
	PermissionLogsRead             = "logs.read"
	PermissionExecContainers       = "containers.exec"
	PermissionTerminalContainers   = "containers.terminal"
	PermissionDeployProjects       = "projects.deploy"
	PermissionUsersManage          = "users.manage"
	PermissionAuthenticationManage = "authentication.manage"
	PermissionSettingsManage       = "settings.manage"
	PermissionAPIKeysManage        = "api-keys.manage"
	PermissionEventsRead           = "events.read"
	PermissionNotificationsManage  = "notifications.manage"
	PermissionRegistriesManage     = "registries.manage"
	PermissionUpdaterManage        = "updater.manage"
	PermissionDiagnosticsRead      = "diagnostics.read"
	PermissionSystemManage         = "system.manage"
	PermissionSecurityManage       = "security.manage"
	PermissionSwarmManage          = "swarm.manage"
	PermissionElevationsActivate   = "elevations.activate"
	PermissionElevationsApprove    = "elevations.approve"
	PermissionAuthorizationManage  = "authorization.manage"
)

type ResolvedAccess struct {
	AssignedRoles       []string
	EffectiveRoles      []string
	Permissions         []string
	Scopes              []string
	EligibleRoles       []string
	ActiveElevations    []string
	CanRequestElevation bool
}

var rolePermissions = map[string][]string{
	RoleViewer: {
		PermissionDashboardRead,
		PermissionEnvironmentsRead,
		PermissionProjectsRead,
		PermissionContainersRead,
		PermissionImagesRead,
		PermissionVolumesRead,
		PermissionNetworksRead,
		PermissionPortsRead,
		PermissionBuildsRead,
		PermissionTemplatesRead,
		PermissionGitRead,
		PermissionLogsRead,
	},
	RoleOperator: {
		PermissionDashboardRead,
		PermissionEnvironmentsRead,
		PermissionProjectsRead,
		PermissionProjectsManage,
		PermissionDeployProjects,
		PermissionContainersRead,
		PermissionContainersManage,
		PermissionExecContainers,
		PermissionTerminalContainers,
		PermissionImagesRead,
		PermissionImagesManage,
		PermissionVolumesRead,
		PermissionVolumesManage,
		PermissionNetworksRead,
		PermissionNetworksManage,
		PermissionPortsRead,
		PermissionPortsManage,
		PermissionBuildsRead,
		PermissionBuildsManage,
		PermissionTemplatesRead,
		PermissionTemplatesManage,
		PermissionGitRead,
		PermissionGitManage,
		PermissionGitOpsManage,
		PermissionLogsRead,
	},
	RoleEnvironmentAdmin: {
		PermissionEnvironmentsManage,
		PermissionSwarmManage,
	},
	RoleSecurityAdmin: {
		PermissionSecurityManage,
		PermissionNotificationsManage,
		PermissionRegistriesManage,
	},
	RoleSystemAdmin: {
		PermissionAdminAccess,
		PermissionUsersManage,
		PermissionAuthenticationManage,
		PermissionSettingsManage,
		PermissionAPIKeysManage,
		PermissionEventsRead,
		PermissionNotificationsManage,
		PermissionRegistriesManage,
		PermissionUpdaterManage,
		PermissionDiagnosticsRead,
		PermissionSystemManage,
		PermissionSecurityManage,
		PermissionSwarmManage,
		PermissionAuthorizationManage,
	},
	RoleSuperAdmin: {"*"},
}

// legacyRoleMap preserves compatibility with existing stored role values while
// Arcane transitions from binary role checks to built-in RBAC roles.
// Historical admin variants all map to super-admin, while the old "user" role
// maps to the day-one operator baseline used by the new UI and policies.
var legacyRoleMap = map[string][]string{
	"admin":       {RoleSuperAdmin},
	"super-admin": {RoleSuperAdmin},
	"super_admin": {RoleSuperAdmin},
	"user":        {RoleOperator},
}

func ResolveAccess(user *models.User) ResolvedAccess {
	if user == nil {
		return ResolvedAccess{}
	}

	assignedRoles := normalizeRoles(user.Roles)
	effectiveRoles := resolveEffectiveRoles(assignedRoles)
	permissions := resolvePermissions(effectiveRoles)

	scopes := []string{"global"}
	if user.ID == "agent" {
		scopes = append(scopes, "system:agent")
	}

	return ResolvedAccess{
		AssignedRoles:       assignedRoles,
		EffectiveRoles:      effectiveRoles,
		Permissions:         permissions,
		Scopes:              scopes,
		EligibleRoles:       []string{},
		ActiveElevations:    []string{},
		CanRequestElevation: false,
	}
}

func HasPermission(permissions []string, permission string) bool {
	return slices.Contains(permissions, "*") || slices.Contains(permissions, permission)
}

func HasAnyPermission(permissions []string, required ...string) bool {
	for _, permission := range required {
		if HasPermission(permissions, permission) {
			return true
		}
	}
	return false
}

func normalizeRoles(roles []string) []string {
	if len(roles) == 0 {
		return []string{DefaultRole}
	}

	normalized := make([]string, 0, len(roles))
	seen := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		key := strings.TrimSpace(strings.ToLower(role))
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		normalized = append(normalized, key)
	}

	if len(normalized) == 0 {
		return []string{DefaultRole}
	}

	return normalized
}

func resolveEffectiveRoles(assignedRoles []string) []string {
	effective := make([]string, 0, len(assignedRoles)+2)
	seen := make(map[string]struct{}, len(assignedRoles)+2)

	appendRole := func(role string) {
		if _, ok := seen[role]; ok {
			return
		}
		seen[role] = struct{}{}
		effective = append(effective, role)
	}

	for _, role := range assignedRoles {
		if mapped, ok := legacyRoleMap[role]; ok {
			for _, value := range mapped {
				appendRole(value)
			}
			continue
		}
		appendRole(role)
	}

	if len(effective) == 0 {
		appendRole(RoleOperator)
	}

	return effective
}

func resolvePermissions(effectiveRoles []string) []string {
	permissions := make([]string, 0, 32)
	seen := make(map[string]struct{}, 32)

	appendPermission := func(permission string) {
		if _, ok := seen[permission]; ok {
			return
		}
		seen[permission] = struct{}{}
		permissions = append(permissions, permission)
	}

	for _, role := range effectiveRoles {
		if role == RoleSuperAdmin {
			return []string{"*"}
		}
		for _, permission := range rolePermissions[role] {
			appendPermission(permission)
		}
	}

	return permissions
}
