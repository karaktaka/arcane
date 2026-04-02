package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"gorm.io/gorm"

	"github.com/getarcaneapp/arcane/backend/internal/database"
	"github.com/getarcaneapp/arcane/backend/internal/models"
)

const (
	authorizationRolesKey      = "authorizationRoles"
	authorizationRoleGroupsKey = "authorizationRoleGroups"
)

type authorizationRolePayload struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Permissions []string `json:"permissions"`
}

type authorizationRoleGroupPayload struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Roles       []string `json:"roles"`
}

func isAuthorizationStorageKey(key string) bool {
	return key == authorizationRolesKey || key == authorizationRoleGroupsKey
}

func (s *SettingsService) loadAuthorizationStorageInternal(ctx context.Context, db *database.DB, dest *models.Settings) error {
	rolesJSON, hasRoles, err := loadAuthorizationRolesJSONInternal(ctx, db)
	if err != nil {
		return err
	}
	if hasRoles {
		dest.AuthorizationRoles.Value = rolesJSON
	}

	roleGroupsJSON, hasGroups, err := loadAuthorizationRoleGroupsJSONInternal(ctx, db)
	if err != nil {
		return err
	}
	if hasGroups {
		dest.AuthorizationRoleGroups.Value = roleGroupsJSON
	}

	return nil
}

func loadAuthorizationRolesJSONInternal(ctx context.Context, db *database.DB) (string, bool, error) {
	var roles []models.AuthorizationRole
	if err := db.WithContext(ctx).Order("created_at asc, role_id asc").Find(&roles).Error; err != nil {
		if isMissingAuthorizationTableError(err) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("failed to load authorization roles: %w", err)
	}
	if len(roles) == 0 {
		return "", false, nil
	}

	payload := make([]authorizationRolePayload, 0, len(roles))
	for _, role := range roles {
		payload = append(payload, authorizationRolePayload{
			ID:          role.RoleID,
			Name:        role.Name,
			Description: strings.TrimSpace(derefOptionalString(role.Description)),
			Permissions: []string(role.Permissions),
		})
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", false, fmt.Errorf("failed to encode authorization roles: %w", err)
	}

	return string(encoded), true, nil
}

func loadAuthorizationRoleGroupsJSONInternal(ctx context.Context, db *database.DB) (string, bool, error) {
	var groups []models.AuthorizationRoleGroup
	if err := db.WithContext(ctx).Order("created_at asc, group_id asc").Find(&groups).Error; err != nil {
		if isMissingAuthorizationTableError(err) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("failed to load authorization role groups: %w", err)
	}
	if len(groups) == 0 {
		return "", false, nil
	}

	payload := make([]authorizationRoleGroupPayload, 0, len(groups))
	for _, group := range groups {
		payload = append(payload, authorizationRoleGroupPayload{
			ID:          group.GroupID,
			Name:        group.Name,
			Description: strings.TrimSpace(derefOptionalString(group.Description)),
			Roles:       []string(group.Roles),
		})
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", false, fmt.Errorf("failed to encode authorization role groups: %w", err)
	}

	return string(encoded), true, nil
}

func (s *SettingsService) persistAuthorizationSettingInternal(tx *gorm.DB, key, value string) error {
	switch key {
	case authorizationRolesKey:
		return replaceAuthorizationRolesInternal(tx, value)
	case authorizationRoleGroupsKey:
		return replaceAuthorizationRoleGroupsInternal(tx, value)
	default:
		return fmt.Errorf("unsupported authorization storage key: %s", key)
	}
}

func replaceAuthorizationRolesInternal(tx *gorm.DB, value string) error {
	payload := make([]authorizationRolePayload, 0)
	if trimmed := strings.TrimSpace(value); trimmed != "" {
		if err := json.Unmarshal([]byte(trimmed), &payload); err != nil {
			return fmt.Errorf("invalid authorization roles payload: %w", err)
		}
	}

	if err := tx.Where("1 = 1").Delete(&models.AuthorizationRole{}).Error; err != nil {
		return fmt.Errorf("failed to clear authorization roles: %w", err)
	}

	for _, role := range payload {
		roleID := strings.TrimSpace(role.ID)
		name := strings.TrimSpace(role.Name)
		if roleID == "" || name == "" {
			return fmt.Errorf("authorization roles must include id and name")
		}

		record := models.AuthorizationRole{
			RoleID:      roleID,
			Name:        name,
			Description: trimmedStringPtr(role.Description),
			Permissions: models.StringSlice(role.Permissions),
		}
		if err := tx.Create(&record).Error; err != nil {
			return fmt.Errorf("failed to create authorization role %s: %w", roleID, err)
		}
	}

	if err := tx.Where("key = ?", authorizationRolesKey).Delete(&models.SettingVariable{}).Error; err != nil {
		return fmt.Errorf("failed to remove legacy authorization roles setting: %w", err)
	}

	return nil
}

