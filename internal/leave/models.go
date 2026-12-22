
package leave

import "time"

type LeaveType struct {
    ID               *string    `gorm:"column:id;primaryKey"`
    Code             *string    `gorm:"column:code"`
    Name             *string    `gorm:"column:name"`
    Description      *string    `gorm:"column:description"`
    IsPaid           *bool      `gorm:"column:is_paid"`
    AnnualQuota      *float64   `gorm:"column:annual_quota"`
    CarryForward     *bool      `gorm:"column:carry_forward"`
    MaxCarryForward  *float64   `gorm:"column:max_carry_forward"`
    RequiresApproval *bool      `gorm:"column:requires_approval"`
    CreatedAt        time.Time  `gorm:"column:created_at"`
    UpdatedAt        time.Time  `gorm:"column:updated_at"`
}

func (LeaveType) TableName() string {
    return "leave_types"
}
