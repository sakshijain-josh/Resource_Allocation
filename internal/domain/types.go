package domain

// UserRole represents user role types
type UserRole string

const (
	RoleEmployee UserRole = "employee"
	RoleAdmin    UserRole = "admin"
)

// BookingStatus represents booking status types
type BookingStatus string

const (
	StatusPending      BookingStatus = "pending"
	StatusApproved     BookingStatus = "approved"
	StatusRejected     BookingStatus = "rejected"
	StatusCancelled    BookingStatus = "cancelled"
	StatusCompleted    BookingStatus = "completed"
	StatusAutoReleased BookingStatus = "auto_released"
)

// ResourceCategory represents resource category types
type ResourceCategory string

const (
	CategoryLaptop      ResourceCategory = "laptop"
	CategoryPhone       ResourceCategory = "phone"
	CategoryMeetingRoom ResourceCategory = "meeting_room"
	CategoryTurf        ResourceCategory = "turf"
)

// Action types for audit logs
type AuditAction string

const (
	ActionCreated   AuditAction = "created"
	ActionUpdated   AuditAction = "updated"
	ActionDeleted   AuditAction = "deleted"
	ActionApproved  AuditAction = "approved"
	ActionRejected  AuditAction = "rejected"
	ActionCancelled AuditAction = "cancelled"
	ActionCheckedIn AuditAction = "checked_in"
	ActionReleased  AuditAction = "auto_released"
)

// EntityType represents entity types in audit logs
type EntityType string

const (
	EntityUser     EntityType = "user"
	EntityResource EntityType = "resource"
	EntityBooking  EntityType = "booking"
)