func replaceAuthorizationRoleGroupsInternal(tx *gorm.DB, value string) error {
	payload := make([]authorizationRoleGroupPayload, 0)
	if trimmed := strings.TrimSpace(value); trimmed != "" {
		if err := json.Unmarshal([]byte(trimmed), &payload); err != nil {
			return fmt.Errorf("invalid authorization role groups payload: %w", err)
		}
	}

	if err := tx.Where("1 = 1").Delete(&models.AuthorizationRoleGroup{}).Error; err != nil {
		return fmt.Errorf("failed to clear authorization role groups: %w", err)
	}

	for _, group := range payload {
		groupID := strings.TrimSpace(group.ID)
		name := strings.TrimSpace(group.Name)
		if groupID == "" || name == "" {
			return fmt.Errorf("authorization role groups must include id and name")
		}

		record := models.AuthorizationRoleGroup{
			GroupID:     groupID,
			Name:        name,
			Description: trimmedStringPtr(group.Description),
			Roles:       models.StringSlice(group.Roles),
		}
		if err := tx.Create(&record).Error; err != nil {
			return fmt.Errorf("failed to create authorization role group %s: %w", groupID, err)
		}
	}

	if err := tx.Where("key = ?", authorizationRoleGroupsKey).Delete(&models.SettingVariable{}).Error; err != nil {
		return fmt.Errorf("failed to remove legacy authorization role groups setting: %w", err)
	}

	return nil
}

func (s *SettingsService) MigrateAuthorizationSettingsToTables(ctx context.Context) error {
	if s.db == nil {
		return nil
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var legacyRows []models.SettingVariable
		if err := tx.Where("key IN ?", []string{authorizationRolesKey, authorizationRoleGroupsKey}).Find(&legacyRows).Error; err != nil {
			return fmt.Errorf("failed to load legacy authorization settings: %w", err)
		}

		legacyValues := make(map[string]string, len(legacyRows))
		for _, row := range legacyRows {
			legacyValues[row.Key] = row.Value
		}

		var roleCount int64
		if err := tx.Model(&models.AuthorizationRole{}).Count(&roleCount).Error; err != nil {
			return fmt.Errorf("failed to count authorization roles: %w", err)
		}
		if roleCount == 0 && strings.TrimSpace(legacyValues[authorizationRolesKey]) != "" && strings.TrimSpace(legacyValues[authorizationRolesKey]) != "[]" {
			if err := replaceAuthorizationRolesInternal(tx, legacyValues[authorizationRolesKey]); err != nil {
				return err
			}
			slog.InfoContext(ctx, "Migrated legacy RBAC roles into authorization_roles table")
		} else if err := tx.Where("key = ?", authorizationRolesKey).Delete(&models.SettingVariable{}).Error; err != nil {
			return fmt.Errorf("failed to remove legacy authorizationRoles setting: %w", err)
		}

		var groupCount int64
		if err := tx.Model(&models.AuthorizationRoleGroup{}).Count(&groupCount).Error; err != nil {
			return fmt.Errorf("failed to count authorization role groups: %w", err)
		}
		if groupCount == 0 && strings.TrimSpace(legacyValues[authorizationRoleGroupsKey]) != "" && strings.TrimSpace(legacyValues[authorizationRoleGroupsKey]) != "[]" {
			if err := replaceAuthorizationRoleGroupsInternal(tx, legacyValues[authorizationRoleGroupsKey]); err != nil {
				return err
			}
			slog.InfoContext(ctx, "Migrated legacy RBAC bundles into authorization_role_groups table")
		} else if err := tx.Where("key = ?", authorizationRoleGroupsKey).Delete(&models.SettingVariable{}).Error; err != nil {
			return fmt.Errorf("failed to remove legacy authorizationRoleGroups setting: %w", err)
		}

		return nil
	}); err != nil {
		return err
	}

	return s.refreshSettingsCacheInternal(ctx)
}

func trimmedStringPtr(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func derefOptionalString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func isMissingAuthorizationTableError(err error) bool {
	if err == nil {
		return false
	}

	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "no such table") ||
		strings.Contains(msg, "does not exist") ||
		strings.Contains(msg, "undefined table")
}
