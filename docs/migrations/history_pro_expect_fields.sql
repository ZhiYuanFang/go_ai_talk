-- =============================================================================
-- history 表：Pro 预计字段 pro_expect_*（手工复制到 MySQL 执行；进程启动也会幂等补列）
-- 库：生产 ai_voice_history / 测试 ai_voice_history_test
-- 表：history
-- 应用进程：history-service（HISTORY_DB_LINK → GoFrame database.default）
--
-- 执行前请备份。若某列已存在会报 Duplicate column name，跳过该条即可。
-- =============================================================================

ALTER TABLE history
  ADD COLUMN pro_expect_start_time BIGINT NULL COMMENT 'Pro 预计开始时间 unix 秒' AFTER expect_amount;

ALTER TABLE history
  ADD COLUMN pro_expect_end_time BIGINT NULL COMMENT 'Pro 预计结束时间 unix 秒' AFTER pro_expect_start_time;

ALTER TABLE history
  ADD COLUMN pro_expect_amount DOUBLE NULL COMMENT 'Pro 预计数量（浮点）' AFTER pro_expect_end_time;

-- 确认：
--   SHOW COLUMNS FROM history LIKE 'pro_expect_%';
