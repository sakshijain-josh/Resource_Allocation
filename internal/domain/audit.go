package domain

import (
	"time"

	"gorm.io/datatypes"
)

// AuditLog represents a system audit log entry
type AuditLog struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	ActorID    *uint          `gorm:"index" json:"actor_id,omitempty"`
	Action     string         `gorm:"not null;size:100;index" json:"action"`
	EntityType string         `gorm:"not null;size:50;index:idx_audit_entity" json:"entity_type"`
	EntityID   uint           `gorm:"not null;index:idx_audit_entity" json:"entity_id"`
	OldValues  datatypes.JSON `gorm:"type:jsonb" json:"old_values,omitempty"`
	NewValues  datatypes.JSON `gorm:"type:jsonb" json:"new_values,omitempty"`
	Meta       datatypes.JSON `gorm:"type:jsonb" json:"meta,omitempty"`
	CreatedAt  time.Time      `gorm:"index" json:"created_at"`

	// Associations
	Actor *User `gorm:"foreignKey:ActorID;constraint:OnDelete:SET NULL" json:"actor,omitempty"`
}

// TableName specifies the table name for AuditLog model
func (AuditLog) TableName() string {
	return "audit_logs"
}
