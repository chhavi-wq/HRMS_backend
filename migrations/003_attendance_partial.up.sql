CREATE TYPE absence_type AS ENUM (
    'LATE_ARRIVAL',
    'EARLY_DEPARTURE',
    'MID_DAY'
)

CREATE TABLE attendance_partial_day_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id UUID NOT NULL REFERENCES employees(id),
    attendance_log_id UUID REFERENCES attendance_logs(id),
    absence_type absence_type NOT NULL,
    absence_start TIME NOT NULL,
    absence_end TIME NOT NULL,
    reason TEXT NOT NULL,
    created_at TIMESTAMPZ DEFAULT NOW(),
    updated_now TIMESTAMPZ DEFAULT NOW()
)