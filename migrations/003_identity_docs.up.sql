CREATE TABLE employee_identity_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    employee_id UUID NOT NULL
        REFERENCES employees(id) ON DELETE CASCADE,

    doc_type VARCHAR(30) NOT NULL
        CHECK (doc_type IN ('AADHAAR', 'PAN')),

    encrypted_doc_number TEXT NOT NULL,

    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    UNIQUE(employee_id, doc_type)
);

CREATE INDEX idx_identity_docs_employee_id
ON employee_identity_documents(employee_id);