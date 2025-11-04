import { useState } from 'react';
import { Card, Form, Input, Button, message, Select, DatePicker, Avatar, Upload, Tabs, Divider } from 'antd';
import { UserOutlined, MailOutlined, PhoneOutlined, LockOutlined, CameraOutlined, ArrowLeftOutlined } from '@ant-design/icons';
import { UpdateUserProfile, UpdatePassword } from '../../wailsjs/go/main/App';
import dayjs from 'dayjs';
import './UserProfile.css';

const { TextArea } = Input;
const { TabPane } = Tabs;

function UserProfile({ user, onBack, onUpdate }) {
    const [loading, setLoading] = useState(false);
    const [profileForm] = Form.useForm();
    const [passwordForm] = Form.useForm();

    // 初始化表单数据
    const initialValues = {
        nickname: user.nickname || '',
        gender: user.gender || 0,
        birthday: user.birthday || '',
        bio: user.bio || '',
        avatar: user.avatar || '',
    };

    // 更新资料
    const handleUpdateProfile = async (values) => {
        setLoading(true);
        try {
            const sessionId = localStorage.getItem('sessionId');
            const result = await UpdateUserProfile(sessionId, values);

            if (result.success) {
                message.success(result.message);
                // 更新本地用户信息
                localStorage.setItem('userInfo', JSON.stringify(result.data));
                if (onUpdate) {
                    onUpdate(result.data);
                }
            } else {
                message.error(result.message);
            }
        } catch (error) {
            message.error('更新失败: ' + error);
        } finally {
            setLoading(false);
        }
    };

    // 修改密码
    const handleUpdatePassword = async (values) => {
        setLoading(true);
        try {
            const sessionId = localStorage.getItem('sessionId');
            const result = await UpdatePassword(sessionId, {
                old_password: values.oldPassword,
                new_password: values.newPassword,
            });

            if (result.success) {
                message.success(result.message);
                passwordForm.resetFields();
            } else {
                message.error(result.message);
            }
        } catch (error) {
            message.error('修改失败: ' + error);
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="user-profile-container">
            <Card
                title={
                    <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                        <Button icon={<ArrowLeftOutlined />} onClick={onBack}>返回</Button>
                        <span style={{ fontSize: 20, fontWeight: 600 }}>个人中心</span>
                    </div>
                }
                style={{ maxWidth: 900, margin: '0 auto' }}
            >
                {/* 用户头像和基本信息 */}
                <div style={{ 
                    textAlign: 'center', 
                    padding: '30px 0',
                    background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
                    borderRadius: 12,
                    marginBottom: 24,
                    color: 'white'
                }}>
                    <Avatar 
                        size={100} 
                        icon={<UserOutlined />} 
                        src={user.avatar}
                        style={{ 
                            marginBottom: 16,
                            border: '4px solid white',
                            boxShadow: '0 4px 12px rgba(0,0,0,0.2)'
                        }}
                    />
                    <h2 style={{ color: 'white', margin: '0 0 8px 0', fontSize: 24 }}>
                        {user.nickname || user.username}
                    </h2>
                    <p style={{ color: 'rgba(255,255,255,0.9)', margin: 0 }}>
                        @{user.username}
                    </p>
                </div>

                {/* 详细信息卡片 */}
                <Card style={{ marginBottom: 24, background: '#fafafa' }}>
                    <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: 16 }}>
                        <div>
                            <div style={{ color: '#999', fontSize: 13, marginBottom: 4 }}>📧 邮箱</div>
                            <div style={{ fontSize: 15, fontWeight: 500 }}>{user.email || '未设置'}</div>
                        </div>
                        <div>
                            <div style={{ color: '#999', fontSize: 13, marginBottom: 4 }}>📱 手机</div>
                            <div style={{ fontSize: 15, fontWeight: 500 }}>{user.phone || '未设置'}</div>
                        </div>
                        <div>
                            <div style={{ color: '#999', fontSize: 13, marginBottom: 4 }}>🆔 用户ID</div>
                            <div style={{ fontSize: 15, fontWeight: 500 }}>#{user.id}</div>
                        </div>
                        <div>
                            <div style={{ color: '#999', fontSize: 13, marginBottom: 4 }}>📅 注册时间</div>
                            <div style={{ fontSize: 15, fontWeight: 500 }}>{new Date(user.created_at).toLocaleDateString()}</div>
                        </div>
                    </div>
                </Card>

                {/* 编辑表单 */}
                <Tabs defaultActiveKey="profile">
                    <TabPane tab="📝 编辑资料" key="profile">
                        <Form
                            form={profileForm}
                            layout="vertical"
                            initialValues={initialValues}
                            onFinish={handleUpdateProfile}
                        >
                            <Form.Item
                                label="昵称"
                                name="nickname"
                                rules={[{ max: 50, message: '昵称最多50个字符' }]}
                            >
                                <Input prefix={<UserOutlined />} placeholder="请输入昵称" size="large" />
                            </Form.Item>

                            <Form.Item
                                label="性别"
                                name="gender"
                            >
                                <Select size="large">
                                    <Select.Option value={0}>未知</Select.Option>
                                    <Select.Option value={1}>男</Select.Option>
                                    <Select.Option value={2}>女</Select.Option>
                                </Select>
                            </Form.Item>

                            <Form.Item
                                label="生日"
                                name="birthday"
                            >
                                <Input type="date" size="large" />
                            </Form.Item>

                            <Form.Item
                                label="头像链接"
                                name="avatar"
                                rules={[{ max: 500, message: '链接最多500个字符' }]}
                            >
                                <Input prefix={<CameraOutlined />} placeholder="请输入头像URL" size="large" />
                            </Form.Item>

                            <Form.Item
                                label="个人简介"
                                name="bio"
                                rules={[{ max: 500, message: '简介最多500个字符' }]}
                            >
                                <TextArea 
                                    rows={4} 
                                    placeholder="介绍一下自己吧..." 
                                    maxLength={500}
                                    showCount
                                />
                            </Form.Item>

                            <Form.Item>
                                <Button 
                                    type="primary" 
                                    htmlType="submit" 
                                    loading={loading} 
                                    size="large"
                                    block
                                >
                                    保存修改
                                </Button>
                            </Form.Item>
                        </Form>
                    </TabPane>

                    <TabPane tab="🔒 修改密码" key="password">
                        <Form
                            form={passwordForm}
                            layout="vertical"
                            onFinish={handleUpdatePassword}
                        >
                            <Form.Item
                                label="当前密码"
                                name="oldPassword"
                                rules={[{ required: true, message: '请输入当前密码' }]}
                            >
                                <Input.Password 
                                    prefix={<LockOutlined />} 
                                    placeholder="请输入当前密码" 
                                    size="large"
                                />
                            </Form.Item>

                            <Form.Item
                                label="新密码"
                                name="newPassword"
                                rules={[
                                    { required: true, message: '请输入新密码' },
                                    { min: 8, max: 50, message: '密码长度为8-50个字符' },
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

                            <Form.Item>
                                <Button 
                                    type="primary" 
                                    htmlType="submit" 
                                    loading={loading} 
                                    size="large"
                                    block
                                    danger
                                >
                                    修改密码
                                </Button>
                            </Form.Item>
                        </Form>
                    </TabPane>
                </Tabs>
            </Card>
        </div>
    );
}

export default UserProfile;



