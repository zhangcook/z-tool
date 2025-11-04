/**
 * 版本守卫组件
 * 用于全局版本检查和更新提示
 */

import { useEffect, useState } from 'react';
import { Modal, Button, Alert } from 'antd';
import { WarningOutlined, CloudDownloadOutlined } from '@ant-design/icons';
import { useVersionCheck } from '../hooks/useVersionCheck';

// 当前版本号（与后端保持一致）
const CURRENT_VERSION = '1.1';

function VersionGuard({ children }) {
    const { versionValid, versionError, updateInfo, isChecking } = useVersionCheck();
    const [showModal, setShowModal] = useState(false);
    const [modalContent, setModalContent] = useState(null);

    useEffect(() => {
        console.log('VersionGuard状态:', { versionValid, versionError, updateInfo });
        
        if (!versionValid && versionError) {
            // 版本不可用，显示错误弹窗
            console.log('触发版本错误处理');
            handleVersionError(versionError);
        } else if (versionValid && updateInfo && !updateInfo.is_force) {
            // 版本可用但有非强制更新
            console.log('触发更新提示');
            handleUpdateHint(updateInfo);
        }
    }, [versionValid, versionError, updateInfo]);

    // 处理版本错误
    const handleVersionError = (error) => {
        const versionInfo = error.versionInfo;

        setModalContent({
            type: 'error',
            title: '版本不可用',
            content: versionInfo,
        });
        setShowModal(true);
    };

    // 处理更新提示
    const handleUpdateHint = (info) => {
        // 只在第一次时提示，避免每次操作都弹窗
        const hintShown = sessionStorage.getItem('update_hint_shown');
        if (hintShown) return;

        setModalContent({
            type: 'update',
            title: '发现新版本',
            content: info,
        });
        setShowModal(true);
        sessionStorage.setItem('update_hint_shown', 'true');
    };

    // 下载更新
    const handleDownload = () => {
        // 从不同来源获取下载链接
        const url = modalContent?.content?.download_url || 
                    versionError?.versionInfo?.download_url;
        
        if (url) {
            window.open(url, '_blank');
        } else {
            alert('下载链接未配置，请联系管理员');
        }
    };

    // 关闭弹窗
    const handleClose = () => {
        // 强制更新时不允许关闭
        if (modalContent?.content?.is_force) {
            return;
        }
        setShowModal(false);
    };

    // 如果正在检查版本，显示加载（但限制显示时间，避免一直阻塞）
    const [checkTimeout, setCheckTimeout] = useState(false);
    
    useEffect(() => {
        if (isChecking) {
            // 如果检查超过3秒，显示超时提示但允许继续
            const timer = setTimeout(() => {
                setCheckTimeout(true);
            }, 3000);
            return () => clearTimeout(timer);
        } else {
            setCheckTimeout(false);
        }
    }, [isChecking]);

    if (isChecking && !checkTimeout) {
        return (
            <div style={{
                display: 'flex',
                justifyContent: 'center',
                alignItems: 'center',
                height: '100vh',
                background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)'
            }}>
                <div style={{ textAlign: 'center', color: 'white' }}>
                    <CloudDownloadOutlined style={{ fontSize: 48, marginBottom: 16 }} spin />
                    <p style={{ fontSize: 16 }}>正在检查版本...</p>
                </div>
            </div>
        );
    }

    // 如果检查超时，允许应用继续运行
    if (checkTimeout && isChecking) {
        // 超时后强制设置为可用，允许应用继续
        console.warn('版本检查超时，允许应用继续运行');
        return children;
    }

    // 如果版本不可用，阻止渲染子组件（包括停用、强制更新等）
    if (!versionValid && versionError) {
        return (
            <div style={{
                display: 'flex',
                justifyContent: 'center',
                alignItems: 'center',
                height: '100vh',
                background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
                padding: 20
            }}>
                <div style={{
                    background: 'white',
                    borderRadius: 16,
                    padding: 40,
                    maxWidth: 600,
                    textAlign: 'center',
                    boxShadow: '0 20px 60px rgba(0,0,0,0.3)'
                }}>
                    <WarningOutlined style={{ fontSize: 72, color: '#ff4d4f', marginBottom: 24 }} />
                    <h2 style={{ fontSize: 24, marginBottom: 16, color: '#333' }}>
                        {versionError?.message || versionError?.versionInfo?.message || '版本不可用'}
                    </h2>
                    
                    {versionError?.versionInfo && (
                        <div style={{ textAlign: 'left', marginBottom: 24 }}>
                            <Alert
                                message="版本信息"
                                description={
                                    <div>
                                        <p><strong>当前版本：</strong>v{CURRENT_VERSION}</p>
                                        <p><strong>状态：</strong>{versionError.versionInfo.status_text || '未知'}</p>
                                        {versionError.versionInfo.new_version && (
                                            <>
                                                <p><strong>最新版本：</strong>v{versionError.versionInfo.new_version}</p>
                                                <p><strong>版本名称：</strong>{versionError.versionInfo.version_name}</p>
                                            </>
                                        )}
                                    </div>
                                }
                                type="error"
                                showIcon
                            />

                            {versionError.versionInfo.update_content && (
                                <div style={{ marginTop: 16 }}>
                                    <h4 style={{ marginBottom: 12, color: '#333', fontSize: 16 }}>📝 更新内容：</h4>
                                    <div style={{ 
                                        padding: 16, 
                                        background: '#fafafa', 
                                        borderRadius: 8,
                                        border: '1px solid #e8e8e8'
                                    }}>
                                        {versionError.versionInfo.update_content.split('\n').map((line, index) => (
                                            <div 
                                                key={index} 
                                                style={{ 
                                                    padding: '8px 0',
                                                    fontSize: 14,
                                                    color: '#666',
                                                    lineHeight: 1.6,
                                                    borderBottom: index < versionError.versionInfo.update_content.split('\n').length - 1 ? '1px dashed #e8e8e8' : 'none'
                                                }}
                                            >
                                                {line.trim().startsWith('•') ? (
                                                    <span>
                                                        <span style={{ color: '#1890ff', marginRight: 8 }}>✓</span>
                                                        {line.replace('•', '').trim()}
                                                    </span>
                                                ) : (
                                                    line
                                                )}
                                            </div>
                                        ))}
                                    </div>
                                </div>
                            )}
                        </div>
                    )}

                    {versionError?.versionInfo?.download_url ? (
                        <Button
                            type="primary"
                            size="large"
                            icon={<CloudDownloadOutlined />}
                            onClick={handleDownload}
                            block
                            style={{ marginTop: 16 }}
                        >
                            立即下载更新
                        </Button>
                    ) : (
                        <Alert
                            message="请联系管理员获取更新链接"
                            type="warning"
                            showIcon
                            style={{ marginTop: 16 }}
                        />
                    )}
                </div>
            </div>
        );
    }

    // 正常渲染
    return (
        <>
            {children}

            {/* 更新提示弹窗（非强制） */}
            <Modal
                title={
                    <div>
                        <CloudDownloadOutlined style={{ marginRight: 8, color: '#1890ff' }} />
                        {modalContent?.title}
                    </div>
                }
                open={showModal && modalContent?.type === 'update'}
                onCancel={handleClose}
                footer={[
                    <Button key="later" onClick={handleClose}>
                        稍后提醒
                    </Button>,
                    modalContent?.content?.download_url && (
                        <Button
                            key="download"
                            type="primary"
                            icon={<CloudDownloadOutlined />}
                            onClick={handleDownload}
                        >
                            立即下载
                        </Button>
                    ),
                ]}
            >
                {modalContent?.content && (
                    <div>
                        <Alert
                            message="发现新版本"
                            description={
                                <div>
                                    <p><strong>最新版本：</strong>v{modalContent.content.new_version}</p>
                                    <p><strong>版本名称：</strong>{modalContent.content.version_name}</p>
                                </div>
                            }
                            type="info"
                            showIcon
                            style={{ marginBottom: 16 }}
                        />

                        {modalContent.content.update_content && (
                            <div style={{ marginTop: 16 }}>
                                <h4 style={{ marginBottom: 12, color: '#333', fontSize: 15 }}>📝 更新内容：</h4>
                                <div style={{ 
                                    padding: 16, 
                                    background: '#fafafa', 
                                    borderRadius: 8,
                                    maxHeight: 300,
                                    overflow: 'auto',
                                    border: '1px solid #e8e8e8'
                                }}>
                                    {modalContent.content.update_content.split('\n').map((line, index) => (
                                        <div 
                                            key={index} 
                                            style={{ 
                                                padding: '6px 0',
                                                fontSize: 14,
                                                color: '#666',
                                                lineHeight: 1.6
                                            }}
                                        >
                                            {line.trim().startsWith('•') ? (
                                                <span>
                                                    <span style={{ color: '#52c41a', marginRight: 8, fontWeight: 'bold' }}>✓</span>
                                                    <span>{line.replace('•', '').trim()}</span>
                                                </span>
                                            ) : line.trim() ? (
                                                <span style={{ fontWeight: 500 }}>{line}</span>
                                            ) : null}
                                        </div>
                                    ))}
                                </div>
                            </div>
                        )}
                    </div>
                )}
            </Modal>
        </>
    );
}

export default VersionGuard;

