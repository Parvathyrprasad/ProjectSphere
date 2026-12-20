package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/internal/response"
)

// PlatformSettingsHandler handles platform-wide settings.
type PlatformSettingsHandler struct {
	db *sql.DB
}

// NewPlatformSettingsHandler creates a PlatformSettingsHandler.
func NewPlatformSettingsHandler(db *sql.DB) *PlatformSettingsHandler {
	return &PlatformSettingsHandler{
		db: db,
	}
}

// PlatformSettings represents the persisted platform configuration.
type PlatformSettings struct {
	PlatformName          string    `json:"platform_name"`
	SupportEmail          string    `json:"support_email"`
	DefaultTimezone       string    `json:"default_timezone"`
	MaintenanceMode       bool      `json:"maintenance_mode"`
	AllowNewOrganizations bool      `json:"allow_new_organizations"`
	UpdatedBy             *string   `json:"updated_by,omitempty"`
	UpdatedAt             time.Time `json:"updated_at"`
}

// updatePlatformSettingsRequest represents editable settings.
type updatePlatformSettingsRequest struct {
	PlatformName          string `json:"platform_name" binding:"required"`
	SupportEmail          string `json:"support_email"`
	DefaultTimezone       string `json:"default_timezone" binding:"required"`
	MaintenanceMode       bool   `json:"maintenance_mode"`
	AllowNewOrganizations bool   `json:"allow_new_organizations"`
}

// Get returns the current platform settings.
//
// @Summary Get platform settings
// @Description Returns the persisted platform settings. Super Admin only.
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /admin/settings [get]
func (h *PlatformSettingsHandler) Get(c *gin.Context) {
	if h.db == nil {
		response.InternalServerError(c)
		return
	}

	var settings PlatformSettings
	var updatedBy sql.NullString

	err := h.db.QueryRowContext(
		c.Request.Context(),
		`
		SELECT
			platform_name,
			support_email,
			default_timezone,
			maintenance_mode,
			allow_new_organizations,
			updated_by,
			updated_at
		FROM platform_settings
		WHERE id = 1
		`,
	).Scan(
		&settings.PlatformName,
		&settings.SupportEmail,
		&settings.DefaultTimezone,
		&settings.MaintenanceMode,
		&settings.AllowNewOrganizations,
		&updatedBy,
		&settings.UpdatedAt,
	)

	if err != nil {
		slog.Error(
			"retrieving platform settings failed",
			"error", err,
		)
		response.InternalServerError(c)
		return
	}

	if updatedBy.Valid {
		settings.UpdatedBy = &updatedBy.String
	}

	c.JSON(http.StatusOK, gin.H{
		"settings": settings,
	})
}

