import { useState, useEffect } from 'react';
import { Card, List, Button, message, Modal, Input, Descriptions, Tag, Empty, Spin } from 'antd';
import { 
    CodeOutlined, 
    CheckCircleOutlined, 
    ReloadOutlined, 
    KeyOutlined,
    DeleteOutlined,
    InfoCircleOutlined,
    ThunderboltOutlined
} from '@ant-design/icons';
import { 
    GetIDEList, 
    GetIDELicense, 
    ResetIDEMachineCode, 
    SaveActivationToken,
    DeleteActivationToken,
    ReadActivationToken,
    DebugIDEPath
} from '../../wailsjs/go/main/App';
import IDELicenseModal from '../components/IDELicenseModal';
import './IDEManager.css';

const { TextArea } = Input;

function IDEManager() {
    const [loading, setLoading] = useState(false);
    const [ideList, setIdeList] = useState([]);
    const [selectedIDE, setSelectedIDE] = useState(null);
    const [licenseInfo, setLicenseInfo] = useState(null);
    const [showTokenModal, setShowTokenModal] = useState(false);
    const [token, setToken] = useState('');
    const [currentToken, setCurrentToken] = useState('');

    useEffect(() => {
        loadIDEList();
        loadCurrentToken();
    }, []);

    // 加载IDE列表
    const loadIDEList = async () => {
        setLoading(true);
        try {
            const result = await GetIDEList();
            if (result.success) {
                setIdeList(result.data || []);
            } else {
                message.error(result.message);
            }
        } catch (error) {
            message.error('加载IDE列表失败: ' + error);
        } finally {
            setLoading(false);
        }
    };

    // 查看许可证信息
    const handleViewLicense = async (ide) => {
        setLoading(true);
        try {
            // 先调试查看文件
            const debugResult = await DebugIDEPath(ide.path);
            console.log('IDE目录调试信息:', debugResult);
            
            const result = await GetIDELicense(ide.path);
            console.log('许可证信息:', result);
            
            if (result.success) {
                setLicenseInfo(result.data);
                setSelectedIDE(ide);
            } else {
                message.error(result.message);
            }
        } catch (error) {
            console.error('获取许可证失败:', error);
            message.error('获取许可证信息失败: ' + error);
        } finally {
            setLoading(false);
        }
    };

    // 重置机器码
    const handleResetMachineCode = async () => {
        Modal.confirm({
            title: '确认重置机器码？',
            content: '重置后需要重新激活所有JetBrains IDE',
            okText: '确认重置',
            cancelText: '取消',
            onOk: async () => {
                setLoading(true);
                try {
                    const result = await ResetIDEMachineCode();
                    if (result.success) {
                        message.success(result.message);
                        Modal.info({
                            title: '重置结果',
                            content: <pre>{result.data}</pre>,
                        });
                    } else {
                        message.error(result.message);
                    }
                } catch (error) {
                    message.error('重置失败: ' + error);
                } finally {
                    setLoading(false);
                }
            },
        });
    };

    // 保存激活Token
    const handleSaveToken = async () => {
        if (!token.trim()) {
            message.warning('请输入激活Token');
            return;
        }

        setLoading(true);
        try {
            const result = await SaveActivationToken(token);
            if (result.success) {
                message.success(result.message);
                setShowTokenModal(false);
                setToken('');
                loadCurrentToken();
            } else {
                message.error(result.message);
            }
        } catch (error) {
            message.error('保存失败: ' + error);
        } finally {
            setLoading(false);
        }
    };

    // 删除激活Token
    const handleDeleteToken = async () => {
        Modal.confirm({
            title: '确认删除激活Token？',
            content: '删除后需要重新激活IDE',
            okText: '确认删除',
            cancelText: '取消',
            okType: 'danger',
            onOk: async () => {
                setLoading(true);
                try {
                    const result = await DeleteActivationToken();
                    if (result.success) {
                        message.success(result.message);
                        setCurrentToken('');
                    } else {
                        message.error(result.message);
                    }
                } catch (error) {
                    message.error('删除失败: ' + error);
                } finally {
                    setLoading(false);
                }
            },
        });
    };

    // 加载当前Token
    const loadCurrentToken = async () => {
        try {
            const result = await ReadActivationToken();
            if (result.success) {
                setCurrentToken(result.data);
            }
        } catch (error) {
            // Token不存在时忽略错误
        }
    };

    return (
        <div className="ide-manager">
            {/* 顶部操作栏 */}
            <Card style={{ marginBottom: 16 }}>
                <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap' }}>
                    <Button 
                        type="primary" 
                        icon={<ReloadOutlined />}
                        onClick={loadIDEList}
                        loading={loading}
                    >
                        刷新IDE列表
                    </Button>
                    <Button 
                        icon={<KeyOutlined />}
                        onClick={() => setShowTokenModal(true)}
                    >
                        设置激活Token
                    </Button>
                    <Button 
                        icon={<ThunderboltOutlined />}
                        onClick={handleResetMachineCode}
                        danger
                    >
                        重置机器码
                    </Button>
                    {currentToken && (
                        <Button 
                            icon={<DeleteOutlined />}
                            onClick={handleDeleteToken}
                            danger
                        >
                            删除Token
                        </Button>
                    )}
                </div>
                {currentToken && (
                    <div style={{ marginTop: 12, padding: 12, background: '#e6f7ff', border: '1px solid #91d5ff', borderRadius: 8 }}>
                        <p style={{ margin: 0, color: '#0050b3' }}>
                            ✅ 激活Token已配置
                        </p>
                    </div>
                )}
            </Card>

            {/* IDE列表 */}
            <Card title={<><CodeOutlined /> 已安装的IDE</>}>
                {loading ? (
                    <div style={{ textAlign: 'center', padding: 40 }}>
                        <Spin size="large" />
                    </div>
                ) : ideList.length === 0 ? (
                    <Empty description="未找到JetBrains IDE" />
                ) : (
                    <List
                        dataSource={ideList}
                        renderItem={(ide) => (
                            <List.Item
                                actions={[
                                    <Button 
                                        key="view" 
                                        type="link"
                                        icon={<InfoCircleOutlined />}
                                        onClick={() => handleViewLicense(ide)}
                                    >
                                        查看许可证
                                    </Button>,
                                ]}
                            >
                                <List.Item.Meta
                                    avatar={<CodeOutlined style={{ fontSize: 32, color: '#667eea' }} />}
                                    title={<span style={{ fontSize: 16, fontWeight: 600 }}>{ide.name}</span>}
                                    description={
                                        <div>
                                            <div>版本：{ide.version}</div>
                                        </div>
                                    }
                                />
                            </List.Item>
                        )}
                    />
                )}
            </Card>

            {/* 许可证信息模态框 - 简洁版本 */}
            <IDELicenseModal
                ide={selectedIDE}
                license={licenseInfo}
                visible={licenseInfo !== null}
                onClose={() => { setLicenseInfo(null); setSelectedIDE(null); }}
            />

            {/* 设置Token模态框 */}
            <Modal
                title={<><KeyOutlined /> 设置激活Token</>}
                open={showTokenModal}
                onOk={handleSaveToken}
                onCancel={() => { setShowTokenModal(false); setToken(''); }}
                confirmLoading={loading}
                okText="保存"
                cancelText="取消"
            >
                <p style={{ marginBottom: 12, color: '#666' }}>
                    ℹ️ 请输入JetBrains激活服务器的Token
                </p>
                <TextArea
                    rows={4}
                    value={token}
                    onChange={(e) => setToken(e.target.value)}
                    placeholder="粘贴激活Token..."
                />
            </Modal>
        </div>
    );
}

export default IDEManager;

