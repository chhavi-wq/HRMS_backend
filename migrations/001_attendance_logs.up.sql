
CREATE TYPE attendance_status AS ENUM (
    'PRESENT',
    'WFH',
    'ABSENT',
    'ON_LEAVE',
    'HOLIDAY',
    'WEEKEND',
    'PARTIAL'
);

CREATE TABLE attendance_logs (
    id UUID PRIMARY KEY,
    employee_id UUID NOT NULL REFERENCES employees(id),
    log_date DATE NOT NULL,
    clock_in TIMESTAMPTZ,
    clock_out TIMESTAMPTZ,
    total_hours NUMERIC(5,2),
    status attendance_status,
    is_regularized BOOLEAN DEFAULT FALSE,
    is_exempted BOOLEAN DEFAULT FALSE,

    UNIQUE(employee_id, log_date)
);

CREATE INDEX idx_attendance_employee_date
ON attendance_logs USING BTREE (employee_id, log_date DESC);
