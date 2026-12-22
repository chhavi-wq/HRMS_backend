package attendance

import "time"

type AttendanceDayDTO struct {
    ClockIn    *time.Time `json:"clock_in"`
    ClockOut   *time.Time `json:"clock_out"`
    TotalHours float64    `json:"total_hours"`
    Status     string     `json:"status"`
}

