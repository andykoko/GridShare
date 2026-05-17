-- Rollback for initial schema migration
-- Version: 001

DROP TRIGGER IF EXISTS update_points_transactions_updated_at ON points_transactions;
DROP TRIGGER IF EXISTS update_tasks_updated_at ON tasks;
DROP TRIGGER IF EXISTS update_nodes_updated_at ON nodes;
DROP TRIGGER IF EXISTS update_users_updated_at ON users;
DROP FUNCTION IF EXISTS update_updated_at_column();

DROP TABLE IF EXISTS points_transactions;
DROP TABLE IF EXISTS task_results;
DROP TABLE IF EXISTS tasks;
DROP TABLE IF EXISTS nodes;
DROP TABLE IF EXISTS users;
