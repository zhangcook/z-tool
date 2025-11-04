import { useState, useEffect } from 'react';
import { Form, Input, Button, message, Steps, Card, Radio } from 'antd';
import { UserOutlined, MailOutlined, PhoneOutlined, LockOutlined, ReloadOutlined, SafetyOutlined } from '@ant-design/icons';
import { RequestPasswordReset, VerifyContactAndResetPassword, CheckResetRequestStatus, SetPasswordAfterApproval, GetCaptcha, GetLoginBackground } from '../../wailsjs/go/main/App';
import { generateMachineCode } from '../utils/machineCode';
import './ForgotPassword.css';

const { Step } = Steps;

function ForgotPassword({ onBack }) {
    const [current, setCurrent] = useState(0);
    const [loading, setLoading] = useState(false);
    const [resetMethod, setResetMethod] = useState('admin'); // 'admin' 或 'contact'
    const [contactType, setContactType] = useState('email'); // 'email' 或 'phone'
    const [captcha, setCaptcha] = useState({ id: '', img: '' });
    const [requestStatus, setRequestStatus] = useState(null); // 申请状态
    const [loginBg, setLoginBg] = useState({ type: 'gradient', color1: '#667eea', color2: '#764ba2', url: '' });

    // 加载登录背景配置
    useEffect(() => {
        loadLoginBackground();
    }, []);

    const loadLoginBackground = async () => {
        try {
            const result = await GetLoginBackground();
            if (result) {
                setLoginBg({
                    type: result.type || 'gradient',
                    url: result.url || '',
                    color1: result.color1 || '#667eea',
                    color2: result.color2 || '#764ba2',
                });
            }
        } catch (error) {
            console.error('加载登录背景失败:', error);
        }
    };

    // 获取验证码
    const loadCaptcha = async () => {
        try {
            const result = await GetCaptcha();
            if (result.success) {
                setCaptcha({
                    id: result.captchaId,
                    img: result.captchaImg,
                });
            }
        } catch (error) {
            message.error('获取验证码失败');
        }
    };

    // 初始化加载验证码
    useState(() => {
        loadCaptcha();
    }, []);

    // 步骤 1：选择重置方式
    const handleMethodSelect = (method) => {
        setResetMethod(method);
        setCurrent(1);
        loadCaptcha();
    };

    // 查询申请状态
    const handleCheckStatus = async (values) => {
        setLoading(true);
        try {
            const result = await CheckResetRequestStatus({
                account: values.account,
                captcha: values.captcha,
                captcha_id: captcha.id,
            });

            if (result.success) {
                setRequestStatus(result.data);
                if (result.data.can_reset) {
                    // 可以重置密码，跳转到设置密码页面
                    setCurrent(1);
                    message.success('管理员已批准您的申请，请设置新密码');
                } else {
                    message.info(`申请状态：${result.data.status_text}`);
                }
            } else {
                message.error(result.message);
                loadCaptcha();
            }
        } catch (error) {
            message.error('查询失败: ' + error);
            loadCaptcha();
        } finally {
            setLoading(false);
        }
    };

    // 审批通过后设置新密码
    const onApprovedResetFinish = async (values) => {
        setLoading(true);
        try {
            const result = await SetPasswordAfterApproval({
                request_id: requestStatus.request_id,
                account: values.account,
                new_password: values.newPassword,
                captcha: values.captcha,
                captcha_id: captcha.id,
            });

            if (result.success) {
                message.success(result.message);
                setCurrent(2);
                setTimeout(() => {
                    if (onBack) onBack();
                }, 2000);
            } else {
                message.error(result.message);
                loadCaptcha();
            }
        } catch (error) {
            message.error('重置失败: ' + error);
            loadCaptcha();
        } finally {
            setLoading(false);
        }
    };

    // 步骤 2：申请管理员重置
    const onAdminResetFinish = async (values) => {
        setLoading(true);
        try {
            const result = await RequestPasswordReset({
                account: values.account,
                reason: values.reason,
                captcha: values.captcha,
                captcha_id: captcha.id,
            });

            if (result.success) {
                message.success(result.message);
                setCurrent(2);
            } else {
                message.error(result.message);
                loadCaptcha();
            }
        } catch (error) {
            message.error('申请失败: ' + error);
            loadCaptcha();
        } finally {
            setLoading(false);
        }
    };

    // 步骤 2：通过联系方式重置密码
    const onContactResetFinish = async (values) => {
        setLoading(true);
        try {
            // 生成机器码
            const machineCode = generateMachineCode();
            
            const result = await VerifyContactAndResetPassword({
                account: values.account,
                type: contactType,
                machine_code: machineCode,
                new_password: values.newPassword,
                captcha: values.captcha,
                captcha_id: captcha.id,
            });

            if (result.success) {
                message.success(result.message);
                setCurrent(2); // 跳转到完成页面
                setTimeout(() => {
                    if (onBack) onBack();
                }, 2000);
            } else {
                message.error(result.message);
                loadCaptcha();
            }
        } catch (error) {
            message.error('重置失败: ' + error);
            loadCaptcha();
        } finally {
            setLoading(false);
        }
    };

    // 获取背景样式
    const getBackgroundStyle = () => {
        switch (loginBg.type) {
            case 'image':
                return {
                    backgroundImage: `url(${loginBg.url})`,
                    backgroundSize: 'cover',
                    backgroundPosition: 'center',
                    backgroundRepeat: 'no-repeat',
                };
            case 'video':
                return {
                    position: 'relative',
                    overflow: 'hidden',
                };
            case 'gradient':
            default:
                return {
                    background: `linear-gradient(135deg, ${loginBg.color1} 0%, ${loginBg.color2} 100%)`,
                };
        }
    };

    return (
        <div className="forgot-password-container" style={getBackgroundStyle()}>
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
            <Card 
                className="forgot-password-card" 
                title="找回密码"
                extra={
                    current > 0 && (
                        <Button 
                            type="link" 
                            onClick={() => {
                                setRequestStatus(null);
                                setCurrent(0);
                            }}
                            style={{ color: 'white' }}
                        >
                            返回
                        </Button>
                    )
                }
            >
                <Steps current={current} style={{ marginBottom: 30 }}>
                    <Step title="选择方式" />
                    <Step title={resetMethod === 'admin' ? '提交申请' : '重置密码'} />
                    <Step title="完成" />
                </Steps>

                {/* 步骤 1: 选择重置方式 */}
                {current === 0 && (
                    <div className="method-selection">
                        <h3>请选择密码重置方式：</h3>
                        <div className="method-cards">
                            <Card
                                hoverable
                                className="method-card"
                                onClick={() => handleMethodSelect('admin')}
                            >
                                <SafetyOutlined style={{ fontSize: 48, color: '#1890ff' }} />
                                <h4>申请管理员重置</h4>
                                <p>提交申请，等待管理员审核并重置密码</p>
                            </Card>
                            <Card
                                hoverable
                                className="method-card"
                                onClick={() => handleMethodSelect('contact')}
                            >
                                <MailOutlined style={{ fontSize: 48, color: '#52c41a' }} />
                                <h4>通过邮箱/手机验证</h4>
                                <p>使用绑定的邮箱或手机号验证身份</p>
                            </Card>
                        </div>
                        <div style={{ textAlign: 'center', marginTop: 30 }}>
                            <p style={{ color: '#666', marginBottom: 16 }}>已提交申请？</p>
                            <Button 
                                type="default" 
                                onClick={() => {
                                    setResetMethod('check_status');
                                    setCurrent(1);
                                    loadCaptcha();
                                }}
                                style={{ marginBottom: 10 }}
                            >
                                查询申请状态
                            </Button>
                        </div>
                        <Button type="link" onClick={onBack} style={{ marginTop: 20 }}>
                            返回登录
                        </Button>
                    </div>
                )}

                {/* 步骤 2: 管理员重置申请 */}
                {current === 1 && resetMethod === 'admin' && (
                    <Form
                        name="adminReset"
                        onFinish={onAdminResetFinish}
                        layout="vertical"
                        autoComplete="off"
                    >
                        <Form.Item
                            label="账号"
                            name="account"
                            rules={[{ required: true, message: '请输入用户名/邮箱/手机号' }]}
                        >
                            <Input
                                prefix={<UserOutlined />}
                                placeholder="用户名/邮箱/手机号"
                                size="large"
                            />
                        </Form.Item>

                        <Form.Item
                            label="申请理由"
                            name="reason"
                            rules={[
                                { required: true, message: '请输入申请理由' },
                                { min: 10, message: '申请理由至少10个字符' },
                            ]}
                        >
                            <Input.TextArea
                                rows={4}
                                placeholder="请详细说明忘记密码的原因（至少10个字符）"
                                maxLength={500}
                                showCount
                            />
                        </Form.Item>

                        <Form.Item label="验证码">
                            <div style={{ display: 'flex', gap: '10px' }}>
                                <Form.Item
                                    name="captcha"
                                    noStyle
                                    rules={[{ required: true, message: '请输入验证码' }]}
                                >
                                    <Input
                                        placeholder="验证码"
                                        size="large"
                                        style={{ flex: 1 }}
                                        maxLength={4}
                                    />
                                </Form.Item>
                                <div
                                    onClick={loadCaptcha}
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
                                    {captcha.img ? (
                                        <img
                                            src={captcha.img}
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
                            <Button type="primary" htmlType="submit" loading={loading} block size="large">
                                提交申请
                            </Button>
                            <Button type="link" onClick={() => setCurrent(0)} block>
                                返回上一步
                            </Button>
                        </Form.Item>
                    </Form>
                )}

                {/* 步骤 2: 联系方式验证并重置密码 */}
                {current === 1 && resetMethod === 'contact' && (
                    <Form
                        name="contactReset"
                        onFinish={onContactResetFinish}
                        layout="vertical"
                        autoComplete="off"
                    >
                        <Form.Item label="选择验证方式">
                            <Radio.Group
                                value={contactType}
                                onChange={(e) => setContactType(e.target.value)}
                                size="large"
                            >
                                <Radio.Button value="email">
                                    <MailOutlined /> 邮箱验证
                                </Radio.Button>
                                <Radio.Button value="phone">
                                    <PhoneOutlined /> 手机验证
                                </Radio.Button>
                            </Radio.Group>
                        </Form.Item>

                        <Form.Item
                            label={contactType === 'email' ? '邮箱地址' : '手机号码'}
                            name="account"
                            rules={[
                                { required: true, message: `请输入${contactType === 'email' ? '邮箱' : '手机号'}` },
                                contactType === 'email' 
                                    ? { type: 'email', message: '请输入有效的邮箱地址' }
                                    : { len: 11, message: '请输入11位手机号' },
                            ]}
                        >
                            <Input
                                prefix={contactType === 'email' ? <MailOutlined /> : <PhoneOutlined />}
                                placeholder={contactType === 'email' ? '请输入注册时绑定的邮箱' : '请输入注册时绑定的手机号'}
                                size="large"
                            />
                        </Form.Item>

                        <Form.Item
                            label="新密码"
                            name="newPassword"
                            rules={[
                                { required: true, message: '请输入新密码' },
                                { min: 8, max: 50, message: '密码长度为 8-50 个字符' },
                            ]}
                        >
                            <Input.Password
                                prefix={<LockOutlined />}
                                placeholder="请输入新密码（8-50字符）"
                                size="large"
                            />
                        </Form.Item>

                        <Form.Item
                            label="确认新密码"
                            name="confirmPassword"
                            dependencies={['newPassword']}
                            rules={[
                                { required: true, message: '请确认新密码' },
                                ({ getFieldValue }) => ({
                                    validator(_, value) {
                                        if (!value || getFieldValue('newPassword') === value) {
                                            return Promise.resolve();
                                        }
                                        return Promise.reject(new Error('两次输入的密码不一致'));
                                    },
                                }),
                            ]}
                        >
                            <Input.Password
                                prefix={<LockOutlined />}
                                placeholder="请再次输入新密码"
                                size="large"
                            />
                        </Form.Item>

                        <Form.Item label="验证码">
                            <div style={{ display: 'flex', gap: '10px' }}>
                                <Form.Item
                                    name="captcha"
                                    noStyle
                                    rules={[{ required: true, message: '请输入验证码' }]}
                                >
                                    <Input
                                        placeholder="验证码"
                                        size="large"
                                        style={{ flex: 1 }}
                                        maxLength={4}
                                    />
                                </Form.Item>
                                <div
                                    onClick={loadCaptcha}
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
                                    {captcha.img ? (
                                        <img
                                            src={captcha.img}
                                            alt="验证码"
                                            style={{ width: '100%', height: '100%', objectFit: 'contain' }}
                                        />
                                    ) : (
                                        <ReloadOutlined style={{ fontSize: '20px', color: '#999' }} />
                                    )}
                                </div>
                            </div>
                        </Form.Item>

                        <div style={{ marginBottom: 16, padding: 12, background: '#e6f7ff', border: '1px solid #91d5ff', borderRadius: 8 }}>
                            <p style={{ margin: 0, color: '#0050b3', fontSize: 14 }}>
                                ℹ️ 系统将验证您输入的{contactType === 'email' ? '邮箱' : '手机号'}是否与当前设备的账号匹配
                            </p>
                        </div>

                        <Form.Item>
                            <Button type="primary" htmlType="submit" loading={loading} block size="large">
                                验证并重置密码
                            </Button>
                            <Button type="link" onClick={() => setCurrent(0)} block>
                                返回上一步
                            </Button>
                        </Form.Item>
                    </Form>
                )}

                {/* 步骤 2: 查询申请状态 */}
                {current === 1 && resetMethod === 'check_status' && !requestStatus && (
                    <Form
                        name="checkStatus"
                        onFinish={handleCheckStatus}
                        layout="vertical"
                        autoComplete="off"
                    >
                        <Form.Item
                            label="账号"
                            name="account"
                            rules={[{ required: true, message: '请输入用户名/邮箱/手机号' }]}
                        >
                            <Input
                                prefix={<UserOutlined />}
                                placeholder="用户名/邮箱/手机号"
                                size="large"
                            />
                        </Form.Item>

                        <Form.Item label="验证码">
                            <div style={{ display: 'flex', gap: '10px' }}>
                                <Form.Item
                                    name="captcha"
                                    noStyle
                                    rules={[{ required: true, message: '请输入验证码' }]}
                                >
                                    <Input
                                        placeholder="验证码"
                                        size="large"
                                        style={{ flex: 1 }}
                                        maxLength={4}
                                    />
                                </Form.Item>
                                <div
                                    onClick={loadCaptcha}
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
                                    {captcha.img ? (
                                        <img
                                            src={captcha.img}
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
                            <Button type="primary" htmlType="submit" loading={loading} block size="large">
                                查询状态
                            </Button>
                            <Button type="link" onClick={() => setCurrent(0)} block>
                                返回上一步
                            </Button>
                        </Form.Item>
                    </Form>
                )}

                {/* 步骤 2: 审批通过后设置密码 */}
                {current === 1 && resetMethod === 'check_status' && requestStatus && requestStatus.can_reset && (
                    <Form
                        name="approvedReset"
                        onFinish={onApprovedResetFinish}
                        layout="vertical"
                        autoComplete="off"
                        initialValues={{ account: requestStatus.username }}
                    >
                        <div style={{ marginBottom: 20, padding: 16, background: '#f6ffed', border: '1px solid #b7eb8f', borderRadius: 8 }}>
                            <h4 style={{ margin: '0 0 12px 0', color: '#52c41a' }}>✅ 申请已批准</h4>
                            <p style={{ margin: '8px 0', color: '#666' }}>
                                <strong>用户名：</strong>{requestStatus.username}
                            </p>
                            <p style={{ margin: '8px 0', color: '#666' }}>
                                <strong>状态：</strong>{requestStatus.status_text}
                            </p>
                            {requestStatus.admin_msg && (
                                <p style={{ margin: '8px 0', color: '#666' }}>
                                    <strong>管理员备注：</strong>{requestStatus.admin_msg}
                                </p>
                            )}
                        </div>

                        <Form.Item
                            label="确认账号"
                            name="account"
                            rules={[{ required: true, message: '请输入账号' }]}
                        >
                            <Input
                                prefix={<UserOutlined />}
                                placeholder="请输入您的账号"
                                size="large"
                            />
                        </Form.Item>

                        <Form.Item
                            label="新密码"
                            name="newPassword"
                            rules={[
                                { required: true, message: '请输入新密码' },
                                { min: 8, max: 50, message: '密码长度为 8-50 个字符' },
                            ]}
                        >
                            <Input.Password
                                prefix={<LockOutlined />}
                                placeholder="请输入新密码（8-50字符）"
                                size="large"
                            />
                        </Form.Item>

                        <Form.Item
                            label="确认新密码"
                            name="confirmPassword"
                            dependencies={['newPassword']}
                            rules={[
                                { required: true, message: '请确认新密码' },
                                ({ getFieldValue }) => ({
                                    validator(_, value) {
                                        if (!value || getFieldValue('newPassword') === value) {
                                            return Promise.resolve();
                                        }
                                        return Promise.reject(new Error('两次输入的密码不一致'));
                                    },
                                }),
                            ]}
                        >
                            <Input.Password
                                prefix={<LockOutlined />}
                                placeholder="请再次输入新密码"
                                size="large"
                            />
                        </Form.Item>

                        <Form.Item label="验证码">
                            <div style={{ display: 'flex', gap: '10px' }}>
                                <Form.Item
                                    name="captcha"
                                    noStyle
                                    rules={[{ required: true, message: '请输入验证码' }]}
                                >
                                    <Input
                                        placeholder="验证码"
                                        size="large"
                                        style={{ flex: 1 }}
                                        maxLength={4}
                                    />
                                </Form.Item>
                                <div
                                    onClick={loadCaptcha}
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
                                    {captcha.img ? (
                                        <img
                                            src={captcha.img}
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
                            <Button type="primary" htmlType="submit" loading={loading} block size="large">
                                设置新密码
                            </Button>
                            <Button type="link" onClick={() => {
                                setRequestStatus(null);
                                setCurrent(0);
                            }} block>
                                返回首页
                            </Button>
                        </Form.Item>
                    </Form>
                )}

                {/* 步骤 3: 管理员重置完成 */}
                {current === 2 && resetMethod === 'admin' && (
                    <div className="result-success">
                        <div style={{ textAlign: 'center', padding: '40px 0' }}>
                            <SafetyOutlined style={{ fontSize: 72, color: '#52c41a' }} />
                            <h2>申请已提交</h2>
                            <p style={{ color: '#666', margin: '20px 0' }}>
                                您的密码重置申请已提交，请等待管理员审核。
                                <br />
                                审核通过后，您可以通过"查询申请状态"来设置新密码。
                            </p>
                            
                            <div style={{ marginTop: 24, padding: 16, background: '#fff7e6', border: '1px solid #ffd591', borderRadius: 8, marginBottom: 24 }}>
                                <p style={{ margin: '0 0 12px 0', color: '#d46b08', fontSize: 14 }}>
                                    ⚠️ <strong>重要提示：</strong>
                                </p>
                                <p style={{ margin: 0, color: '#ad6800', fontSize: 14, lineHeight: 1.6 }}>
                                    • 请勿重复提交申请<br />
                                    • 每个账号同时只能有一个待处理的申请<br />
                                    • 如需查询审核进度，请点击下方"查询申请状态"按钮
                                </p>
                            </div>

                            <div style={{ display: 'flex', gap: 12, justifyContent: 'center' }}>
                                <Button 
                                    type="default" 
                                    onClick={() => {
                                        setResetMethod('check_status');
                                        setRequestStatus(null);
                                        setCurrent(1);
                                        loadCaptcha();
                                    }}
                                    size="large"
                                >
                                    查询申请状态
                                </Button>
                                <Button type="primary" onClick={onBack} size="large">
                                    返回登录
                                </Button>
                            </div>
                        </div>
                    </div>
                )}

                {/* 步骤 3: 审批后密码重置成功 */}
                {current === 2 && resetMethod === 'check_status' && (
                    <div className="result-success">
                        <div style={{ textAlign: 'center', padding: '40px 0' }}>
                            <SafetyOutlined style={{ fontSize: 72, color: '#52c41a' }} />
                            <h2>密码重置成功</h2>
                            <p style={{ color: '#666', margin: '20px 0' }}>
                                您的密码已成功重置！
                                <br />
                                请使用新密码登录系统。
                            </p>
                            <Button type="primary" onClick={onBack} size="large">
                                返回登录
                            </Button>
                        </div>
                    </div>
                )}

                {/* 步骤 3: 联系方式验证完成 */}
                {current === 2 && resetMethod === 'contact' && (
                    <div className="result-success">
                        <div style={{ textAlign: 'center', padding: '40px 0' }}>
                            <SafetyOutlined style={{ fontSize: 72, color: '#52c41a' }} />
                            <h2>密码重置成功</h2>
                            <p style={{ color: '#666', margin: '20px 0' }}>
                                您的密码已成功重置！
                                <br />
                                请使用新密码登录系统。
                            </p>
                            <Button type="primary" onClick={onBack} size="large">
                                返回登录
                            </Button>
                        </div>
                    </div>
                )}

                {/* 步骤 3: 验证码重置密码（已废弃，保留兼容性） */}
                {current === 2 && resetMethod === 'code' && (
                    <Form
                        name="resetPassword"
                        onFinish={onCodeResetFinish}
                        layout="vertical"
                        autoComplete="off"
                    >
                        <Form.Item
                            label="验证码"
                            name="code"
                            rules={[
                                { required: true, message: '请输入验证码' },
                                { len: 6, message: '验证码为6位数字' },
                            ]}
                        >
                            <Input
                                prefix={<SafetyOutlined />}
                                placeholder="请输入6位验证码"
                                size="large"
                                maxLength={6}
                            />
                        </Form.Item>

                        <Form.Item
                            label="新密码"
                            name="newPassword"
                            rules={[
                                { required: true, message: '请输入新密码' },
                                { min: 8, max: 50, message: '密码长度为 8-50 个字符' },
                            ]}
                        >
                            <Input.Password
                                prefix={<LockOutlined />}
                                placeholder="请输入新密码（8-50字符）"
                                size="large"
                            />
                        </Form.Item>

                        <Form.Item
                            label="确认新密码"
                            name="confirmPassword"
                            dependencies={['newPassword']}
                            rules={[
                                { required: true, message: '请确认新密码' },
                                ({ getFieldValue }) => ({
                                    validator(_, value) {
                                        if (!value || getFieldValue('newPassword') === value) {
                                            return Promise.resolve();
                                        }
                                        return Promise.reject(new Error('两次输入的密码不一致'));
                                    },
                                }),
                            ]}
                        >
                            <Input.Password
                                prefix={<LockOutlined />}
                                placeholder="请再次输入新密码"
                                size="large"
                            />
                        </Form.Item>

                        <Form.Item label="验证码">
                            <div style={{ display: 'flex', gap: '10px' }}>
                                <Form.Item
                                    name="captcha"
                                    noStyle
                                    rules={[{ required: true, message: '请输入验证码' }]}
                                >
                                    <Input
                                        placeholder="验证码"
                                        size="large"
                                        style={{ flex: 1 }}
                                        maxLength={4}
                                    />
                                </Form.Item>
                                <div
                                    onClick={loadCaptcha}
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
                                    {captcha.img ? (
                                        <img
                                            src={captcha.img}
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
                            <Button type="primary" htmlType="submit" loading={loading} block size="large">
                                重置密码
                            </Button>
                            <Button type="link" onClick={() => setCurrent(1)} block>
                                返回上一步
                            </Button>
                        </Form.Item>
                    </Form>
                )}
            </Card>
        </div>
    );
}

export default ForgotPassword;

