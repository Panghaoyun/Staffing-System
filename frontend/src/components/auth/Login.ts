import { AuthService } from '../../services/auth';
import { router } from '../../router/router';

export class Login {
    private authService: AuthService;
    
    constructor() {
        this.authService = new AuthService();
    }
    
    render() {
        const app = document.getElementById('app');
        if (!app) return;
        
        app.innerHTML = `
            <div class="login-container">
                <div class="login-card">
                    <h1>Staffing System</h1>
                    <h2>人力管理系统</h2>
                    <form id="loginForm">
                        <div class="form-group">
                            <label>用户名</label>
                            <input type="text" id="username" placeholder="请输入用户名" required>
                        </div>
                        <div class="form-group">
                            <label>密码</label>
                            <input type="password" id="password" placeholder="请输入密码" required>
                        </div>
                        <button type="submit" class="login-btn">登录</button>
                    </form>
                    <div id="errorMsg" class="error-msg"></div>
                </div>
            </div>
        `;
        
        document.getElementById('loginForm')?.addEventListener('submit', async (e) => {
            e.preventDefault();
            const username = (document.getElementById('username') as HTMLInputElement).value;
            const password = (document.getElementById('password') as HTMLInputElement).value;
            const errorMsg = document.getElementById('errorMsg');
            
            try {
                await this.authService.login(username, password);
                router.navigate('/dashboard');
            } catch (error: any) {
                if (errorMsg) {
                    errorMsg.textContent = error.message || '登录失败，请检查用户名和密码';
                }
            }
        });
    }
}