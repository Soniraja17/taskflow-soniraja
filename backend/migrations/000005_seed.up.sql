INSERT INTO users (id, name, email, password_hash) VALUES
  ('00000000-0000-0000-0000-000000000001',
   'Test User',
   'test@example.com',
   '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewdBPj4tbQAhCKWi');

INSERT INTO projects (id, name, description, owner_id) VALUES
  ('00000000-0000-0000-0000-000000000010',
   'Demo Project',
   'Seed project for testing',
   '00000000-0000-0000-0000-000000000001');

INSERT INTO tasks (id, title, status, priority, project_id, assignee_id) VALUES
  ('00000000-0000-0000-0000-000000000100', 'Set up CI/CD pipeline',   'todo',        'high',   '00000000-0000-0000-0000-000000000010', '00000000-0000-0000-0000-000000000001'),
  ('00000000-0000-0000-0000-000000000101', 'Write API documentation', 'in_progress', 'medium', '00000000-0000-0000-0000-000000000010', '00000000-0000-0000-0000-000000000001'),
  ('00000000-0000-0000-0000-000000000102', 'Deploy to staging',       'done',        'low',    '00000000-0000-0000-0000-000000000010', NULL);
