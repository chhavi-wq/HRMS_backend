
package leave

import (
    "time"

    "github.com/google/uuid"
)

type LeaveRequestDTO struct {
    ID             uuid.UUID `db:"id" json:"id"`
    EmployeeID     uuid.UUID `db:"employee_id" json:"employee_id"`
    LeaveTypeID    uuid.UUID `db:"leave_type_id" json:"leave_type_id"`
    FromDate       time.Time `db:"from_date" json:"from_date"`
    ToDate         time.Time `db:"to_date" json:"to_date"`
    Status         string    `db:"status" json:"status"`
    HalfDaySession *string   `db:"half_day_session" json:"half_day_session"`
    Reason         *string   `db:"reason" json:"reason"`
    CreatedAt      time.Time `db:"created_at" json:"created_at"`
    UpdatedAt      time.Time `db:"updated_at" json:"updated_at"`
}
