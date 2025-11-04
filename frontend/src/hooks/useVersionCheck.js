/**
 * 版本检查 Hook
 * 用于在每次用户操作前验证版本状态
 */

import { useState, useEffect, useCallback } from 'react';
import { ValidateVersion } from '../../wailsjs/go/main/App';

export function useVersionCheck() {
    const [versionValid, setVersionValid] = useState(true);
    const [versionError, setVersionError] = useState(null);
    const [updateInfo, setUpdateInfo] = useState(null);
    const [isChecking, setIsChecking] = useState(false);

    // 检查版本
    const checkVersion = useCallback(async () => {
        setIsChecking(true);
        try {
            // 添加超时处理（5秒超时）
            const timeoutPromise = new Promise((_, reject) => {
                setTimeout(() => reject(new Error('版本检查超时')), 5000);
            });

            const result = await Promise.race([
                ValidateVersion(),
                timeoutPromise
            ]);
            
            console.log('版本检查结果:', result);

            if (!result.valid) {
                // 版本不可用
                console.log('版本不可用，禁止使用');
                setVersionValid(false);
                setVersionError({
                    message: result.error,
                    versionInfo: result.version_info,
                });
                return false;
            } else {
                // 版本可用
                console.log('版本可用');
                setVersionValid(true);
                setVersionError(null);
                
                // 检查是否有更新提示
                if (result.update_hint) {
                    console.log('有更新提示:', result.update_hint);
                    setUpdateInfo(result.update_hint);
                }
                
                return true;
            }
        } catch (error) {
            console.error('版本检查失败:', error);
            // 检查失败时允许通过，避免阻塞正常功能
            // 设置为有效，让应用可以正常使用
            setVersionValid(true);
            setVersionError(null);
            setUpdateInfo(null);
            return true;
        } finally {
            setIsChecking(false);
        }
    }, []);

    // 启动时检查一次
    useEffect(() => {
        checkVersion();
    }, [checkVersion]);

    return {
        versionValid,      // 版本是否有效
        versionError,      // 版本错误信息
        updateInfo,        // 更新提示信息
        isChecking,        // 是否正在检查
        checkVersion,      // 手动检查方法
    };
}

/**
 * 版本守卫 Hook
 * 在执行操作前自动检查版本
 */
export function useVersionGuard() {
    const { versionValid, versionError, checkVersion } = useVersionCheck();

    /**
     * 执行受版本保护的操作
     * @param {Function} action - 要执行的操作
     * @param {Function} onVersionError - 版本错误回调
     * @returns {Promise<any>}
     */
    const executeWithVersionCheck = useCallback(async (action, onVersionError) => {
        // 先检查版本
        const isValid = await checkVersion();

        if (!isValid) {
            // 版本不可用，执行错误回调
            if (onVersionError) {
                onVersionError(versionError);
            }
            return null;
        }

        // 版本有效，执行操作
        return await action();
    }, [checkVersion, versionError]);

    return {
        versionValid,
        versionError,
        executeWithVersionCheck,
    };
}

