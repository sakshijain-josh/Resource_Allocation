# Smart Resource Allocator - Project Understanding Document

**Purpose:** This document explains our complete understanding of the project requirements, database design decisions, and implementation approach. Use this to verify alignment with the original requirements.

---

## 📋 Project Overview

### What is it?

A **resource booking system** for Josh Software office that allows employees to book:

- Meeting rooms (Emerald, Topaz, Sapphire, Citrine)
- Laptops (Dell, HP)
- Phones (iPhone, Samsung)
- Sports turf

### Core Problem Being Solved

1. **Double-booking prevention** - Multiple people trying to book the same resource
2. **Resource utilization tracking** - See who booked what and when
3. **Admin control** - Admins approve/reject booking requests
4. **No-show management** - Auto-release bookings if user doesn't show up
5. **Time-slot visibility** - Show available 30-minute slots (like BookMyShow)

---

## 👥 User Roles & Permissions

### Employee (Regular User)

Can do:

- ✅ View all available resources
- ✅ Create booking requests (status: pending)
- ✅ View their own bookings (last 5)
- ✅ Cancel their own bookings
- ✅ Check-in to approved bookings
- ✅ Receive email notifications

Cannot do:

- ❌ Approve/reject any bookings
- ❌ Create/modify resources
- ❌ View all users' bookings
- ❌ Access admin dashboard

### Admin (Superuser)

Can do:

- ✅ **Everything an employee can do**
- ✅ Approve/reject booking requests
- ✅ Modify bookings (change time/date)
- ✅ Create new resources
- ✅ Update existing resources
- ✅ View all bookings with filters
- ✅ View dashboard and reports
- ✅ Manage resource availability

**Key Rule:** Admin inherits all employee features + admin-only features

---

## 🎯 Core Features

### 1. Time-Slot Booking System (Like BookMyShow)

**How it works:**

```
Employee selects:
1. Resource (e.g., Emerald meeting room)
2. Date (e.g., 2026-01-25)
3. Time slots (30-min intervals)

UI shows:
10:00 AM  10:30 AM  11:00 AM  11:30 AM  12:00 PM
[GREEN]   [GREEN]   [GREY]    [GREEN]   [GREY]

GREEN = Available
GREY = Already booked
```

**Business Rules:**

- Minimum booking duration: 30 minutes (1 slot)
- Office hours: 10:00 AM - 6:00 PM only
- Weekdays only (no weekends)
- Maximum advance booking: 30 days
- No past-date bookings

### 2. Resource Types & Behavior

#### Meeting Rooms (Time-slot based)

- **Behavior:** Only 1 person/group can book at a time
- **Stock:** 1 unit (cannot be shared)
- **Attributes:** Capacity (4 or 8 people)
- **Example:** Emerald room from 2-3 PM → No one else can book it

#### Laptops & Phones (Stock-based)

- **Behavior:** Multiple units available
- **Stock:** Dell: 5 units, HP: 3 units, iPhone: 2 units, Samsung: 3 units
- **Attributes:** OS, RAM, Storage
- **Example:** 5 Dell laptops → 3 people can book 1 each = 2 remaining

#### Turf (Time-slot based)

- **Behavior:** Only 1 booking at a time
- **Stock:** 1 unit
- **Attributes:** None
- **Example:** Main turf from 5-6 PM → Exclusive booking

### 3. Booking Workflow

**Employee Journey:**

```
1. Employee logs in
2. Browses resources → Sees "Emerald - Capacity: 8"
3. Selects date → 2026-01-25
4. Sees available slots → Selects 14:00-15:00
5. Enters purpose → "Team meeting"
6. Clicks "Request Booking"
   ├─> Status: PENDING
   └─> Email sent to admin

7. Admin reviews request
   ├─> APPROVE → Status: APPROVED
   │   └─> Email to employee: "Booking confirmed"
   └─> REJECT → Status: REJECTED
       └─> Email to employee: "Booking rejected - Reason"

8. (If approved) 15 mins before booking:
   └─> Reminder email sent to employee

9. Employee checks in (within 15 min of start time)
   ├─> Check-in recorded
   └─> Booking safe from auto-release

10. (If no check-in) After 15 min grace period:
    └─> Status: AUTO_RELEASED
    └─> Stock restored
    └─> Email to employee: "Booking auto-released"
```

### 4. Conflict Prevention

#### Meeting Room Example:

```
Emerald is booked: 14:00-15:00 (APPROVED)

New request: 14:30-15:30
❌ CONFLICT - Overlaps with existing booking
→ Show message: "Slot unavailable"
→ Suggest alternatives: 15:00-16:00, 15:30-16:30
→ Suggest alternatives: Topaz Available at the requested time
```

#### Laptop Stock Example:

