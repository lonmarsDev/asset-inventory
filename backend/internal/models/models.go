package models

import "time"

type AssetStatus string

const (
	StatusAvailable   AssetStatus = "available"
	StatusAssigned    AssetStatus = "assigned"
	StatusMaintenance AssetStatus = "maintenance"
	StatusRetired     AssetStatus = "retired"
)

type AssetCondition string

const (
	ConditionNew  AssetCondition = "new"
	ConditionGood AssetCondition = "good"
	ConditionFair AssetCondition = "fair"
	ConditionPoor AssetCondition = "poor"
)

type Employee struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Department string    `json:"department"`
	CreatedAt  time.Time `json:"created_at"`
}

type Asset struct {
	ID           int64          `json:"id"`
	AssetType    string         `json:"asset_type"`
	Model        string         `json:"model"`
	SerialNumber string         `json:"serial_number"`
	AssetTag     string         `json:"asset_tag"`
	Status       AssetStatus    `json:"status"`
	Condition    AssetCondition `json:"condition"`
	Notes        *string        `json:"notes,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	Assignee     *Employee      `json:"assignee,omitempty"`
}

type Assignment struct {
	ID              int64           `json:"id"`
	AssetID         int64           `json:"asset_id"`
	EmployeeID      int64           `json:"employee_id"`
	AssignedAt      time.Time       `json:"assigned_at"`
	ReturnedAt      *time.Time      `json:"returned_at,omitempty"`
	ReturnCondition *AssetCondition `json:"return_condition,omitempty"`
	Notes           *string         `json:"notes,omitempty"`
	Asset           *Asset          `json:"asset,omitempty"`
	Employee        *Employee       `json:"employee,omitempty"`
}

type AuditLog struct {
	ID          int64     `json:"id"`
	EntityType  string    `json:"entity_type"`
	EntityID    int64     `json:"entity_id"`
	Action      string    `json:"action"`
	Actor       string    `json:"actor"`
	BeforeState *string   `json:"before_state,omitempty"`
	AfterState  *string   `json:"after_state,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateAssetRequest struct {
	AssetType    string         `json:"asset_type" binding:"required"`
	Model        string         `json:"model" binding:"required"`
	SerialNumber string         `json:"serial_number" binding:"required"`
	AssetTag     string         `json:"asset_tag" binding:"required"`
	Condition    AssetCondition `json:"condition" binding:"required,oneof=new good fair poor"`
	Notes        *string        `json:"notes"`
	Actor        string         `json:"actor"`
}

type AssignAssetRequest struct {
	EmployeeID int64   `json:"employee_id" binding:"required"`
	Notes      *string `json:"notes"`
	Actor      string  `json:"actor"`
}

type ReturnAssetRequest struct {
	Condition AssetCondition `json:"condition" binding:"required,oneof=new good fair poor"`
	Notes     *string        `json:"notes"`
	Actor     string         `json:"actor"`
}

type AssetSearchParams struct {
	Query    string
	Status   string
	Type     string
	Assignee string
}

type ReportSummary struct {
	TotalAssets      int            `json:"total_assets"`
	AvailableCount   int            `json:"available_count"`
	AssignedCount    int            `json:"assigned_count"`
	MaintenanceCount int            `json:"maintenance_count"`
	RetiredCount     int            `json:"retired_count"`
	OverdueCount     int            `json:"overdue_count"`
	ByType           map[string]int `json:"by_type"`
}
