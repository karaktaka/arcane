package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"github.com/getarcaneapp/arcane/backend/internal/database"
	"github.com/getarcaneapp/arcane/backend/internal/models"
)

type AuthorizationService struct {
	db              *database.DB
	settingsService *SettingsService
}

func NewAuthorizationService(db *database.DB, settingsService *SettingsService) *AuthorizationService {
	return &AuthorizationService{
		db:              db,
		settingsService: settingsService,
	}
}

func (s *AuthorizationService) ListRoles(ctx context.Context) ([]models.AuthorizationRole, error) {
	var roles []models.AuthorizationRole
	if err := s.db.WithContext(ctx).Order("created_at asc, role_id asc").Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("list authorization roles: %w", err)
	}
	return roles, nil
}

func (s *AuthorizationService) ListRoleGroups(ctx context.Context) ([]models.AuthorizationRoleGroup, error) {
	var groups []models.AuthorizationRoleGroup
	if err := s.db.WithContext(ctx).Order("created_at asc, group_id asc").Find(&groups).Error; err != nil {
		return nil, fmt.Errorf("list authorization role groups: %w", err)
	}
	return groups, nil
}

func (s *AuthorizationService) CreateRole(ctx context.Context, roleID, name string, description *string, permissions []string) (*models.AuthorizationRole, error) {
	record := &models.AuthorizationRole{
		RoleID:      strings.TrimSpace(roleID),
		Name:        strings.TrimSpace(name),
		Description: normalizeOptionalString(description),
		Permissions: models.StringSlice(normalizeStringSlice(permissions)),
	}
	if err := s.validateRoleRecord(record); err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Create(record).Error; err != nil {
		return nil, fmt.Errorf("create authorization role: %w", err)
	}
	if err := s.refreshSettingsCache(ctx); err != nil {
		return nil, err
	}
	return record, nil
}

func (s *AuthorizationService) UpdateRole(ctx context.Context, roleID, name string, description *string, permissions []string) (*models.AuthorizationRole, error) {
	roleID = strings.TrimSpace(roleID)
	var record models.AuthorizationRole
	if err := s.db.WithContext(ctx).Where("role_id = ?", roleID).First(&record).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, fmt.Errorf("find authorization role: %w", err)
	}

	record.Name = strings.TrimSpace(name)
	record.Description = normalizeOptionalString(description)
	record.Permissions = models.StringSlice(normalizeStringSlice(permissions))
	if err := s.validateRoleRecord(&record); err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Save(&record).Error; err != nil {
		return nil, fmt.Errorf("update authorization role: %w", err)
	}
	if err := s.refreshSettingsCache(ctx); err != nil {
		return nil, err
	}
	return &record, nil
}

func (s *AuthorizationService) DeleteRole(ctx context.Context, roleID string) error {
	result := s.db.WithContext(ctx).Where("role_id = ?", strings.TrimSpace(roleID)).Delete(&models.AuthorizationRole{})
	if result.Error != nil {
		return fmt.Errorf("delete authorization role: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	if err := s.refreshSettingsCache(ctx); err != nil {
		return err
	}
	return nil
}

func (s *AuthorizationService) CreateRoleGroup(ctx context.Context, groupID, name string, description *string, roles []string) (*models.AuthorizationRoleGroup, error) {
	record := &models.AuthorizationRoleGroup{
		GroupID:     strings.TrimSpace(groupID),
		Name:        strings.TrimSpace(name),
		Description: normalizeOptionalString(description),
		Roles:       models.StringSlice(normalizeStringSlice(roles)),
	}
	if err := s.validateRoleGroupRecord(record); err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Create(record).Error; err != nil {
		return nil, fmt.Errorf("create authorization role group: %w", err)
	}
	if err := s.refreshSettingsCache(ctx); err != nil {
		return nil, err
	}
	return record, nil
}

func (s *AuthorizationService) UpdateRoleGroup(ctx context.Context, groupID, name string, description *string, roles []string) (*models.AuthorizationRoleGroup, error) {
	groupID = strings.TrimSpace(groupID)
	var record models.AuthorizationRoleGroup
	if err := s.db.WithContext(ctx).Where("group_id = ?", groupID).First(&record).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, fmt.Errorf("find authorization role group: %w", err)
	}

	record.Name = strings.TrimSpace(name)
	record.Description = normalizeOptionalString(description)
	record.Roles = models.StringSlice(normalizeStringSlice(roles))
	if err := s.validateRoleGroupRecord(&record); err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Save(&record).Error; err != nil {
		return nil, fmt.Errorf("update authorization role group: %w", err)
	}
	if err := s.refreshSettingsCache(ctx); err != nil {
		return nil, err
	}
	return &record, nil
}

func (s *AuthorizationService) DeleteRoleGroup(ctx context.Context, groupID string) error {
	result := s.db.WithContext(ctx).Where("group_id = ?", strings.TrimSpace(groupID)).Delete(&models.AuthorizationRoleGroup{})
	if result.Error != nil {
		return fmt.Errorf("delete authorization role group: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	if err := s.refreshSettingsCache(ctx); err != nil {
		return err
	}
	return nil
}

func (s *AuthorizationService) validateRoleRecord(role *models.AuthorizationRole) error {
	if role.RoleID == "" {
		return fmt.Errorf("role id is required")
	}
	if role.Name == "" {
		return fmt.Errorf("role name is required")
	}
	if len(role.Permissions) == 0 {
		return fmt.Errorf("at least one permission is required")
	}
	return nil
}

func (s *AuthorizationService) validateRoleGroupRecord(group *models.AuthorizationRoleGroup) error {
	if group.GroupID == "" {
		return fmt.Errorf("bundle id is required")
	}
	if group.Name == "" {
		return fmt.Errorf("bundle name is required")
	}
	if len(group.Roles) == 0 {
		return fmt.Errorf("at least one role is required")
	}
	return nil
}

func (s *AuthorizationService) refreshSettingsCache(ctx context.Context) error {
	if s.settingsService == nil {
		return nil
	}
	if err := s.settingsService.LoadDatabaseSettings(ctx); err != nil {
		return fmt.Errorf("refresh settings cache after authorization update: %w", err)
	}
	return nil
}

func normalizeOptionalString(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func normalizeStringSlice(values []string) []string {
	normalized := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		normalized = append(normalized, trimmed)
	}
	return normalized
}
