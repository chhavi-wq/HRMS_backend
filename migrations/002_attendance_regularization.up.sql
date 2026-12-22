CREATE TYPE reg_type AS ENUM (
    'TYPE_A',
    'TYPE_B'
);

CREATE TYPE reg_status AS ENUM (
    'PENDING_RM',
    'PENDING_DLM',
    'APPROVED',
    'REJECTED'
);

CREATE TABLE attendance_regularization_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    employee_id UUID NOT NULL REFERENCES employees(id),

    attendance_log_id UUID REFERENCES attendance_logs(id),

    request_date DATE NOT NULL DEFAULT CURRENT_DATE,

    reg_type reg_type NOT NULL,

    reg_status reg_status NOT NULL DEFAULT 'PENDING_RM',

    reason TEXT,

    created_at TIMESTAMPTZ DEFAULT NOW(),

    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_regularization_employee_date
ON attendance_regularization_requests USING BTREE (
    employee_id,
    request_date
);