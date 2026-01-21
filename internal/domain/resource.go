package domain

import (
	"time"

	"gorm.io/gorm"
)

// Resource represents a bookable resource (meeting room, laptop, phone, turf)
type Resource struct {
	ID             uint             `gorm:"primaryKey" json:"id"`
	Category       ResourceCategory `gorm:"not null;size:50;index;check:category IN ('laptop', 'phone', 'meeting_room', 'turf')" json:"category"`
	Name           string           `gorm:"not null;size:255;index" json:"name"`
	Description    string           `gorm:"type:text" json:"description,omitempty"`
	IsAvailable    bool             `gorm:"default:true;index" json:"is_available"`
	StockCount     int              `gorm:"not null;default:1;check:stock_count >= 0" json:"stock_count"`
	AvailableCount int              `gorm:"not null;default:1;index;check:available_count >= 0 AND available_count <= stock_count" json:"available_count"`
	CreatedBy      *uint            `gorm:"index" json:"created_by,omitempty"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
	DeletedAt      gorm.DeletedAt   `gorm:"index" json:"-"`

	// Associations
	Creator           *User              `gorm:"foreignKey:CreatedBy;constraint:OnDelete:SET NULL" json:"creator,omitempty"`
	MeetingRoomDetail *MeetingRoomDetail `gorm:"foreignKey:ResourceID;constraint:OnDelete:CASCADE" json:"meeting_room_detail,omitempty"`
	DeviceDetail      *DeviceDetail      `gorm:"foreignKey:ResourceID;constraint:OnDelete:CASCADE" json:"device_detail,omitempty"`
	Bookings          []Booking          `gorm:"foreignKey:ResourceID" json:"-"`
}

// TableName specifies the table name for Resource model
func (Resource) TableName() string {
	return "resources"
}

// MeetingRoomDetail stores meeting room specific attributes
type MeetingRoomDetail struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	ResourceID uint      `gorm:"uniqueIndex;not null" json:"resource_id"`
	Capacity   int       `gorm:"not null;index;check:capacity > 0" json:"capacity"`
	CreatedAt  time.Time `json:"created_at"`

	// Associations
	Resource Resource `gorm:"foreignKey:ResourceID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName specifies the table name for MeetingRoomDetail model
func (MeetingRoomDetail) TableName() string {
	return "meeting_room_details"
}

// DeviceDetail stores device (laptop/phone) specific attributes
type DeviceDetail struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	ResourceID uint      `gorm:"uniqueIndex;not null" json:"resource_id"`
	OS         string    `gorm:"not null;size:100;index:idx_device_specs" json:"os"`
	RAM        string    `gorm:"not null;size:50;index:idx_device_specs" json:"ram"`
	Storage    string    `gorm:"not null;size:50" json:"storage"`
	CreatedAt  time.Time `json:"created_at"`

	// Associations
	Resource Resource `gorm:"foreignKey:ResourceID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName specifies the table name for DeviceDetail model
func (DeviceDetail) TableName() string {
	return "device_details"
}