```
Dell Laptops: 5 total

Existing bookings for 2026-01-25, 10:00-18:00:
- User A: 2 laptops (APPROVED)
- User B: 1 laptop (APPROVED)
Total used: 3
Available: 2

New request: 3 laptops for same time
❌ CONFLICT - Not enough stock
→ Show: "Only 2 Dell laptops available"
→ Suggest: Request 2 laptops OR different time OR HP laptops
```

### 5. Email Notifications (SMTP)

**6 Types of Emails:**

1. **Booking Created** → To Admin
   - "New booking request from [Employee Name]"
2. **Booking Approved** → To Employee
   - "Your booking for [Resource] is confirmed"
3. **Booking Rejected** → To Employee
   - "Your booking for [Resource] was rejected. Reason: [X]"
4. **Booking Modified** → To Employee
   - "Admin modified your booking. New time: [X]"
5. **15-Min Reminder** → To Employee
   - "Your booking starts in 15 minutes. Please check in."
6. **Auto-Released** → To Employee
   - "Your booking was auto-released due to no-show"

### 6. Background Jobs (Schedulers)

#### Reminder Scheduler (Runs every 1 minute)

```sql
Find bookings WHERE:
  - status = 'approved'
  - reminder_sent = false
  - booking starts in 10-15 minutes

For each → Send email → Mark reminder_sent = true
```

#### Auto-Release Scheduler (Runs every 5 minutes)

```sql
Find bookings WHERE:
  - status = 'approved'
  - check_in_at IS NULL
  - start_time + 15 minutes < NOW()

For each:
  - Set status = 'auto_released'
  - Restore available_count (if laptop/phone)
  - Send email notification
  - Create audit log
```

#### Token Cleanup Scheduler (Runs daily)

```sql
DELETE FROM blacklisted_tokens
WHERE expires_at < NOW()
```

---

## 🗄️ Database Schema Design

### Final Approach: **Table Inheritance Pattern**

We chose **separate detail tables** instead of JSONB or nullable columns.

### Schema Structure (7 Tables)

#### 1. `users` - Authentication

```sql
id, email, password_hash, full_name, role, is_active
```

#### 2. `blacklisted_tokens` - JWT Logout

```sql
id, jti, user_id, expires_at, reason
```

#### 3. `resources` - Base Table (Clean)

```sql
id, category, name, description,
is_available, stock_count, available_count,
created_by, created_at, updated_at
```

**No category-specific fields here!**

#### 4. `meeting_room_details` - Meeting Room Attributes

```sql
id, resource_id (FK to resources), capacity
```

**1:1 Relationship with resources**

#### 5. `device_details` - Laptop/Phone Attributes

```sql
id, resource_id (FK to resources), os, ram, storage
```

**1:1 Relationship with resources**

#### 6. `bookings` - All Bookings

```sql
id, resource_id, user_id,
booking_date, start_time, end_time,
purpose, status, quantity,
approved_by, approved_at, admin_notes, rejection_reason,
check_in_at, released_at,
reminder_sent, reminder_sent_at
```

#### 7. `audit_logs` - Universal Event History

```sql
id, actor_id, action, entity_type, entity_id,
old_values (JSONB), new_values (JSONB), meta (JSONB)
```

### Inheritance Rules:

| Category       | Base Table   | Detail Table            | Required Fields  |
| -------------- | ------------ | ----------------------- | ---------------- |
| `meeting_room` | ✅ resources | ✅ meeting_room_details | capacity         |
| `laptop`       | ✅ resources | ✅ device_details       | os, ram, storage |
| `phone`        | ✅ resources | ✅ device_details       | os, ram, storage |
| `turf`         | ✅ resources | ❌ none                 | -                |

---

## 🔄 Design Decision: Why NOT JSONB?

### Option 1: JSONB (Rejected)

```sql
resources:
  attributes JSONB -- {"capacity": 8, "ram": "16GB", ...}
```

**Pros:**

- ✅ Flexible - add fields without migrations
- ✅ Single table

**Cons:**

- ❌ No type validation (capacity could be string)
- ❌ Complex queries: `WHERE (attributes->>'capacity')::int >= 8`
- ❌ Requires GIN indexes (PostgreSQL-specific)
- ❌ Hard to debug
- ❌ No foreign key constraints
- ❌ Poor performance for filtering

### Option 2: Key-Value Table (Rejected)

```sql
resource_parameters:
  resource_id, param_key, param_value
```

**Pros:**

- ✅ Flexible
- ✅ Standard SQL

**Cons:**

- ❌ Everything stored as TEXT
- ❌ Requires JOINs for every query
- ❌ Multiple rows per resource
- ❌ Complex validation

### ✅ Option 3: Table Inheritance (CHOSEN)

```sql
meeting_room_details:
  resource_id, capacity (INT)

device_details:
  resource_id, os, ram, storage (properly typed)
```

