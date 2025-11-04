-- 查看所有表的字段注释
-- 执行这些SQL可以查看数据库中的字段注释

-- 1. 查看 users 表结构和注释
SHOW FULL COLUMNS FROM users;

-- 2. 查看 verification_codes 表结构和注释
SHOW FULL COLUMNS FROM verification_codes;

-- 3. 查看 login_logs 表结构和注释
SHOW FULL COLUMNS FROM login_logs;

-- 4. 查看 password_reset_requests 表结构和注释
SHOW FULL COLUMNS FROM password_reset_requests;

-- 5. 查看 password_reset_logs 表结构和注释
SHOW FULL COLUMNS FROM password_reset_logs;

-- 或者使用以下命令查看完整的建表语句（包含注释）
-- SHOW CREATE TABLE users;
-- SHOW CREATE TABLE verification_codes;
-- SHOW CREATE TABLE login_logs;
-- SHOW CREATE TABLE password_reset_requests;
-- SHOW CREATE TABLE password_reset_logs;



