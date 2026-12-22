
CREATE TABLE leave_balances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    employee_id UUID NOT NULL
        REFERENCES employees(id),

    leave_type_id UUID NOT NULL
        REFERENCES leave_types(id),

    year INT NOT NULL,

    total_allocated NUMERIC(5,2) NOT NULL DEFAULT 0,

    used NUMERIC(5,2) NOT NULL DEFAULT 0,

    remaining NUMERIC(5,2) NOT NULL DEFAULT 0,

    carried_forward NUMERIC(5,2) NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ DEFAULT NOW(),

    updated_at TIMESTAMPTZ DEFAULT NOW(),

    UNIQUE (employee_id, leave_type_id, year)
);

-- Composite index
CREATE INDEX idx_leave_balances_employee_type_year
ON leave_balances (employee_id, leave_type_id, year);