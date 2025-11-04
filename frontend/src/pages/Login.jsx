import { useState, useEffect, useCallback, useMemo } from 'react';
import { Form, Input, Button, Checkbox, message, Tabs, Image, Spin } from 'antd';
import { UserOutlined, LockOutlined, MailOutlined, PhoneOutlined, ReloadOutlined, LoadingOutlined } from '@ant-design/icons';
import { Login as LoginAPI, Register, GetCaptcha, GetCurrentUser, GetLoginBackground, GetDevMode, ToggleDevMode } from '../../wailsjs/go/main/App';
import { generateMachineCode } from '../utils/machineCode';
import ForgotPassword from './ForgotPassword';
import './Login.css';

const { TabPane } = Tabs;

function Login({ onLoginSuccess }) {
    const [loading, setLoading] = useState(false);
    const [autoLoginLoading, setAutoLoginLoading] = useState(true);
    const [loginCaptcha, setLoginCaptcha] = useState({ id: '', img: '' });
    const [registerCaptcha, setRegisterCaptcha] = useState({ id: '', img: '' });
    const [showForgotPassword, setShowForgotPassword] = useState(false);
    const [loginBg, setLoginBg] = useState({ 
        type: 'gradient', 
        color1: '#667eea', 
        color2: '#764ba2', 
        url: '',
        _refreshTime: Date.now() // 初始化时间戳，确保背景能正常刷新
    });
    const [devModeClickCount, setDevModeClickCount] = useState(0);
    const [devModeEnabled, setDevModeEnabled] = useState(false);

    // 启动时检查自动登录
    useEffect(() => {
        checkAutoLogin();
        loadDevModeStatus();
    }, []);

    // 加载开发者模式状态
    const loadDevModeStatus = async () => {
        try {
            // 检查 GetDevMode 是否可用
            if (typeof GetDevMode === 'function') {
                const result = await GetDevMode();
                if (result && result.success) {
                    setDevModeEnabled(result.enabled);
                }
            }
        } catch (error) {
            // 静默失败，开发者模式功能是可选的
            console.debug('开发者模式不可用:', error);
        }
    };

    // 处理开发者模式触发（快捷键 Ctrl+Shift+D 或连续点击底部链接5次）
    const handleDevModeTrigger = useCallback(async () => {
        // 检查 ToggleDevMode 是否可用
        if (typeof ToggleDevMode !== 'function') {
            console.debug('开发者模式功能不可用');
            return;
        }
        
        // 直接切换开发者模式（快捷键触发）
        try {
            const result = await ToggleDevMode();
            if (result && result.success) {
                setDevModeEnabled(result.enabled);
                message.success(result.message);
            } else {
                message.error(result?.message || '切换开发者模式失败');
            }
        } catch (error) {
            message.error('切换开发者模式失败: ' + (error.message || error));
        }
    }, []);

    // 添加快捷键监听（Ctrl+Shift+D 触发开发者模式）
    useEffect(() => {
        const handleKeyDown = (e) => {
            // Ctrl+Shift+D
            if (e.ctrlKey && e.shiftKey && (e.key === 'D' || e.key === 'd')) {
                e.preventDefault();
                handleDevModeTrigger();
            }
        };

        window.addEventListener('keydown', handleKeyDown);
        return () => {
            window.removeEventListener('keydown', handleKeyDown);
        };
    }, [handleDevModeTrigger]);

    // 处理连续点击触发（用于鼠标点击）
    const handleDevModeClick = async () => {
        // 检查 ToggleDevMode 是否可用
        if (typeof ToggleDevMode !== 'function') {
            console.debug('开发者模式功能不可用');
            return;
        }
        
        const newCount = devModeClickCount + 1;
        setDevModeClickCount(newCount);
        
        if (newCount >= 5) {
            // 连续点击5次后启用/切换开发者模式
            try {
                const result = await ToggleDevMode();
                if (result && result.success) {
                    setDevModeEnabled(result.enabled);
                    message.success(result.message);
                    setDevModeClickCount(0);
                } else {
                    message.error(result?.message || '切换开发者模式失败');
                }
            } catch (error) {
                message.error('切换开发者模式失败: ' + (error.message || error));
            }
        } else {
            // 重置计数（5秒后）
            setTimeout(() => {
                setDevModeClickCount(0);
            }, 5000);
        }
    };

    // 页面进入时刷新一次，然后每10秒自动刷新（验证码和背景配置）
    useEffect(() => {
        // 只在自动登录检查完成后开始刷新
        if (autoLoginLoading) {
            return;
        }

        console.log('🔄 ============================================');
        console.log('🔄 用户打开软件后，进入登录界面');
        console.log('🔄 开始刷新机制：首次刷新 + 每10秒定时刷新');
        console.log('🔄 ============================================');
        
        // 用户打开软件后首次刷新（延迟500ms确保页面完全渲染）
        const initialRefresh = setTimeout(() => {
            console.log('🔄 [首次刷新] 用户打开软件后首次刷新验证码和背景配置...');
            console.log('🔄 [首次刷新] 执行时间:', new Date().toLocaleTimeString());
            loadLoginCaptcha();
            loadLoginBackground();
            console.log('🔄 [首次刷新] 刷新完成');
        }, 500);

        // 设置每10秒刷新一次的定时器
        // 注意：首次刷新在500ms后执行，定时器从设置时开始计时，所以第一次定时刷新会在10秒后执行
        const refreshInterval = setInterval(() => {
            console.log('🔄 [定时刷新] 每10秒自动刷新登录界面数据...');
            console.log('🔄 [定时刷新] 执行时间:', new Date().toLocaleTimeString());
            
            // 刷新登录验证码
            loadLoginCaptcha();
            
            // 刷新登录背景配置
            loadLoginBackground();
            
            console.log('🔄 [定时刷新] 刷新完成');
        }, 10000); // 每10秒（10000毫秒）刷新一次

        return () => {
            clearTimeout(initialRefresh);
            clearInterval(refreshInterval);
            console.log('🔄 停止刷新机制');
        };
    }, [autoLoginLoading]); // 依赖 autoLoginLoading，确保在自动登录检查完成后开始


    // 加载登录背景配置
    const loadLoginBackground = async () => {
        try {
            console.log('🔄 开始加载登录背景配置...');
            const result = await GetLoginBackground();
            console.log('✅ 获取登录背景配置结果:', result);
            
            if (result) {
                const bgConfig = {
                    type: result.type || 'gradient',
                    url: result.url || '',
                    color1: result.color1 || '#667eea',
                    color2: result.color2 || '#764ba2',
                    // 添加时间戳确保每次都是新对象，强制触发更新
                    _refreshTime: Date.now(),
                };
                console.log('✅ 设置登录背景配置:', bgConfig);
                console.log('✅ 背景类型:', bgConfig.type);
                console.log('✅ 背景颜色1:', bgConfig.color1);
                console.log('✅ 背景颜色2:', bgConfig.color2);
                console.log('✅ 背景URL:', bgConfig.url || '(无)');
                console.log('✅ 刷新时间戳:', bgConfig._refreshTime);
                
                // 强制更新背景配置（总是更新以确保刷新生效）
                // 使用函数式更新确保状态更新
                setLoginBg(prevBg => {
                    // 即使配置相同，也返回新对象以触发重新渲染
                    const newBg = { ...bgConfig };
                    console.log('🔄 对比背景配置变化:');
                    console.log('  旧配置:', prevBg);
                    console.log('  新配置:', newBg);
                    console.log('  是否相同:', JSON.stringify(prevBg) === JSON.stringify(newBg));
                    return newBg;
                });
                console.log('✅ 背景配置状态已更新，将触发重新渲染');
            } else {
                console.warn('⚠️  获取登录背景配置为空，使用默认配置');
            }
        } catch (error) {
            console.error('❌ 加载登录背景失败:', error);
            // 使用默认配置
        }
    };

    // 检查自动登录
    const checkAutoLogin = async () => {
        try {
            const sessionId = localStorage.getItem('sessionId');
            
            if (!sessionId) {
                // 没有保存的 session，显示登录页面
                setAutoLoginLoading(false);
                return;
            }

            // 验证 session 是否有效
            const result = await GetCurrentUser(sessionId);
            
            if (result.success && result.data) {
                // Session 有效，自动登录
                message.success('欢迎回来！自动登录成功');
                localStorage.setItem('userInfo', JSON.stringify(result.data));
                
                if (onLoginSuccess) {
                    onLoginSuccess(result.data);
                }
            } else {
                // Session 已过期，清除本地存储
                localStorage.removeItem('sessionId');
                localStorage.removeItem('userInfo');
                setAutoLoginLoading(false);
            }
        } catch (error) {
            console.error('自动登录检查失败:', error);
            // 出错时清除本地存储
            localStorage.removeItem('sessionId');
            localStorage.removeItem('userInfo');
            setAutoLoginLoading(false);
        }
    };

    // 获取登录验证码
    const loadLoginCaptcha = async () => {
        try {
            const result = await GetCaptcha();
            console.log('获取登录验证码结果:', result);
            if (result.success) {
                const captchaImg = result.captchaImg || result.captcha_img;
                const captchaId = result.captchaId || result.captcha_id;
                
                if (captchaImg && captchaId) {
                    setLoginCaptcha({
                        id: captchaId,
                        img: captchaImg,
                    });
                } else {
                    console.error('验证码数据不完整:', result);
                    message.error('获取验证码失败：数据不完整');
                }
            } else {
                console.error('获取验证码失败:', result.message || result.error);
                message.error(result.message || '获取验证码失败');
            }
        } catch (error) {
            console.error('获取验证码异常:', error);
            message.error('获取验证码失败: ' + (error.message || error));
        }
    };

    // 获取注册验证码
    const loadRegisterCaptcha = async () => {
        try {
            const result = await GetCaptcha();
            console.log('获取注册验证码结果:', result);
            if (result.success) {
                const captchaImg = result.captchaImg || result.captcha_img;
                const captchaId = result.captchaId || result.captcha_id;
                
                if (captchaImg && captchaId) {
                    setRegisterCaptcha({
                        id: captchaId,
                        img: captchaImg,
                    });
                } else {
                    console.error('验证码数据不完整:', result);
                    message.error('获取验证码失败：数据不完整');
                }
            } else {
                console.error('获取验证码失败:', result.message || result.error);
                message.error(result.message || '获取验证码失败');
            }
        } catch (error) {
            console.error('获取验证码异常:', error);
            message.error('获取验证码失败: ' + (error.message || error));
        }
    };

    // 登录表单提交
    const onLoginFinish = async (values) => {
        setLoading(true);
        try {
            const result = await LoginAPI({
                account: values.account,
                password: values.password,
                remember: values.remember || false,
                captcha: values.captcha,
                captcha_id: loginCaptcha.id,
            });

            if (result.success) {
                message.success(result.message);
                // 保存 sessionId
                localStorage.setItem('sessionId', result.sessionId);
                localStorage.setItem('userInfo', JSON.stringify(result.data));
                if (onLoginSuccess) {
                    onLoginSuccess(result.data);
                }
            } else {
                message.error(result.message);
                // 验证失败后刷新验证码
                loadLoginCaptcha();
            }
        } catch (error) {
            message.error('登录失败: ' + error);
            loadLoginCaptcha();
        } finally {
            setLoading(false);
        }
    };

    // 注册表单提交
    const onRegisterFinish = async (values) => {
        setLoading(true);
        try {
            // 生成机器码
            const machineCode = generateMachineCode();
            
            const result = await Register({
                username: values.username,
                password: values.password,
                email: values.email,
                phone: values.phone || '',
                machine_code: machineCode,
                captcha: values.captcha,
                captcha_id: registerCaptcha.id,
            });

            if (result.success) {
                message.success('注册成功！请登录');
                // 切换到登录标签页
                document.querySelector('.ant-tabs-tab:first-child').click();
                loadLoginCaptcha();
            } else {
                message.error(result.message);
                loadRegisterCaptcha();
            }
        } catch (error) {
            message.error('注册失败: ' + error);
            loadRegisterCaptcha();
        } finally {
            setLoading(false);
        }
    };

    // Tab 切换时加载对应验证码
    const handleTabChange = (key) => {
        if (key === 'login') {
            loadLoginCaptcha();
        } else {
            loadRegisterCaptcha();
        }
    };

    // 获取背景样式（使用 useMemo 确保样式更新）
    const backgroundStyle = useMemo(() => {
        console.log('🎨 计算背景样式，当前配置:', loginBg);
        console.log('🎨 刷新时间戳:', loginBg._refreshTime);
        
        switch (loginBg.type) {
            case 'image':
                const imageStyle = {
                    backgroundImage: `url(${loginBg.url})`,
                    backgroundSize: 'cover',
                    backgroundPosition: 'center',
                    backgroundRepeat: 'no-repeat',
                };
                console.log('🎨 图片背景样式:', imageStyle);
                return imageStyle;
            case 'video':
                const videoStyle = {
                    position: 'relative',
                    overflow: 'hidden',
                };
                console.log('🎨 视频背景样式:', videoStyle);
                return videoStyle;
            case 'gradient':
            default:
                const gradientStyle = {
                    background: `linear-gradient(135deg, ${loginBg.color1} 0%, ${loginBg.color2} 100%)`,
                };
                console.log('🎨 渐变背景样式:', gradientStyle);
                console.log('🎨 渐变颜色:', loginBg.color1, '->', loginBg.color2);
                return gradientStyle;
        }
    }, [loginBg.type, loginBg.color1, loginBg.color2, loginBg.url, loginBg._refreshTime]);

    // 自动登录加载中
    if (autoLoginLoading) {
        return (
            <div className="login-container" style={backgroundStyle}>
                <div className="login-box" style={{ 
                    display: 'flex', 
                    flexDirection: 'column', 
                    alignItems: 'center', 
                    justifyContent: 'center',
                    minHeight: '300px',
                    background: 'white',
                    borderRadius: '16px',
                    padding: '40px'
                }}>
                    <Spin 
                        indicator={<LoadingOutlined style={{ fontSize: 48 }} spin />} 
                        size="large" 
                    />
                    <p style={{ marginTop: 24, fontSize: 16, color: '#666' }}>
                        正在验证登录状态...
                    </p>
                </div>
            </div>
        );
    }

    // 如果显示忘记密码页面
    if (showForgotPassword) {
        return <ForgotPassword onBack={() => setShowForgotPassword(false)} />;
    }

    return (
        <div className="login-container" style={backgroundStyle}>
            {/* 视频背景 */}
            {loginBg.type === 'video' && loginBg.url && (
                <video
                    autoPlay
                    loop
                    muted
                    playsInline
                    style={{
                        position: 'absolute',
                        top: 0,
                        left: 0,
                        width: '100%',
                        height: '100%',
                        objectFit: 'cover',
                        zIndex: 0,
                    }}
                >
                    <source src={loginBg.url} type="video/mp4" />
                </video>
            )}
            <div className="login-box" style={{ position: 'relative', zIndex: 1 }}>
                <div className="login-logo">
                    <h1>z-TOOL</h1>
                    <p>个人工具箱</p>
                </div>

                <Tabs defaultActiveKey="login" centered onChange={handleTabChange}>
                    <TabPane tab="登 录" key="login">
                        <Form
                            name="login"
                            onFinish={onLoginFinish}
                            autoComplete="off"
                            size="large"
                        >
                            <Form.Item
                                name="account"
                                rules={[{ required: true, message: '请输入用户名/邮箱/手机号' }]}
                            >
                                <Input
                                    prefix={<UserOutlined />}
                                    placeholder="用户名"
                                />
                            </Form.Item>

                            <Form.Item
                                name="password"
                                rules={[{ required: true, message: '请输入密码' }]}
                            >
                                <Input.Password
                                    prefix={<LockOutlined />}
                                    placeholder="密码"
                                />
                            </Form.Item>

                            <Form.Item>
                                <div style={{ display: 'flex', gap: '10px', alignItems: 'flex-start' }}>
                                    <Form.Item
                                        name="captcha"
                                        noStyle
                                        rules={[{ required: true, message: '请输入验证码' }]}
                                    >
                                        <Input
                                            placeholder="验证码"
                                            style={{ flex: 1 }}
                                            maxLength={4}
                                        />
                                    </Form.Item>
                                    <div
                                        onClick={loadLoginCaptcha}
                                        style={{
                                            cursor: 'pointer',
                                            height: '40px',
                                            minWidth: '120px',
                                            border: '1px solid #d9d9d9',
                                            borderRadius: '8px',
                                            overflow: 'hidden',
                                            display: 'flex',
                                            alignItems: 'center',
                                            justifyContent: 'center',
                                            background: '#f5f5f5',
                                        }}
                                    >
                                        {loginCaptcha.img ? (
                                            <img
                                                src={loginCaptcha.img}
                                                alt="验证码"
                                                style={{ width: '100%', height: '100%', objectFit: 'contain' }}
                                            />
                                        ) : (
                                            <ReloadOutlined style={{ fontSize: '20px', color: '#999' }} />
                                        )}
                                    </div>
                                </div>
                            </Form.Item>

                            <Form.Item>
                                <div className="login-options">
                                    <Form.Item name="remember" valuePropName="checked" noStyle>
                                        <Checkbox>记住密码</Checkbox>
                                    </Form.Item>
                                    <a href="#" className="forgot-password" onClick={(e) => { e.preventDefault(); setShowForgotPassword(true); }}>忘记密码</a>
                                </div>
                            </Form.Item>

                            <Form.Item>
                                <Button type="primary" htmlType="submit" loading={loading} block>
                                    登 录
                                </Button>
                            </Form.Item>

                            <div className="login-footer">
                                <a href="#" onClick={(e) => { e.preventDefault(); handleDevModeClick(); }}>创建账号</a>
                                <span className="divider">|</span>
                                <a href="#" onClick={(e) => { e.preventDefault(); handleDevModeClick(); }}>其他帮助</a>
                                {devModeEnabled && (
                                    <span style={{ marginLeft: 8, color: '#fa8c16', fontSize: 12 }}>
                                        🔧 开发者模式
                                    </span>
                                )}
                            </div>
                        </Form>
                    </TabPane>

                    <TabPane tab="注 册" key="register">
                        <Form
                            name="register"
                            onFinish={onRegisterFinish}
                            autoComplete="off"
                            size="large"
                        >
                            <Form.Item
                                name="username"
                                rules={[
                                    { required: true, message: '请输入用户名' },
                                    { min: 3, max: 20, message: '用户名长度为 3-20 个字符' },
                                ]}
                            >
                                <Input
                                    prefix={<UserOutlined />}
                                    placeholder="用户名 (3-20字符)"
                                />
                            </Form.Item>

                            <Form.Item
                                name="email"
                                rules={[
                                    { required: true, message: '请输入邮箱' },
                                    { type: 'email', message: '请输入有效的邮箱地址' },
                                ]}
                            >
                                <Input
                                    prefix={<MailOutlined />}
                                    placeholder="邮箱"
                                />
                            </Form.Item>

                            <Form.Item
                                name="phone"
                                rules={[
                                    { len: 11, message: '请输入 11 位手机号' },
                                ]}
                            >
                                <Input
                                    prefix={<PhoneOutlined />}
                                    placeholder="手机号 (可选)"
                                />
                            </Form.Item>

                            <Form.Item
                                name="password"
                                rules={[
                                    { required: true, message: '请输入密码' },
                                    { min: 8, max: 50, message: '密码长度为 8-50 个字符' },
                                ]}
                            >
                                <Input.Password
                                    prefix={<LockOutlined />}
                                    placeholder="密码 (8-50字符)"
                                />
                            </Form.Item>

                            <Form.Item
                                name="confirmPassword"
                                dependencies={['password']}
                                rules={[
                                    { required: true, message: '请确认密码' },
                                    ({ getFieldValue }) => ({
                                        validator(_, value) {
                                            if (!value || getFieldValue('password') === value) {
                                                return Promise.resolve();
                                            }
                                            return Promise.reject(new Error('两次输入的密码不一致'));
                                        },
                                    }),
                                ]}
                            >
                                <Input.Password
                                    prefix={<LockOutlined />}
                                    placeholder="确认密码"
                                />
                            </Form.Item>

                            <Form.Item>
                                <div style={{ display: 'flex', gap: '10px', alignItems: 'flex-start' }}>
                                    <Form.Item
                                        name="captcha"
                                        noStyle
                                        rules={[{ required: true, message: '请输入验证码' }]}
                                    >
                                        <Input
                                            placeholder="验证码"
                                            style={{ flex: 1 }}
                                            maxLength={4}
                                        />
                                    </Form.Item>
                                    <div
                                        onClick={loadRegisterCaptcha}
                                        style={{
                                            cursor: 'pointer',
                                            height: '40px',
                                            minWidth: '120px',
                                            border: '1px solid #d9d9d9',
                                            borderRadius: '8px',
                                            overflow: 'hidden',
                                            display: 'flex',
                                            alignItems: 'center',
                                            justifyContent: 'center',
                                            background: '#f5f5f5',
                                        }}
                                    >
                                        {registerCaptcha.img ? (
                                            <img
                                                src={registerCaptcha.img}
                                                alt="验证码"
                                                style={{ width: '100%', height: '100%', objectFit: 'contain' }}
                                            />
                                        ) : (
                                            <ReloadOutlined style={{ fontSize: '20px', color: '#999' }} />
                                        )}
                                    </div>
                                </div>
                            </Form.Item>

                            <Form.Item>
                                <Button type="primary" htmlType="submit" loading={loading} block>
                                    注 册
                                </Button>
                            </Form.Item>
                        </Form>
                    </TabPane>
                </Tabs>
            </div>
        </div>
    );
}

export default Login;

