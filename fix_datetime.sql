-- Fix existing invalid datetime values in the users table
-- Run this SQL script before restarting your application

-- Set locked_until to NULL for invalid datetime values
UPDATE users 
SET locked_until = NULL 
WHERE locked_until = '0000-00-00 00:00:00' OR locked_until < '1000-01-01 00:00:00';

-- Set last_login_at to NULL for invalid datetime values
UPDATE users 
SET last_login_at = NULL 
WHERE last_login_at = '0000-00-00 00:00:00' OR last_login_at < '1000-01-01 00:00:00';

-- Verify the changes
SELECT id, username, locked_until, last_login_at FROM users;



