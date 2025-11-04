import { Modal, Button } from 'antd';
import { CloseOutlined } from '@ant-design/icons';
import './IDELicenseModal.css';

function IDELicenseModal({ ide, license, visible, onClose }) {
    if (!license) return null;

    // 获取有效期（取第一个产品的有效期）
    const expiryDate = license.products && license.products.length > 0 
        ? (license.products[0].paid_up_to || license.products[0].PaidUpTo || '-')
        : '-';

    return (
        <Modal
            open={visible}
            onCancel={onClose}
            footer={null}
            closeIcon={<CloseOutlined style={{ color: 'white', fontSize: 20 }} />}
            width={560}
            className="ide-license-modal"
            centered
        >
            <div className="license-modal-content">
                {/* 标题 */}
                <div className="license-title">
                    IDE 详情
                </div>

                {/* IDE名称 */}
                <div className="license-ide-name">
                    {ide?.name}{ide?.version}
                </div>

                {/* 分隔线 */}
                <div className="license-divider"></div>

                {/* 许可证信息列表 */}
                <div className="license-info-list">
                    <div className="license-info-item">
                        <div className="license-label">许可证:</div>
                        <div className="license-value">{license.license_id || license.LicenseID || '-'}</div>
                    </div>

                    <div className="license-info-item">
                        <div className="license-label">授权用户:</div>
                        <div className="license-value">{license.licensee_name || license.LicenseeName || '-'}</div>
                    </div>

                    <div className="license-info-item">
                        <div className="license-label">授权类型:</div>
                        <div className="license-value">{license.licensee_type || license.LicenseeType || '-'}</div>
                    </div>

                    <div className="license-info-item">
                        <div className="license-label">限制:</div>
                        <div className="license-value">{license.restriction || license.Restriction || '-'}</div>
                    </div>

                    <div className="license-info-item">
                        <div className="license-label">试用版:</div>
                        <div className="license-value">
                            {(license.trial || license.Trial) ? '是' : '否'}
                        </div>
                    </div>

                    <div className="license-info-item">
                        <div className="license-label">AI 功能允许:</div>
                        <div className="license-value">
                            {(license.ai_allowed || license.AIAllowed) ? '允许' : '不允许'}
                        </div>
                    </div>

                    <div className="license-info-item">
                        <div className="license-label">宽限期:</div>
                        <div className="license-value">
                            {license.grace_period_days || license.GracePeriod || '-'}
                        </div>
                    </div>

                    <div className="license-info-item">
                        <div className="license-label">到期时间:</div>
                        <div className="license-value license-expiry">{expiryDate}</div>
                    </div>
                </div>
            </div>
        </Modal>
    );
}

export default IDELicenseModal;



