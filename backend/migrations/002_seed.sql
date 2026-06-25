INSERT INTO employees (name, email, department) VALUES
    ('Alex Rivera', 'alex.rivera@example.com', 'Engineering'),
    ('Jordan Lee', 'jordan.lee@example.com', 'Design'),
    ('Sam Patel', 'sam.patel@example.com', 'Operations'),
    ('Taylor Kim', 'taylor.kim@example.com', 'Finance');

INSERT INTO assets (asset_type, model, serial_number, asset_tag, status, `condition`, notes) VALUES
    ('laptop', 'MacBook Pro 14"', 'MBP-2024-001', 'AT-1001', 'available', 'new', 'M3 Pro, 32GB RAM'),
    ('laptop', 'ThinkPad X1 Carbon', 'TPX-2023-014', 'AT-1002', 'available', 'good', 'Engineering pool laptop'),
    ('monitor', 'Dell U2723QE', 'DELL-U27-009', 'AT-2001', 'available', 'good', '4K USB-C monitor'),
    ('phone', 'iPhone 15 Pro', 'IPH-15P-003', 'AT-3001', 'assigned', 'good', 'Company mobile'),
    ('license', 'JetBrains All Products', 'JET-ALL-2026', 'AT-4001', 'assigned', 'new', 'Annual subscription'),
    ('peripheral', 'Logitech MX Keys', 'LOG-MX-221', 'AT-5001', 'maintenance', 'fair', 'Sticky shift key');

INSERT INTO assignments (asset_id, employee_id, assigned_at, returned_at, return_condition, notes)
SELECT a.id, e.id, '2026-06-01 09:00:00', NULL, NULL, 'Mobile device for field work'
FROM assets a
JOIN employees e ON e.email = 'sam.patel@example.com'
WHERE a.asset_tag = 'AT-3001';

INSERT INTO assignments (asset_id, employee_id, assigned_at, returned_at, return_condition, notes)
SELECT a.id, e.id, '2026-05-15 10:30:00', NULL, NULL, 'Developer tooling license'
FROM assets a
JOIN employees e ON e.email = 'alex.rivera@example.com'
WHERE a.asset_tag = 'AT-4001';

INSERT INTO audit_logs (entity_type, entity_id, action, actor, before_state, after_state, created_at) VALUES
    ('asset', 4, 'assign', 'admin@example.com',
     JSON_OBJECT('status', 'available'),
     JSON_OBJECT('status', 'assigned', 'employee', 'sam.patel@example.com'),
     '2026-06-01 09:00:00'),
    ('asset', 5, 'assign', 'admin@example.com',
     JSON_OBJECT('status', 'available'),
     JSON_OBJECT('status', 'assigned', 'employee', 'alex.rivera@example.com'),
     '2026-05-15 10:30:00');