**Pros:**

- ✅ Type-safe: capacity is INT
- ✅ Simple queries: `WHERE capacity >= 8`
- ✅ Standard indexes (no GIN needed)
- ✅ Database-level constraints
- ✅ Easy to understand
- ✅ Portable SQL
- ✅ Clear separation

**Cons:**

- ⚠️ Adding new category requires new table
- ⚠️ Requires JOINs (but optimized with indexes)

**Why it wins:** Type safety, query simplicity, and maintainability outweigh flexibility.

---

## 📊 Sample Data Flow

### Creating a Meeting Room:

```sql
-- Step 1: Insert base
INSERT INTO resources (category, name) VALUES ('meeting_room', 'Emerald');
-- Returns: id = 1

-- Step 2: Insert details
INSERT INTO meeting_room_details (resource_id, capacity) VALUES (1, 8);
```

### Query Meeting Rooms with Capacity 8:

```sql
SELECT r.id, r.name, mrd.capacity
FROM resources r
INNER JOIN meeting_room_details mrd ON r.id = mrd.resource_id
WHERE r.category = 'meeting_room' AND mrd.capacity = 8;
```

### Creating a Laptop:

```sql
-- Step 1: Insert base
INSERT INTO resources (category, name, stock_count) VALUES ('laptop', 'Dell', 5);
-- Returns: id = 4

-- Step 2: Insert details
INSERT INTO device_details (resource_id, os, ram, storage)
VALUES (4, 'Windows 11', '16GB', '512GB SSD');
```

### Query Windows 11 Laptops:

```sql
SELECT r.*, dd.os, dd.ram, dd.storage
FROM resources r
INNER JOIN device_details dd ON r.id = dd.resource_id
WHERE r.category = 'laptop' AND dd.os = 'Windows 11';
```

---

## 🔐 Security Features

1. **JWT Authentication**
   - Token includes: user_id, role, exp, jti
   - Blacklist on logout

2. **Rate Limiting**
   - Employee: 60 requests/minute
   - Admin: 120 requests/minute

3. **Role-Based Access Control (RBAC)**
   - Middleware checks role for admin endpoints
   - User ownership verification for bookings

4. **Password Security**
   - Bcrypt hashing (cost 10)

5. **SQL Injection Prevention**
   - Parameterized queries

---

## 🎨 UI Requirements

### Time Slot Picker (Frontend)

```javascript
// Example UI Component
<TimeSlotPicker>
  {slots.map((slot) => (
    <SlotButton
      time={slot.time}
      available={slot.available}
      color={slot.available ? "green" : "grey"}
      disabled={!slot.available}
    />
  ))}
</TimeSlotPicker>
```

**API Response:**

```json
{
  "slots": [
    { "time": "10:00", "available": true },
    { "time": "10:30", "available": false },
    { "time": "11:00", "available": true }
  ]
}
```

---

## ✅ Success Criteria

The system is working correctly if:

1. ✅ Employee can book a meeting room for 2 PM
2. ✅ Another employee CANNOT book the same room at 2:30 PM
3. ✅ Admin receives email when booking is created
4. ✅ Employee receives email when booking is approved
5. ✅ Employee receives reminder 15 minutes before booking
6. ✅ Booking is auto-released if no check-in within 15 minutes
7. ✅ Stock decrements when laptop booking is approved
8. ✅ Stock restores when booking is cancelled/auto-released
9. ✅ Admin can book resources for themselves
10. ✅ Employee cannot access admin-only endpoints

---

## 🚀 Technical Stack

- **Language:** Go 1.21+
- **Framework:** Gin (HTTP)
- **Database:** PostgreSQL 14+
- **Scheduler:** Gocron
- **Email:** SMTP (Gmail/other)
- **Auth:** JWT (golang-jwt/jwt/v5)
- **Password:** Bcrypt

---

## 📝 Summary

### What We're Building:

A resource booking system where:

- Employees request bookings → Admin approves
- 30-minute time slots (like movie ticket booking)
- Auto-release for no-shows
- Email notifications at every step
- Admin can manage everything

### Key Differentiator:

**Table Inheritance** for clean, type-safe resource attributes instead of JSONB

### Next Steps:

1. Verify this understanding with problem creator
2. Confirm table inheritance approach is acceptable
3. Proceed with implementation

---

**Questions for Verification:**

1. Is the role permission model correct? (Admin = Employee + Admin features)
2. Is the 30-minute slot approach aligned with requirements?
3. Is the auto-release flow (15-min grace period) acceptable?
4. Is table inheritance preferred over JSONB?
5. Are there any missing features or requirements?
6. Should tutotal default users be different?
7. Any changes needed to email notification flow?

---

**Document Version:** 1.0  
**Created:** 2026-01-21  
**Purpose:** Requirement verification before full implementation
