
INSERT INTO leave_types (
    code,
    name,
    description,
    is_paid,
    annual_quota,
    carry_forward,
    max_carry_forward,
    requires_approval
)
VALUES
('EL', 'Earned Leave', 'Earned leave', TRUE, 12, TRUE, 5, TRUE),
('CL', 'Casual Leave', 'Casual leave', TRUE, 6, FALSE, 0, TRUE),
('SL', 'Sick Leave', 'Sick leave', TRUE, 6, FALSE, 0, TRUE),
('MARRIAGE', 'Marriage Leave', 'Leave for marriage', TRUE, 5, FALSE, 0, TRUE),
('MATERNITY', 'Maternity Leave', 'Maternity leave', TRUE, 180, FALSE, 0, TRUE),
('PATERNITY', 'Paternity Leave', 'Paternity leave', TRUE, 15, FALSE, 0, TRUE),
('BEREAVEMENT', 'Bereavement Leave', 'Leave for family bereavement', TRUE, 3, FALSE, 0, TRUE),
('NATIONAL_HOLIDAY', 'National Holiday', 'National holidays', TRUE, 3, FALSE, 0, FALSE),
('FLOATER', 'Floater Leave', 'Floating holiday leave', TRUE, 2, FALSE, 0, TRUE),
('LOP', 'Loss of Pay', 'Unpaid leave', FALSE, 0, FALSE, 0, TRUE);
