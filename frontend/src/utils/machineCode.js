/**
 * 机器码生成工具
 * 用于生成设备的唯一标识码
 */

/**
 * 生成机器码
 * 基于浏览器和系统信息生成唯一的机器码
 * @returns {string} 机器码（加密后的字符串）
 */
export function generateMachineCode() {
  // 收集设备信息
  const deviceInfo = {
    // 浏览器信息
    userAgent: navigator.userAgent,
    platform: navigator.platform,
    language: navigator.language,
    
    // 屏幕信息
    screenResolution: `${window.screen.width}x${window.screen.height}`,
    screenColorDepth: window.screen.colorDepth,
    
    // 时区
    timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
    timezoneOffset: new Date().getTimezoneOffset(),
    
    // 硬件信息
    hardwareConcurrency: navigator.hardwareConcurrency || 0,
    deviceMemory: navigator.deviceMemory || 0,
    
    // Canvas 指纹
    canvas: getCanvasFingerprint(),
    
    // WebGL 指纹
    webgl: getWebGLFingerprint(),
  };

  // 将设备信息转为 JSON 字符串
  const deviceString = JSON.stringify(deviceInfo);
  
  // 生成 hash
  const hash = simpleHash(deviceString);
  
  // 存储到 localStorage（持久化）
  const storageKey = 'device_machine_code';
  let machineCode = localStorage.getItem(storageKey);
  
  // 如果本地没有，则使用新生成的
  if (!machineCode) {
    machineCode = hash;
    localStorage.setItem(storageKey, machineCode);
  }
  
  return machineCode;
}

/**
 * 获取 Canvas 指纹
 * @returns {string}
 */
function getCanvasFingerprint() {
  try {
    const canvas = document.createElement('canvas');
    const ctx = canvas.getContext('2d');
    
    // 绘制文本
    ctx.textBaseline = 'top';
    ctx.font = '14px "Arial"';
    ctx.textBaseline = 'alphabetic';
    ctx.fillStyle = '#f60';
    ctx.fillRect(125, 1, 62, 20);
    ctx.fillStyle = '#069';
    ctx.fillText('Machine Code 机器码', 2, 15);
    ctx.fillStyle = 'rgba(102, 204, 0, 0.7)';
    ctx.fillText('Machine Code 机器码', 4, 17);
    
    // 返回 canvas 数据
    return canvas.toDataURL();
  } catch (e) {
    return 'canvas_not_supported';
  }
}

/**
 * 获取 WebGL 指纹
 * @returns {string}
 */
function getWebGLFingerprint() {
  try {
    const canvas = document.createElement('canvas');
    const gl = canvas.getContext('webgl') || canvas.getContext('experimental-webgl');
    
    if (!gl) {
      return 'webgl_not_supported';
    }
    
    const debugInfo = gl.getExtension('WEBGL_debug_renderer_info');
    if (debugInfo) {
      const vendor = gl.getParameter(debugInfo.UNMASKED_VENDOR_WEBGL);
      const renderer = gl.getParameter(debugInfo.UNMASKED_RENDERER_WEBGL);
      return `${vendor}~${renderer}`;
    }
    
    return 'webgl_no_debug_info';
  } catch (e) {
    return 'webgl_error';
  }
}

/**
 * 简单的 hash 函数
 * @param {string} str 
 * @returns {string}
 */
function simpleHash(str) {
  let hash = 0;
  
  for (let i = 0; i < str.length; i++) {
    const char = str.charCodeAt(i);
    hash = ((hash << 5) - hash) + char;
    hash = hash & hash; // Convert to 32bit integer
  }
  
  // 转换为正数并转为 36 进制字符串
  const hashStr = Math.abs(hash).toString(36);
  
  // 添加时间戳混淆（首次生成时）
  const timestamp = Date.now().toString(36);
  
  // 组合并截取
  return (hashStr + timestamp).substring(0, 32).toUpperCase();
}

/**
 * 验证机器码格式
 * @param {string} machineCode 
 * @returns {boolean}
 */
export function validateMachineCode(machineCode) {
  // 检查长度和格式
  return typeof machineCode === 'string' && 
         machineCode.length >= 10 && 
         machineCode.length <= 100;
}

/**
 * 清除本地存储的机器码（用于测试）
 */
export function clearMachineCode() {
  localStorage.removeItem('device_machine_code');
}

/**
 * 获取机器码信息（用于调试）
 * @returns {object}
 */
export function getMachineCodeInfo() {
  const machineCode = generateMachineCode();
  
  return {
    machineCode: machineCode,
    length: machineCode.length,
    timestamp: new Date().toISOString(),
    userAgent: navigator.userAgent,
    platform: navigator.platform,
  };
}



