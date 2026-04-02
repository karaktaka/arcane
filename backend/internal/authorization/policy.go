package authorization

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/getarcaneapp/arcane/backend/internal/models"
)

const (
	DefaultRole = RoleBasicUser

	RoleReadOnly   = "read-only"
	RoleBasicUser  = "basic-user"
	RoleSuperAdmin = "super-admin"

	RoleViewer           = "viewer"
	RoleOperator         = "operator"
	RoleEnvironmentAdmin = "environment-admin"
	RoleSecurityAdmin    = "security-admin"
	RoleSystemAdmin      = "system-admin"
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

type RoleDefinition struct {
	ID          string   `json:"id"`
	Name        string   `json:"name,omitempty"`
	Description string   `json:"description,omitempty"`
	Permissions []string `json:"permissions"`
	BuiltIn     bool     `json:"builtIn,omitempty"`
	Hidden      bool     `json:"hidden,omitempty"`
}

var builtinRoles = []RoleDefinition{
	{
		ID:          RoleReadOnly,
		Name:        "Read only",
		Description: "Read-only access to dashboards, resources, and logs.",
		Permissions: []string{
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
		BuiltIn: true,
	},
	{
		ID:          RoleBasicUser,
		Name:        "Basic user",
		Description: "Operate projects, containers, images, builds, networks, volumes, and terminals.",
		Permissions: []string{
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
		BuiltIn: true,
	},
	{
		ID:          RoleSuperAdmin,
		Name:        "Super admin",
		Description: "Unrestricted access to every permission in Arcane.",
		Permissions: []string{"*"},
		BuiltIn:     true,
	},
}

var compatibilityRoles = []RoleDefinition{
	{
		ID:     RoleViewer,
		Hidden: true,
		Permissions: []string{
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
	},
	{
		ID:     RoleOperator,
		Hidden: true,
		Permissions: []string{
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
	},
	{
		ID:          RoleEnvironmentAdmin,
		Hidden:      true,
		Permissions: []string{PermissionEnvironmentsManage, PermissionSwarmManage},
	},
	{
		ID:          RoleSecurityAdmin,
		Hidden:      true,
		Permissions: []string{PermissionSecurityManage, PermissionNotificationsManage, PermissionRegistriesManage},
	},
	{
		ID:     RoleSystemAdmin,
		Hidden: true,
		Permissions: []string{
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
	},
}

var defaultRolePermissions = map[string][]string{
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
	RoleReadOnly:   builtinRoles[0].Permissions,
	RoleBasicUser:  builtinRoles[1].Permissions,
	RoleSuperAdmin: builtinRoles[2].Permissions,
}

// legacyRoleMap preserves compatibility with existing stored role values while
// Arcane transitions from binary role checks to built-in RBAC roles.
// Historical admin variants all map to super-admin, while older viewer/operator
// style roles map into the new day-one catalog.
var legacyRoleMap = map[string][]string{
	"admin":       {RoleSuperAdmin},
	"super-admin": {RoleSuperAdmin},
	"super_admin": {RoleSuperAdmin},
	"user":        {RoleBasicUser},
	"operator":    {RoleBasicUser},
	"basic-user":  {RoleBasicUser},
	"basic_user":  {RoleBasicUser},
	"viewer":      {RoleReadOnly},
	"read-only":   {RoleReadOnly},
	"read_only":   {RoleReadOnly},
	"readonly":    {RoleReadOnly},
}

func ResolveAccess(user *models.User) ResolvedAccess {
	return resolveAccess(user, append(cloneRoleDefinitions(builtinRoles), cloneRoleDefinitions(compatibilityRoles)...))
}

func ResolveAccessWithSettings(user *models.User, settings *models.Settings) ResolvedAccess {
	return resolveAccess(user, GetRoleDefinitions(settings))
}

func GetRoleDefinitions(settings *models.Settings) []RoleDefinition {
	roleDefinitions := cloneRoleDefinitions(builtinRoles)

	if settings != nil {
		roleDefinitions = append(roleDefinitions, parseCustomRoleDefinitions(settings.AuthorizationRoles.Value)...)
	}

	roleDefinitions = append(roleDefinitions, cloneRoleDefinitions(compatibilityRoles)...)
	return dedupeRoleDefinitions(roleDefinitions)
}

func BuiltinRoleDefinitions() []RoleDefinition {
	return cloneRoleDefinitions(builtinRoles)
}

func CompatibilityRoleDefinitions() []RoleDefinition {
	return cloneRoleDefinitions(compatibilityRoles)
}

func resolveAccess(user *models.User, roleDefinitions []RoleDefinition) ResolvedAccess {
	if user == nil {
		return ResolvedAccess{}
	}

	assignedRoles := normalizeRoles(user.Roles)
	effectiveRoles := resolveEffectiveRoles(assignedRoles)
	permissions := resolvePermissions(effectiveRoles, buildRolePermissionMap(roleDefinitions))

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
		appendRole(DefaultRole)
	}

	return effective
}

func resolvePermissions(effectiveRoles []string, rolePermissions map[string][]string) []string {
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
		for _, permission := range rolePermissions[role] {
			if permission == "*" {
				return []string{"*"}
			}
			appendPermission(permission)
		}
	}

	return permissions
}

func buildRolePermissionMap(roleDefinitions []RoleDefinition) map[string][]string {
	rolePermissions := make(map[string][]string, len(defaultRolePermissions)+len(roleDefinitions))

	for role, permissions := range defaultRolePermissions {
		rolePermissions[role] = slices.Clone(permissions)
	}

	for _, role := range roleDefinitions {
		rolePermissions[role.ID] = slices.Clone(role.Permissions)
	}

	return rolePermissions
}

func parseCustomRoleDefinitions(value string) []RoleDefinition {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	var decoded []RoleDefinition
	if err := json.Unmarshal([]byte(value), &decoded); err != nil {
		return nil
	}

	return normalizeRoleDefinitions(decoded)
}

func normalizeRoleDefinitions(roles []RoleDefinition) []RoleDefinition {
	normalized := make([]RoleDefinition, 0, len(roles))
	for _, role := range roles {
		id := strings.TrimSpace(strings.ToLower(role.ID))
		if id == "" {
			id = slugifyRoleName(role.Name)
		}
		if id == "" {
			continue
		}

		permissions := normalizePermissions(role.Permissions)
		if len(permissions) == 0 {
			continue
		}

		normalized = append(normalized, RoleDefinition{
			ID:          id,
			Name:        strings.TrimSpace(role.Name),
			Description: strings.TrimSpace(role.Description),
			Permissions: permissions,
			BuiltIn:     false,
		})
	}

	return dedupeRoleDefinitions(normalized)
}

func dedupeRoleDefinitions(roles []RoleDefinition) []RoleDefinition {
	deduped := make([]RoleDefinition, 0, len(roles))
	seen := make(map[string]struct{}, len(roles))

	for _, role := range roles {
		if role.ID == "" {
			continue
		}
		if _, ok := seen[role.ID]; ok {
			continue
		}
		seen[role.ID] = struct{}{}
		deduped = append(deduped, role)
	}

	return deduped
}

func cloneRoleDefinitions(roles []RoleDefinition) []RoleDefinition {
	cloned := make([]RoleDefinition, 0, len(roles))
	for _, role := range roles {
		cloned = append(cloned, RoleDefinition{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
			Permissions: slices.Clone(role.Permissions),
			BuiltIn:     role.BuiltIn,
			Hidden:      role.Hidden,
		})
	}

	return cloned
}

func normalizePermissions(permissions []string) []string {
	normalized := make([]string, 0, len(permissions))
	seen := make(map[string]struct{}, len(permissions))

	for _, permission := range permissions {
		key := strings.TrimSpace(strings.ToLower(permission))
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		normalized = append(normalized, key)
	}

	return normalized
}

func slugifyRoleName(name string) string {
	name = strings.TrimSpace(strings.ToLower(name))
	if name == "" {
		return ""
	}

	var builder strings.Builder
	lastDash := false
	for _, r := range name {
		isAlphaNumeric := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if isAlphaNumeric {
			builder.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			builder.WriteRune('-')
			lastDash = true
		}
	}

	return strings.Trim(builder.String(), "-")
}