// Update validates and saves platform settings.
//
// The settings update and audit record are committed in one transaction.
//
// @Summary Update platform settings
// @Description Updates platform-wide settings. Super Admin only.
// @Tags admin
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body updatePlatformSettingsRequest true "Platform settings"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /admin/settings [put]
func (h *PlatformSettingsHandler) Update(c *gin.Context) {
	if h.db == nil {
		response.InternalServerError(c)
		return
	}

	var req updatePlatformSettingsRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid platform settings request")
		return
	}

	// Normalize user input.
	req.PlatformName = strings.TrimSpace(req.PlatformName)
	req.SupportEmail = strings.TrimSpace(req.SupportEmail)
	req.DefaultTimezone = strings.TrimSpace(req.DefaultTimezone)

	// Validate platform name.
	if req.PlatformName == "" {
		response.BadRequest(c, "Platform name is required")
		return
	}

	if len(req.PlatformName) > 120 {
		response.BadRequest(c, "Platform name cannot exceed 120 characters")
		return
	}

	// Validate support email when provided.
	if req.SupportEmail != "" {
		if len(req.SupportEmail) > 255 {
			response.BadRequest(c, "Support email cannot exceed 255 characters")
			return
		}

		address, err := mail.ParseAddress(req.SupportEmail)
		if err != nil || address.Address != req.SupportEmail {
			response.BadRequest(c, "Support email must be a valid email address")
			return
		}
	}

	// Validate the IANA timezone.
	if req.DefaultTimezone == "" {
		response.BadRequest(c, "Default timezone is required")
		return
	}

	if _, err := time.LoadLocation(req.DefaultTimezone); err != nil {
		response.BadRequest(c, "Default timezone must be a valid IANA timezone")
		return
	}

	// Get the authenticated Super Admin ID from middleware.
	actorID, err := uuid.Parse(c.GetString("user_id"))
	if err != nil || actorID == uuid.Nil {
		response.Unauthorized(c, "Invalid authenticated user identity")
		return
	}

	ctx := c.Request.Context()

	// Begin a transaction so settings and audit history stay consistent.
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		slog.Error(
			"starting platform settings transaction failed",
			"error", err,
		)
		response.InternalServerError(c)
		return
	}

	defer tx.Rollback()

	// Update the singleton platform settings record.
	var updatedAt time.Time

	err = tx.QueryRowContext(
		ctx,
		`
		UPDATE platform_settings
		SET
			platform_name = $1,
			support_email = $2,
			default_timezone = $3,
			maintenance_mode = $4,
			allow_new_organizations = $5,
			updated_by = $6,
			updated_at = NOW()
		WHERE id = 1
		RETURNING updated_at
		`,
		req.PlatformName,
		req.SupportEmail,
		req.DefaultTimezone,
		req.MaintenanceMode,
		req.AllowNewOrganizations,
		actorID.String(),
	).Scan(&updatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			slog.Error("platform settings singleton row is missing")
		} else {
			slog.Error(
				"updating platform settings failed",
				"error", err,
			)
		}

		response.InternalServerError(c)
		return
	}

	// Store a snapshot of the updated values in the audit log.
	metadata, err := json.Marshal(map[string]interface{}{
		"platform_name":           req.PlatformName,
		"support_email":           req.SupportEmail,
		"default_timezone":        req.DefaultTimezone,
		"maintenance_mode":        req.MaintenanceMode,
		"allow_new_organizations": req.AllowNewOrganizations,
	})

	if err != nil {
		slog.Error(
			"creating platform settings audit metadata failed",
			"error", err,
		)
		response.InternalServerError(c)
		return
	}

	// Generate the required audit UUID and creation timestamp.
	auditID := uuid.New()
	auditCreatedAt := time.Now().UTC()

	// Insert the platform-level audit record.
	// tenant_id is NULL because this is a platform-wide operation.
	_, err = tx.ExecContext(
		ctx,
		`
		INSERT INTO audit_logs (
			id,
			tenant_id,
			actor_id,
			action,
			entity_type,
			entity_id,
			metadata,
			created_at
		)
		VALUES (
			$1,
			NULL,
			$2,
			$3,
			$4,
			$5,
			$6::jsonb,
			$7
		)
		`,
		auditID.String(),
		actorID.String(),
		"platform_settings_updated",
		"platform_settings",
		"1",
		string(metadata),
		auditCreatedAt,
	)

	if err != nil {
		slog.Error(
			"recording platform settings audit log failed",
			"error", err,
		)
		response.InternalServerError(c)
		return
	}

	// Commit both the settings update and audit record.
	if err := tx.Commit(); err != nil {
		slog.Error(
			"committing platform settings transaction failed",
			"error", err,
		)
		response.InternalServerError(c)
		return
	}

	updatedBy := actorID.String()

	settings := PlatformSettings{
		PlatformName:          req.PlatformName,
		SupportEmail:          req.SupportEmail,
		DefaultTimezone:       req.DefaultTimezone,
		MaintenanceMode:       req.MaintenanceMode,
		AllowNewOrganizations: req.AllowNewOrganizations,
		UpdatedBy:             &updatedBy,
		UpdatedAt:             updatedAt,
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Platform settings updated successfully",
		"settings": settings,
	})
}
