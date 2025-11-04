-- ====================================
-- 版本管理 SQL 指南
-- ====================================

-- ===== 1. 查看所有版本信息 =====
SELECT 
    id,
    version,
    version_code,
    version_name,
    CASE status
        WHEN 1 THEN '正常'
        WHEN 2 THEN '停用'
        WHEN 3 THEN '旧版本'
        ELSE '未知'
    END as status_text,
    new_version_id,
    is_force_update,
    release_date,
    created_at
FROM versions
ORDER BY version_code DESC;


-- ===== 2. 创建新版本（示例：创建 v1.2）=====
INSERT INTO versions (
    version, 
    version_code, 
    version_name, 
    status, 
    description, 
    update_content, 
    download_url, 
    new_version_id,
    is_force_update, 
    release_date,
    created_at,
    updated_at
) VALUES (
    '1.2',                                          -- 版本号
    120,                                            -- 版本代码
    'z-TOOL v1.2',                                  -- 版本名称
    1,                                              -- 状态：1-正常
    'z-TOOL 个人工具箱 v1.2 升级版',                -- 版本描述
    '• 新增版本管理系统\n• 新增版本验证中间件\n• 优化用户体验\n• 修复已知问题',  -- 更新内容
    'https://github.com/yourname/z-tool/releases/download/v1.2/z-tool-v1.2.exe',  -- 下载链接
    0,                                              -- 新版本ID（0表示无）
    false,                                          -- 是否强制更新
    '2025-11-05',                                   -- 发布日期
    NOW(),
    NOW()
);


-- ===== 3. 标记旧版本并指向新版本 =====
-- 步骤 1: 获取新版本的ID
SET @new_version_id = (SELECT id FROM versions WHERE version = '1.2');

-- 步骤 2: 标记 v1.1 为旧版本
UPDATE versions 
SET 
    status = 3,                    -- 状态改为：旧版本
    new_version_id = @new_version_id,  -- 指向新版本
    updated_at = NOW()
WHERE version = '1.1';


-- ===== 4. 设置强制更新 =====
-- 方式 1: 创建新版本时直接设置强制更新
INSERT INTO versions (..., is_force_update, ...) 
VALUES (..., true, ...);

-- 方式 2: 更新现有版本为强制更新
UPDATE versions 
SET is_force_update = true
WHERE version = '1.2';

-- 或者标记旧版本为强制更新
UPDATE versions 
SET is_force_update = true
WHERE version = '1.1' AND status = 3;


-- ===== 5. 停用某个版本 =====
UPDATE versions 
SET 
    status = 2,           -- 状态改为：停用
    updated_at = NOW()
WHERE version = '1.0';


-- ===== 6. 查看版本更新链 =====
-- 查看 v1.1 及其指向的新版本
SELECT 
    v1.version as current_version,
    v1.status as current_status,
    CASE v1.status
        WHEN 1 THEN '正常'
        WHEN 2 THEN '停用'
        WHEN 3 THEN '旧版本'
    END as status_text,
    v1.is_force_update,
    v2.version as new_version,
    v2.version_name as new_version_name,
    v2.download_url as new_download_url
FROM versions v1
LEFT JOIN versions v2 ON v1.new_version_id = v2.id
WHERE v1.version = '1.1';


-- ===== 7. 查询需要强制更新的版本 =====
SELECT 
    v1.version,
    v1.version_name,
    v1.is_force_update as old_force,
    v2.version as new_version,
    v2.is_force_update as new_force
FROM versions v1
LEFT JOIN versions v2 ON v1.new_version_id = v2.id
WHERE v1.status = 3 
  AND (v1.is_force_update = true OR v2.is_force_update = true);


-- ===== 8. 完整示例：发布 v1.3 并强制更新 =====

-- Step 1: 创建 v1.3 版本
INSERT INTO versions (
    version, version_code, version_name, status,
    description, update_content, download_url,
    new_version_id, is_force_update, release_date,
    created_at, updated_at
) VALUES (
    '1.3',
    130,
    'z-TOOL v1.3',
    1,
    'z-TOOL 个人工具箱 v1.3 重要安全更新',
    '• 修复重要安全漏洞\n• 新增数据加密功能\n• 性能优化\n• 强制更新说明',
    'https://github.com/yourname/z-tool/releases/download/v1.3/z-tool-v1.3.exe',
    0,
    true,  -- 设置为强制更新
    '2025-11-06',
    NOW(),
    NOW()
);

-- Step 2: 获取 v1.3 的ID
SET @v13_id = LAST_INSERT_ID();

-- Step 3: 标记 v1.2 为旧版本（强制更新）
UPDATE versions 
SET 
    status = 3,
    new_version_id = @v13_id,
    is_force_update = true,  -- 旧版本也标记强制更新
    updated_at = NOW()
WHERE version = '1.2';

-- Step 4: 同时标记 v1.1（如果还有用户在用）
UPDATE versions 
SET 
    status = 3,
    new_version_id = @v13_id,
    is_force_update = true,
    updated_at = NOW()
WHERE version = '1.1';


-- ===== 9. 查看当前生效的版本 =====
SELECT * FROM versions WHERE status = 1 ORDER BY version_code DESC LIMIT 1;


-- ===== 10. 清理测试数据 =====
-- 注意：谨慎使用，会删除所有版本数据
-- DELETE FROM versions;


-- ===== 11. 重置为初始状态（v1.1 正常）=====
UPDATE versions SET status = 1, new_version_id = 0, is_force_update = false WHERE version = '1.1';
DELETE FROM versions WHERE version != '1.1';



