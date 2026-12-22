
package attendance

import (
    "context"
    "time"

    "github.com/google/uuid"
    "gorm.io/gorm"
)

type AttendanceRepo interface {
    InsertClockIn(ctx context.Context, employeeID uuid.UUID) error

    ClockOut(ctx context.Context, employeeID uuid.UUID) error

    GetToday(ctx context.Context, employeeID uuid.UUID) (AttendanceDayDTO, error)

    GetRegularizationBalance(ctx context.Context, employeeID uuid.UUID) (BalanceDTO, error)
}

type attendanceRepo struct {
    db *gorm.DB
}

func NewAttendanceRepo(db *gorm.DB) AttendanceRepo {
    return &attendanceRepo{
        db: db,
    }
}

// CLOCK IN
func (r *attendanceRepo) InsertClockIn(
    ctx context.Context,
    employeeID uuid.UUID,
) error {

    result := r.db.WithContext(ctx).
        Table("attendance_logs").
        Create(map[string]interface{}{
            "id":             uuid.New(),
            "employee_id":    employeeID,
            "log_date":       time.Now().Format("2006-01-02"),
            "clock_in":       time.Now(),
            "status":         "PRESENT",
            "is_regularized": false,
            "is_exempted":    false,
        })

    if result.Error != nil {
        if result.Error == gorm.ErrDuplicatedKey {
            return ErrAlreadyClockedIn
        }
        return result.Error
    }

    return nil
}

// CLOCK OUT
func (r *attendanceRepo) ClockOut(
    ctx context.Context,
    employeeID uuid.UUID,
) error {

    var attendance struct {
        ClockIn time.Time `gorm:"column:clock_in"`
    }

    err := r.db.WithContext(ctx).
        Table("attendance_logs").
        Select("clock_in").
        Where("employee_id = ? AND log_date = CURRENT_DATE", employeeID).
        Take(&attendance).Error

    if err != nil {
        return err
    }

    clockOut := time.Now()
    totalHours := clockOut.Sub(attendance.ClockIn).Hours()

    result := r.db.WithContext(ctx).
        Table("attendance_logs").
        Where(
            "employee_id = ? AND log_date = CURRENT_DATE AND clock_out IS NULL",
            employeeID,
        ).
        Updates(map[string]interface{}{
            "clock_out":   clockOut,
            "total_hours": totalHours,
        })

    if result.Error != nil {
        return result.Error
    }

    if result.RowsAffected == 0 {
        return ErrAlreadyClockedOut
    }

    return nil
}

// GET TODAY'S ATTENDANCE
func (r *attendanceRepo) GetToday(
    ctx context.Context,
    employeeID uuid.UUID,
) (AttendanceDayDTO, error) {

    var attendance AttendanceDayDTO

    err := r.db.WithContext(ctx).
        Table("attendance_logs").
        Select("clock_in, clock_out, total_hours, status").
        Where(
            "employee_id = ? AND log_date = CURRENT_DATE",
            employeeID,
        ).
        Take(&attendance).Error

    if err != nil {
        return attendance, err
    }

    return attendance, nil
}

// GET REGULARIZATION BALANCE
func (r *attendanceRepo) GetRegularizationBalance(
    ctx context.Context,
    employeeID uuid.UUID,
) (BalanceDTO, error) {

    var balance BalanceDTO

    var counts struct {
        TypeAUsed int `gorm:"column:type_a_used"`
        TypeBUsed int `gorm:"column:type_b_used"`
    }

    err := r.db.WithContext(ctx).
        Raw(`
            SELECT
                COUNT(*) FILTER (WHERE reg_type = 'TYPE_A') AS type_a_used,
                COUNT(*) FILTER (WHERE reg_type = 'TYPE_B') AS type_b_used
            FROM attendance_regularization_requests
            WHERE employee_id = ?
            AND date_trunc('month', created_at) =
                date_trunc('month', NOW())
        `, employeeID).
        Scan(&counts).Error

    if err != nil {
        return balance, err
    }

    balance.TypeA = RegularizationBalance{
        Used:      counts.TypeAUsed,
        Remaining: 2 - counts.TypeAUsed,
    }

    balance.TypeB = RegularizationBalance{
        Used:      counts.TypeBUsed,
        Remaining: 2 - counts.TypeBUsed,
    }

    return balance, nil
}
