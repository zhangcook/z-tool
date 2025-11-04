import { useState, useEffect } from 'react';
import { ConfigProvider } from 'antd';
import zhCN from 'antd/locale/zh_CN';
import Login from './pages/Login';
import Dashboard from './pages/Dashboard';
import VersionGuard from './components/VersionGuard';
import './App.css';

function App() {
    const [isLoggedIn, setIsLoggedIn] = useState(false);
    const [currentUser, setCurrentUser] = useState(null);

    useEffect(() => {
        // 检查是否已登录
        const sessionId = localStorage.getItem('sessionId');
        const userInfo = localStorage.getItem('userInfo');
        
        if (sessionId && userInfo) {
            setIsLoggedIn(true);
            setCurrentUser(JSON.parse(userInfo));
        }
    }, []);

    const handleLoginSuccess = (user) => {
        setIsLoggedIn(true);
        setCurrentUser(user);
    };

    const handleLogout = () => {
        localStorage.removeItem('sessionId');
        localStorage.removeItem('userInfo');
        setIsLoggedIn(false);
        setCurrentUser(null);
    };

    return (
        <ConfigProvider locale={zhCN}>
            <VersionGuard>
                {isLoggedIn ? (
                    <Dashboard user={currentUser} onLogout={handleLogout} />
                ) : (
                    <Login onLoginSuccess={handleLoginSuccess} />
                )}
            </VersionGuard>
        </ConfigProvider>
    );
}

export default App;
