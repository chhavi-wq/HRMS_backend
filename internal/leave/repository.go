
package leave

import (
    "context"

    "github.com/google/uuid"
    "gorm.io/gorm"
)

type LeaveRepo interface {
    GetAllTypes(ctx context.Context) ([]LeaveType, error)

    GetBalance(ctx context.Context, employeeID uuid.UUID) ([]balanceDTO, error)

    GetLeaveHistory(
        ctx context.Context,
        employeeID uuid.UUID,
        page int,
        limit int,
        leaveType string,
        status string,
    ) ([]LeaveRequestDTO, int, error)

    GetPendingLeaves(
        ctx context.Context,
        employeeID uuid.UUID,
    ) ([]LeaveRequestDTO, error)
}

type leaveRepo struct {
    db *gorm.DB
}

func NewLeaveRepo(db *gorm.DB) LeaveRepo {
    return &leaveRepo{
        db: db,
    }
}

// Get all leave types
func (r *leaveRepo) GetAllTypes(ctx context.Context) ([]LeaveType, error) {
    var leaveTypes []LeaveType

    err := r.db.WithContext(ctx).
        Table("leave_types").
        Order("name ASC").
        Find(&leaveTypes).Error

    return leaveTypes, err
}

// Get employee leave balance
func (r *leaveRepo) GetBalance(
    ctx context.Context,
    employeeID uuid.UUID,
) ([]balanceDTO, error) {

    var balances []balanceDTO

    err := r.db.WithContext(ctx).
        Table("leave_balances lb").
        Select(`
            lb.leave_type_id,
            lt.name AS leave_type_name,
            lb.year,
            lb.total_allocated,
            lb.used,
            lb.remaining,
            lb.carried_forward
        `).
        Joins("LEFT JOIN leave_types lt ON lb.leave_type_id = lt.id").
        Where("lb.employee_id = ?", employeeID).
        Where("lb.year = EXTRACT(YEAR FROM NOW())::INT").
        Order("lb.leave_type_id").
        Scan(&balances).Error

    return balances, err
}

// Get pending leave requests
func (r *leaveRepo) GetPendingLeaves(
    ctx context.Context,
    employeeID uuid.UUID,
) ([]LeaveRequestDTO, error) {

    var requests []LeaveRequestDTO

    err := r.db.WithContext(ctx).
        Table("leave_requests").
        Select(`
            id,
            employee_id,
            leave_type_id,
            from_date,
            to_date,
            status,
            half_day_session,
            reason,
            created_at,
            updated_at
        `).
        Where("employee_id = ?", employeeID).
        Where("status = ?", "PENDING").
        Order("created_at DESC").
        Find(&requests).Error

    return requests, err
}

// Get leave history with filters and pagination
func (r *leaveRepo) GetLeaveHistory(
    ctx context.Context,
    employeeID uuid.UUID,
    page int,
    limit int,
    leaveType string,
    status string,
) ([]LeaveRequestDTO, int, error) {

    var requests []LeaveRequestDTO
    var total int64

    query := r.db.WithContext(ctx).
        Table("leave_requests AS lr").
        Joins("LEFT JOIN leave_types lt ON lr.leave_type_id = lt.id").
        Where("lr.employee_id = ?", employeeID)

    // Optional leave type filter
    if leaveType != "" {
        query = query.Where("lt.code = ?", leaveType)
    }

    // Optional status filter
    if status != "" {
        query = query.Where("lr.status = ?", status)
    }

    // Count matching records
    err := query.Count(&total).Error
    if err != nil {
        return nil, 0, err
    }

    // Fetch paginated records
    err = query.
        Select(`
            lr.id,
            lr.employee_id,
            lr.leave_type_id,
            lr.from_date,
            lr.to_date,
            lr.status,
            lr.half_day_session,
            lr.reason,
            lr.created_at,
            lr.updated_at
        `).
        Order("lr.created_at DESC").
        Limit(limit).
        Offset((page - 1) * limit).
        Scan(&requests).Error

    if err != nil {
        return nil, 0, err
    }

    return requests, int(total), nil
}
