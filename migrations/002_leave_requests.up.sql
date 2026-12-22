
-- Create leave status ENUM
CREATE TYPE leave_status AS ENUM (
    'PENDING',
    'APPROVED',
    'REJECTED',
    'CANCELLED'
);

-- Create half day session ENUM
CREATE TYPE half_day_session AS ENUM (
    'FIRST_HALF',
    'SECOND_HALF'
);

-- Create leave requests table
CREATE TABLE leave_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    employee_id UUID NOT NULL REFERENCES employees(id),

    leave_type_id UUID NOT NULL REFERENCES leave_types(id),

    from_date DATE NOT NULL,

    to_date DATE NOT NULL,

    status leave_status NOT NULL DEFAULT 'PENDING',

    half_day_session half_day_session,

    reason TEXT,

    created_at TIMESTAMPTZ DEFAULT NOW(),

    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Composite index
CREATE INDEX idx_leave_requests_employee_dates
ON leave_requests (employee_id, from_date, to_date);
