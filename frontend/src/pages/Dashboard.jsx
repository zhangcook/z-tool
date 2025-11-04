import { useState, useEffect } from 'react';
import { Layout, Menu, Avatar, Dropdown, message, Card, Row, Col, Statistic, Badge, Tag } from 'antd';
import {
    UserOutlined,
    SettingOutlined,
    LogoutOutlined,
    DashboardOutlined,
    CodeOutlined,
    CommentOutlined,
    LineChartOutlined,
    CheckCircleOutlined,
    ClockCircleOutlined,
    RocketOutlined,
} from '@ant-design/icons';
import { Logout, GetConfig, TestNacosConnection, GetDevMode, EnableDevMode, DisableDevMode, ToggleDevMode } from '../../wailsjs/go/main/App';
import UserProfile from './UserProfile';
import IDEManager from './IDEManager';
import './Dashboard.css';

const { Header, Sider, Content } = Layout;

function Dashboard({ user, onLogout }) {
    const [collapsed, setCollapsed] = useState(false);
    const [selectedMenu, setSelectedMenu] = useState('dashboard');
    const [nacosStatus, setNacosStatus] = useState('');
    const [configInfo, setConfigInfo] = useState(null);
    const [currentUser, setCurrentUser] = useState(user);
    const [showProfile, setShowProfile] = useState(false);
    const [devModeEnabled, setDevModeEnabled] = useState(false);

    const handleLogout = async () => {
        const sessionId = localStorage.getItem('sessionId');
        if (sessionId) {
            await Logout(sessionId);
        }
        onLogout();
        message.success('已退出登录');
    };

    const handleTestNacos = async () => {
        const result = await TestNacosConnection();
        setNacosStatus(result);
        message.info(result);
    };

    const handleLoadConfig = async () => {
        const config = await GetConfig();
        setConfigInfo(config);
        message.success('配置加载成功');
    };

    // 加载开发者模式状态
    useEffect(() => {
        loadDevModeStatus();
    }, []);

    const loadDevModeStatus = async () => {
        try {
            const result = await GetDevMode();
            if (result.success) {
                setDevModeEnabled(result.enabled);
            }
        } catch (error) {
            console.error('获取开发者模式状态失败:', error);
        }
    };

    const handleToggleDevMode = async () => {
        try {
            const result = await ToggleDevMode();
            if (result.success) {
                setDevModeEnabled(result.enabled);
                message.success(result.message);
            } else {
                message.error(result.message);
            }
        } catch (error) {
            message.error('切换开发者模式失败: ' + error);
        }
    };

    const handleMenuClick = ({ key }) => {
        if (key === 'profile') {
            setShowProfile(true);
        } else if (key === 'settings') {
            setShowProfile(true);
        } else if (key === 'logout') {
            handleLogout();
        }
    };

    const handleUserUpdate = (updatedUser) => {
        setCurrentUser(updatedUser);
        setShowProfile(false);
    };

    const userMenu = (
        <Menu onClick={handleMenuClick}>
            <Menu.Item key="profile" icon={<UserOutlined />}>
                个人资料
            </Menu.Item>
            <Menu.Item key="settings" icon={<SettingOutlined />}>
                账号设置
            </Menu.Item>
            <Menu.Divider />
            <Menu.Item key="logout" icon={<LogoutOutlined />}>
                退出登录
            </Menu.Item>
        </Menu>
    );

    const menuItems = [
        {
            key: 'dashboard',
            icon: <DashboardOutlined />,
            label: '仪表盘',
        },
        {
            key: 'ide',
            icon: <CodeOutlined />,
            label: 'IDE 管理',
        },
        {
            key: 'chat',
            icon: <CommentOutlined />,
            label: '聊天功能',
        },
        {
            key: 'performance',
            icon: <LineChartOutlined />,
            label: '性能监测',
        },
    ];

    // 如果显示个人资料页面
    if (showProfile) {
        return <UserProfile user={currentUser} onBack={() => setShowProfile(false)} onUpdate={handleUserUpdate} />;
    }

    return (
        <Layout style={{ minHeight: '100vh' }}>
            <Sider
                collapsible
                collapsed={collapsed}
                onCollapse={setCollapsed}
                theme="light"
                style={{
                    boxShadow: '2px 0 8px rgba(0,0,0,0.05)',
                }}
            >
                <div className="logo">
                    <h2>{collapsed ? 'z' : 'z-TOOL'}</h2>
                </div>
                <Menu
                    mode="inline"
                    selectedKeys={[selectedMenu]}
                    items={menuItems}
                    onClick={({ key }) => setSelectedMenu(key)}
                />
            </Sider>

            <Layout>
                <Header
                    style={{
                        padding: '0 24px',
                        background: '#fff',
                        boxShadow: '0 2px 8px rgba(0,0,0,0.05)',
                        display: 'flex',
                        justifyContent: 'space-between',
                        alignItems: 'center',
                    }}
                >
                    <h2 style={{ margin: 0 }}>欢迎回来，{user.username || user.nickname}！</h2>
                    <div style={{ display: 'flex', alignItems: 'center', gap: '16px' }}>
                        {/* 开发者模式开关 */}
                        {devModeEnabled && (
                            <Tag color="orange" icon={<RocketOutlined />} style={{ cursor: 'pointer' }} onClick={handleToggleDevMode}>
                                开发者模式
                            </Tag>
                        )}
                        <Dropdown overlay={userMenu} placement="bottomRight">
                            <div style={{ cursor: 'pointer', display: 'flex', alignItems: 'center', gap: '8px' }}>
                                <Avatar
                                    size="default"
                                    icon={<UserOutlined />}
                                    src={user.avatar}
                                    style={{ backgroundColor: '#667eea' }}
                                />
                                <span>{user.username}</span>
                            </div>
                        </Dropdown>
                    </div>
                </Header>

                <Content style={{ margin: '24px 16px', padding: 24 }}>
                    {selectedMenu === 'dashboard' && (
                        <div>
                            {/* 开发者模式提示卡片 */}
                            {devModeEnabled && (
                                <Card style={{ marginBottom: 16, background: '#fff7e6', borderColor: '#ffc53d' }}>
                                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                                        <div>
                                            <RocketOutlined style={{ fontSize: 20, color: '#fa8c16', marginRight: 8 }} />
                                            <strong>开发者模式已启用</strong>
                                            <p style={{ margin: '8px 0 0 0', color: '#666', fontSize: 14 }}>
                                                开发者模式下将跳过版本检查、数据库验证等限制，便于调试和开发
                                            </p>
                                        </div>
                                        <Button onClick={handleToggleDevMode} size="small">
                                            关闭开发者模式
                                        </Button>
                                    </div>
                                </Card>
                            )}
                            
                            {/* 欢迎横幅 */}
                            <Card 
                                style={{ 
                                    marginBottom: 24,
                                    background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
                                    border: 'none',
                                    color: 'white'
                                }}
                            >
                                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                                    <div>
                                        <h2 style={{ color: 'white', margin: 0, fontSize: 28, textShadow: '0 2px 4px rgba(0,0,0,0.2)' }}>
                                            👋 欢迎回来，{user.nickname || user.username}！
                                        </h2>
                                        <p style={{ color: 'rgba(255,255,255,0.9)', margin: '8px 0 0 0' }}>
                                            上次登录：{user.last_login_at ? new Date(user.last_login_at).toLocaleString('zh-CN') : '首次登录'}
                                        </p>
                                    </div>
                                    <RocketOutlined style={{ fontSize: 48, opacity: 0.3 }} />
                                </div>
                            </Card>


                            {nacosStatus && (
                                <Card title="Nacos 状态" style={{ marginTop: 16 }}>
                                    <p>{nacosStatus}</p>
                                </Card>
                            )}

                            {configInfo && (
                                <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
                                    <Col xs={24} lg={12}>
                                        <Card title="MySQL 配置">
                                            <pre style={{ backgroundColor: '#f5f5f5', padding: 12, borderRadius: 4 }}>
                                                {JSON.stringify(configInfo.mysql, null, 2)}
                                            </pre>
                                        </Card>
                                    </Col>
                                    <Col xs={24} lg={12}>
                                        <Card title="Redis 配置">
                                            <pre style={{ backgroundColor: '#f5f5f5', padding: 12, borderRadius: 4 }}>
                                                {JSON.stringify(configInfo.redis, null, 2)}
                                            </pre>
                                        </Card>
                                    </Col>
                                </Row>
                            )}

                            <Card 
                                title={
                                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                                        <UserOutlined />
                                        <span>个人信息</span>
                                    </div>
                                } 
                                style={{ marginTop: 16 }}
                                extra={
                                    <Tag color={user.status === 3 ? 'blue' : 'green'}>
                                        {user.status === 3 ? '管理员' : '普通用户'}
                                    </Tag>
                                }
                            >
                                <Row gutter={[24, 24]}>
                                    <Col xs={24} sm={12} lg={8}>
                                        <div style={{ padding: '12px', background: '#fafafa', borderRadius: 8 }}>
                                            <div style={{ color: '#999', fontSize: 13, marginBottom: 4 }}>用户名</div>
                                            <div style={{ fontSize: 16, fontWeight: 500 }}>{user.username}</div>
                                        </div>
                                    </Col>
                                    <Col xs={24} sm={12} lg={8}>
                                        <div style={{ padding: '12px', background: '#fafafa', borderRadius: 8 }}>
                                            <div style={{ color: '#999', fontSize: 13, marginBottom: 4 }}>邮箱</div>
                                            <div style={{ fontSize: 16, fontWeight: 500 }}>{user.email || '未设置'}</div>
                                        </div>
                                    </Col>
                                    <Col xs={24} sm={12} lg={8}>
                                        <div style={{ padding: '12px', background: '#fafafa', borderRadius: 8 }}>
                                            <div style={{ color: '#999', fontSize: 13, marginBottom: 4 }}>手机</div>
                                            <div style={{ fontSize: 16, fontWeight: 500 }}>{user.phone || '未设置'}</div>
                                        </div>
                                    </Col>
                                    <Col xs={24} sm={12} lg={8}>
                                        <div style={{ padding: '12px', background: '#fafafa', borderRadius: 8 }}>
                                            <div style={{ color: '#999', fontSize: 13, marginBottom: 4 }}>昵称</div>
                                            <div style={{ fontSize: 16, fontWeight: 500 }}>{user.nickname || '未设置'}</div>
                                        </div>
                                    </Col>
                                    <Col xs={24} sm={12} lg={8}>
                                        <div style={{ padding: '12px', background: '#fafafa', borderRadius: 8 }}>
                                            <div style={{ color: '#999', fontSize: 13, marginBottom: 4 }}>性别</div>
                                            <div style={{ fontSize: 16, fontWeight: 500 }}>{['未知', '男', '女'][user.gender]}</div>
                                        </div>
                                    </Col>
                                    <Col xs={24} sm={12} lg={8}>
                                        <div style={{ padding: '12px', background: '#fafafa', borderRadius: 8 }}>
                                            <div style={{ color: '#999', fontSize: 13, marginBottom: 4 }}>注册时间</div>
                                            <div style={{ fontSize: 16, fontWeight: 500 }}>{new Date(user.created_at).toLocaleString('zh-CN')}</div>
                                        </div>
                                    </Col>
                                </Row>
                            </Card>
                        </div>
                    )}

                    {selectedMenu === 'ide' && (
                        <IDEManager />
                    )}

                    {selectedMenu === 'chat' && (
                        <Card title="聊天功能">
                            <p>聊天功能开发中...</p>
                        </Card>
                    )}

                    {selectedMenu === 'performance' && (
                        <Card title="性能监测">
                            <p>性能监测功能开发中...</p>
                        </Card>
                    )}
                </Content>
            </Layout>
        </Layout>
    );
}

export default Dashboard;



