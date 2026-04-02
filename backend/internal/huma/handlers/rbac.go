package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"

	"github.com/getarcaneapp/arcane/backend/internal/models"
	"github.com/getarcaneapp/arcane/backend/internal/services"
	"github.com/getarcaneapp/arcane/types/base"
	rbactypes "github.com/getarcaneapp/arcane/types/rbac"
)

type RBACHandler struct {
	authorizationService *services.AuthorizationService
}

type GetRBACOverviewOutput struct {
	Body base.ApiResponse[rbactypes.Overview]
}

type CreateRoleInput struct {
	Body rbactypes.Role
}

type CreateRoleOutput struct {
	Body base.ApiResponse[rbactypes.Role]
}

type UpdateRoleInput struct {
	RoleID string         `path:"roleId" doc:"Role ID"`
	Body   rbactypes.Role `doc:"Role payload"`
}

type UpdateRoleOutput struct {
	Body base.ApiResponse[rbactypes.Role]
}

type DeleteRoleInput struct {
	RoleID string `path:"roleId" doc:"Role ID"`
}

type DeleteRoleOutput struct {
	Body base.ApiResponse[base.MessageResponse]
}

type CreateRoleGroupInput struct {
	Body rbactypes.RoleGroup
}

type CreateRoleGroupOutput struct {
	Body base.ApiResponse[rbactypes.RoleGroup]
}

type UpdateRoleGroupInput struct {
	GroupID string              `path:"groupId" doc:"Bundle ID"`
	Body    rbactypes.RoleGroup `doc:"Bundle payload"`
}

type UpdateRoleGroupOutput struct {
	Body base.ApiResponse[rbactypes.RoleGroup]
}

type DeleteRoleGroupInput struct {
	GroupID string `path:"groupId" doc:"Bundle ID"`
}

type DeleteRoleGroupOutput struct {
	Body base.ApiResponse[base.MessageResponse]
}

func RegisterRBAC(api huma.API, authorizationService *services.AuthorizationService) {
	h := &RBACHandler{authorizationService: authorizationService}

	security := []map[string][]string{
		{"BearerAuth": {}},
		{"ApiKeyAuth": {}},
	}

	huma.Register(api, huma.Operation{
		OperationID: "getRBACOverview",
		Method:      http.MethodGet,
		Path:        "/rbac",
		Summary:     "Get RBAC overview",
		Description: "Get custom RBAC roles and bundles",
		Tags:        []string{"RBAC"},
		Security:    security,
	}, h.GetOverview)

	huma.Register(api, huma.Operation{
		OperationID: "createRBACRole",
		Method:      http.MethodPost,
		Path:        "/rbac/roles",
		Summary:     "Create RBAC role",
		Description: "Create a custom RBAC role",
		Tags:        []string{"RBAC"},
		Security:    security,
	}, h.CreateRole)

	huma.Register(api, huma.Operation{
		OperationID: "updateRBACRole",
		Method:      http.MethodPut,
		Path:        "/rbac/roles/{roleId}",
		Summary:     "Update RBAC role",
		Description: "Update a custom RBAC role",
		Tags:        []string{"RBAC"},
		Security:    security,
	}, h.UpdateRole)

	huma.Register(api, huma.Operation{
		OperationID: "deleteRBACRole",
		Method:      http.MethodDelete,
		Path:        "/rbac/roles/{roleId}",
		Summary:     "Delete RBAC role",
		Description: "Delete a custom RBAC role",
		Tags:        []string{"RBAC"},
		Security:    security,
	}, h.DeleteRole)

	huma.Register(api, huma.Operation{
		OperationID: "createRBACBundle",
		Method:      http.MethodPost,
		Path:        "/rbac/bundles",
		Summary:     "Create RBAC bundle",
		Description: "Create a custom RBAC bundle",
		Tags:        []string{"RBAC"},
		Security:    security,
	}, h.CreateRoleGroup)

	huma.Register(api, huma.Operation{
		OperationID: "updateRBACBundle",
		Method:      http.MethodPut,
		Path:        "/rbac/bundles/{groupId}",
		Summary:     "Update RBAC bundle",
		Description: "Update a custom RBAC bundle",
		Tags:        []string{"RBAC"},
		Security:    security,
	}, h.UpdateRoleGroup)

	huma.Register(api, huma.Operation{
		OperationID: "deleteRBACBundle",
		Method:      http.MethodDelete,
		Path:        "/rbac/bundles/{groupId}",
		Summary:     "Delete RBAC bundle",
		Description: "Delete a custom RBAC bundle",
		Tags:        []string{"RBAC"},
		Security:    security,
	}, h.DeleteRoleGroup)
}

func (h *RBACHandler) GetOverview(ctx context.Context, _ *struct{}) (*GetRBACOverviewOutput, error) {
	if h.authorizationService == nil {
		return nil, huma.Error500InternalServerError("service not available")
	}
	if err := checkAdmin(ctx); err != nil {
		return nil, err
	}

	roles, err := h.authorizationService.ListRoles(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError(err.Error())
	}
	groups, err := h.authorizationService.ListRoleGroups(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError(err.Error())
	}

	return &GetRBACOverviewOutput{
		Body: base.ApiResponse[rbactypes.Overview]{
			Success: true,
			Data: rbactypes.Overview{
				Roles:      mapRoles(roles),
				RoleGroups: mapRoleGroups(groups),
			},
		},
	}, nil
}

