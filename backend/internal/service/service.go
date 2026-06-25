package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/sethdev/asset-inventory/internal/models"
	"github.com/sethdev/asset-inventory/internal/repository"
)

var (
	ErrNotFound       = errors.New("resource not found")
	ErrInvalidState   = errors.New("invalid asset state transition")
	ErrDuplicateAsset = errors.New("duplicate serial number or asset tag")
)

type Service struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListEmployees(ctx context.Context) ([]models.Employee, error) {
	return s.repo.ListEmployees(ctx)
}

func (s *Service) CreateAsset(ctx context.Context, req models.CreateAssetRequest) (*models.Asset, error) {
	actor := repository.ActorOrDefault(req.Actor)
	asset, err := s.repo.CreateAsset(ctx, req)
	if err != nil {
		if isDuplicateError(err) {
			return nil, ErrDuplicateAsset
		}
		return nil, err
	}

	_ = s.repo.WriteAudit(ctx, "asset", asset.ID, "create", actor, nil, map[string]any{
		"asset_tag": asset.AssetTag,
		"status":    asset.Status,
		"condition": asset.Condition,
	})

	return asset, nil
}

func (s *Service) GetAsset(ctx context.Context, id int64) (*models.Asset, error) {
	asset, err := s.repo.GetAsset(ctx, id)
	if err != nil {
		return nil, err
	}
	if asset == nil {
		return nil, ErrNotFound
	}
	return asset, nil
}

func (s *Service) SearchAssets(ctx context.Context, params models.AssetSearchParams) ([]models.Asset, error) {
	return s.repo.SearchAssets(ctx, params)
}

func (s *Service) AssignAsset(ctx context.Context, assetID int64, req models.AssignAssetRequest) (*models.Asset, error) {
	actor := repository.ActorOrDefault(req.Actor)

	asset, err := s.repo.GetAsset(ctx, assetID)
	if err != nil {
		return nil, err
	}
	if asset == nil {
		return nil, ErrNotFound
	}
	if asset.Status != models.StatusAvailable {
		return nil, fmt.Errorf("%w: asset must be available", ErrInvalidState)
	}

	employee, err := s.repo.GetEmployee(ctx, req.EmployeeID)
	if err != nil {
		return nil, err
	}
	if employee == nil {
		return nil, ErrNotFound
	}

	before := map[string]any{"status": asset.Status}
	if err := s.repo.AssignAsset(ctx, assetID, req.EmployeeID, req.Notes); err != nil {
		if err.Error() == "asset is not available for assignment" {
			return nil, fmt.Errorf("%w: asset must be available", ErrInvalidState)
		}
		return nil, err
	}

	after := map[string]any{
		"status":   models.StatusAssigned,
		"employee": employee.Email,
	}
	_ = s.repo.WriteAudit(ctx, "asset", assetID, "assign", actor, before, after)

	return s.repo.GetAsset(ctx, assetID)
}

func (s *Service) ReturnAsset(ctx context.Context, assetID int64, req models.ReturnAssetRequest) (*models.Asset, error) {
	actor := repository.ActorOrDefault(req.Actor)

	asset, err := s.repo.GetAsset(ctx, assetID)
	if err != nil {
		return nil, err
	}
	if asset == nil {
		return nil, ErrNotFound
	}
	if asset.Status != models.StatusAssigned {
		return nil, fmt.Errorf("%w: asset must be assigned", ErrInvalidState)
	}

	before := map[string]any{
		"status":    asset.Status,
		"condition": asset.Condition,
	}
	if asset.Assignee != nil {
		before["employee"] = asset.Assignee.Email
	}

	if err := s.repo.ReturnAsset(ctx, assetID, req.Condition, req.Notes); err != nil {
		if err.Error() == "asset is not currently assigned" {
			return nil, fmt.Errorf("%w: asset must be assigned", ErrInvalidState)
		}
		return nil, err
	}

	after := map[string]any{
		"status":    models.StatusAvailable,
		"condition": req.Condition,
	}
	_ = s.repo.WriteAudit(ctx, "asset", assetID, "return", actor, before, after)

	return s.repo.GetAsset(ctx, assetID)
}

func (s *Service) ListAuditLogs(ctx context.Context, entityType string, entityID int64) ([]models.AuditLog, error) {
	return s.repo.ListAuditLogs(ctx, entityType, entityID)
}

func (s *Service) ReportSummary(ctx context.Context) (*models.ReportSummary, error) {
	return s.repo.ReportSummary(ctx)
}

func isDuplicateError(err error) bool {
	return err != nil && (contains(err.Error(), "Duplicate") || contains(err.Error(), "duplicate"))
}

func contains(value, substr string) bool {
	return len(value) >= len(substr) && (value == substr || len(substr) == 0 || indexOf(value, substr) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
