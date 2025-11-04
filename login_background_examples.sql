-- ====================================
-- 登录界面背景配置示例
-- ====================================

-- ===== 1. 默认渐变背景（当前）=====
UPDATE versions 
SET 
    login_bg_type = 'gradient',
    login_bg_url = '',
    login_bg_color1 = '#667eea',
    login_bg_color2 = '#764ba2'
WHERE version = '1.1';


-- ===== 2. 自定义渐变颜色 =====

-- 蓝紫渐变
UPDATE versions 
SET 
    login_bg_type = 'gradient',
    login_bg_color1 = '#4facfe',
    login_bg_color2 = '#00f2fe'
WHERE version = '1.1';

-- 橙红渐变
UPDATE versions 
SET 
    login_bg_type = 'gradient',
    login_bg_color1 = '#fa709a',
    login_bg_color2 = '#fee140'
WHERE version = '1.1';

-- 绿色渐变
UPDATE versions 
SET 
    login_bg_type = 'gradient',
    login_bg_color1 = '#30cfd0',
    login_bg_color2 = '#330867'
WHERE version = '1.1';

-- 粉紫渐变
UPDATE versions 
SET 
    login_bg_type = 'gradient',
    login_bg_color1 = '#a8edea',
    login_bg_color2 = '#fed6e3'
WHERE version = '1.1';


-- ===== 3. 图片背景 =====

-- 使用在线图片
UPDATE versions 
SET 
    login_bg_type = 'image',
    login_bg_url = 'https://images.unsplash.com/photo-1557683316-973673baf926?w=1920'
WHERE version = '1.1';

-- 使用本地图片（需要将图片放到 frontend/src/assets/images/ 目录）
UPDATE versions 
SET 
    login_bg_type = 'image',
    login_bg_url = '/src/assets/images/login-bg.jpg'
WHERE version = '1.1';


-- ===== 4. 视频背景 =====

-- 使用在线视频
UPDATE versions 
SET 
    login_bg_type = 'video',
    login_bg_url = 'https://example.com/videos/background.mp4'
WHERE version = '1.1';

-- 使用本地视频（需要将视频放到 frontend/src/assets/videos/ 目录）
UPDATE versions 
SET 
    login_bg_type = 'video',
    login_bg_url = '/src/assets/videos/login-bg.mp4'
WHERE version = '1.1';


-- ===== 5. 查看当前配置 =====
SELECT 
    version,
    login_bg_type as '背景类型',
    login_bg_url as '背景URL',
    login_bg_color1 as '渐变色1',
    login_bg_color2 as '渐变色2'
FROM versions 
WHERE version = '1.1';


-- ===== 6. 不同版本使用不同背景 =====

-- v1.1 使用紫色渐变
UPDATE versions 
SET login_bg_type = 'gradient', login_bg_color1 = '#667eea', login_bg_color2 = '#764ba2'
WHERE version = '1.1';

-- v1.2 使用蓝色渐变
UPDATE versions 
SET login_bg_type = 'gradient', login_bg_color1 = '#4facfe', login_bg_color2 = '#00f2fe'
WHERE version = '1.2';

-- v1.3 使用图片背景
UPDATE versions 
SET login_bg_type = 'image', login_bg_url = 'https://images.unsplash.com/photo-1557683316-973673baf926'
WHERE version = '1.3';


-- ===== 7. 推荐的渐变色组合 =====

-- 科技蓝
-- color1: #667eea, color2: #764ba2

-- 清新蓝
-- color1: #4facfe, color2: #00f2fe

-- 暖橙色
-- color1: #f093fb, color2: #f5576c

-- 深空蓝
-- color1: #0f2027, color2: #2c5364

-- 薄荷绿
-- color1: #56ab2f, color2: #a8e063

-- 日落橙
-- color1: #ff512f, color2: #dd2476

-- 紫罗兰
-- color1: #654ea3, color2: #eaafc8

-- 极光绿
-- color1: #00c9ff, color2: #92fe9d


-- ===== 8. 测试不同背景类型 =====

-- 测试图片背景（推荐高质量图片）
UPDATE versions 
SET 
    login_bg_type = 'image',
    login_bg_url = 'https://picsum.photos/1920/1080'  -- 随机图片
WHERE version = '1.1';

-- 恢复默认渐变
UPDATE versions 
SET 
    login_bg_type = 'gradient',
    login_bg_url = '',
    login_bg_color1 = '#667eea',
    login_bg_color2 = '#764ba2'
WHERE version = '1.1';