func (h *RBACHandler) CreateRole(ctx context.Context, input *CreateRoleInput) (*CreateRoleOutput, error) {
	if h.authorizationService == nil {
		return nil, huma.Error500InternalServerError("service not available")
	}
	if err := checkAdmin(ctx); err != nil {
		return nil, err
	}

	created, err := h.authorizationService.CreateRole(ctx, input.Body.ID, input.Body.Name, optionalDescription(input.Body.Description), input.Body.Permissions)
	if err != nil {
		return nil, huma.Error400BadRequest(err.Error())
	}

	return &CreateRoleOutput{Body: base.ApiResponse[rbactypes.Role]{Success: true, Data: mapRole(*created)}}, nil
}

func (h *RBACHandler) UpdateRole(ctx context.Context, input *UpdateRoleInput) (*UpdateRoleOutput, error) {
	if h.authorizationService == nil {
		return nil, huma.Error500InternalServerError("service not available")
	}
	if err := checkAdmin(ctx); err != nil {
		return nil, err
	}

	updated, err := h.authorizationService.UpdateRole(ctx, input.RoleID, input.Body.Name, optionalDescription(input.Body.Description), input.Body.Permissions)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("role not found")
		}
		return nil, huma.Error400BadRequest(err.Error())
	}

	return &UpdateRoleOutput{Body: base.ApiResponse[rbactypes.Role]{Success: true, Data: mapRole(*updated)}}, nil
}

func (h *RBACHandler) DeleteRole(ctx context.Context, input *DeleteRoleInput) (*DeleteRoleOutput, error) {
	if h.authorizationService == nil {
		return nil, huma.Error500InternalServerError("service not available")
	}
	if err := checkAdmin(ctx); err != nil {
		return nil, err
	}

	if err := h.authorizationService.DeleteRole(ctx, input.RoleID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("role not found")
		}
		return nil, huma.Error500InternalServerError(err.Error())
	}

	return &DeleteRoleOutput{Body: base.ApiResponse[base.MessageResponse]{Success: true, Data: base.MessageResponse{Message: "Role deleted"}}}, nil
}

func (h *RBACHandler) CreateRoleGroup(ctx context.Context, input *CreateRoleGroupInput) (*CreateRoleGroupOutput, error) {
	if h.authorizationService == nil {
		return nil, huma.Error500InternalServerError("service not available")
	}
	if err := checkAdmin(ctx); err != nil {
		return nil, err
	}

	created, err := h.authorizationService.CreateRoleGroup(ctx, input.Body.ID, input.Body.Name, optionalDescription(input.Body.Description), input.Body.Roles)
	if err != nil {
		return nil, huma.Error400BadRequest(err.Error())
	}

	return &CreateRoleGroupOutput{Body: base.ApiResponse[rbactypes.RoleGroup]{Success: true, Data: mapRoleGroup(*created)}}, nil
}

func (h *RBACHandler) UpdateRoleGroup(ctx context.Context, input *UpdateRoleGroupInput) (*UpdateRoleGroupOutput, error) {
	if h.authorizationService == nil {
		return nil, huma.Error500InternalServerError("service not available")
	}
	if err := checkAdmin(ctx); err != nil {
		return nil, err
	}

	updated, err := h.authorizationService.UpdateRoleGroup(ctx, input.GroupID, input.Body.Name, optionalDescription(input.Body.Description), input.Body.Roles)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("bundle not found")
		}
		return nil, huma.Error400BadRequest(err.Error())
	}

	return &UpdateRoleGroupOutput{Body: base.ApiResponse[rbactypes.RoleGroup]{Success: true, Data: mapRoleGroup(*updated)}}, nil
}

func (h *RBACHandler) DeleteRoleGroup(ctx context.Context, input *DeleteRoleGroupInput) (*DeleteRoleGroupOutput, error) {
	if h.authorizationService == nil {
		return nil, huma.Error500InternalServerError("service not available")
	}
	if err := checkAdmin(ctx); err != nil {
		return nil, err
	}

	if err := h.authorizationService.DeleteRoleGroup(ctx, input.GroupID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("bundle not found")
		}
		return nil, huma.Error500InternalServerError(err.Error())
	}

	return &DeleteRoleGroupOutput{Body: base.ApiResponse[base.MessageResponse]{Success: true, Data: base.MessageResponse{Message: "Bundle deleted"}}}, nil
}

func mapRoles(roles []models.AuthorizationRole) []rbactypes.Role {
	result := make([]rbactypes.Role, 0, len(roles))
	for _, role := range roles {
		result = append(result, mapRole(role))
	}
	return result
}

func mapRoleGroups(groups []models.AuthorizationRoleGroup) []rbactypes.RoleGroup {
	result := make([]rbactypes.RoleGroup, 0, len(groups))
	for _, group := range groups {
		result = append(result, mapRoleGroup(group))
	}
	return result
}

func mapRole(role models.AuthorizationRole) rbactypes.Role {
	return rbactypes.Role{
		ID:          role.RoleID,
		Name:        role.Name,
		Description: derefOptional(role.Description),
		Permissions: append([]string{}, role.Permissions...),
	}
}

func mapRoleGroup(group models.AuthorizationRoleGroup) rbactypes.RoleGroup {
	return rbactypes.RoleGroup{
		ID:          group.GroupID,
		Name:        group.Name,
		Description: derefOptional(group.Description),
		Roles:       append([]string{}, group.Roles...),
	}
}

func derefOptional(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func optionalDescription(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
