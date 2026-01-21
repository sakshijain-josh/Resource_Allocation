package domain

import (
	"time"

	"gorm.io/gorm"
)

// Booking represents a resource booking
type Booking struct {
	ID          uint          `gorm:"primaryKey" json:"id"`
	ResourceID  uint          `gorm:"not null;index:idx_booking_resource" json:"resource_id"`
	UserID      uint          `gorm:"not null;index" json:"user_id"`
	BookingDate time.Time     `gorm:"type:date;not null;index:idx_booking_date" json:"booking_date"`
	StartTime   time.Time     `gorm:"type:time;not null;index:idx_booking_time" json:"start_time"`
	EndTime     time.Time     `gorm:"type:time;not null;index:idx_booking_time;check:end_time > start_time" json:"end_time"`
	Purpose     string        `gorm:"type:text" json:"purpose,omitempty"`
	Status      BookingStatus `gorm:"not null;size:20;default:pending;index;check:status IN ('pending', 'approved', 'rejected', 'cancelled', 'completed', 'auto_released')" json:"status"`
	Quantity    int           `gorm:"not null;default:1;check:quantity > 0" json:"quantity"`

	// Approval fields
	ApprovedBy      *uint      `gorm:"index" json:"approved_by,omitempty"`
	ApprovedAt      *time.Time `json:"approved_at,omitempty"`
	AdminNotes      string     `gorm:"type:text" json:"admin_notes,omitempty"`
	RejectionReason string     `gorm:"type:text" json:"rejection_reason,omitempty"`

	// Check-in and release
	CheckInAt  *time.Time `json:"check_in_at,omitempty"`
	ReleasedAt *time.Time `json:"released_at,omitempty"`

	// Email reminder tracking
	ReminderSent   bool       `gorm:"not null;default:false;index:idx_reminder_status" json:"reminder_sent"`
	ReminderSentAt *time.Time `json:"reminder_sent_at,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Associations
	Resource Resource `gorm:"foreignKey:ResourceID;constraint:OnDelete:CASCADE" json:"resource,omitempty"`
	User     User     `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	Approver *User    `gorm:"foreignKey:ApprovedBy;constraint:OnDelete:SET NULL" json:"approver,omitempty"`
}

// TableName specifies the table name for Booking model
func (Booking) TableName() string {
	return "bookings"
}

// BeforeCreate hook to set default values
func (b *Booking) BeforeCreate(tx *gorm.DB) error {
	if b.Status == "" {
		b.Status = StatusPending
	}
	if b.Quantity == 0 {
		b.Quantity = 1
	}
	return nil
}
