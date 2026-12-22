
CREATE TABLE leave_policy_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    leave_type_id UUID NOT NULL
        REFERENCES leave_types(id),

    old_policy JSONB,

    new_policy JSONB NOT NULL,

    changed_by UUID
        REFERENCES employees(id),

    change_reason TEXT,

    created_at TIMESTAMPTZ DEFAULT NOW()
);
