// 临时简化版本，直接显示登录页面
import { AuthService } from './services/auth';

class App {
    private authService: AuthService;
    
    constructor() {
        this.authService = new AuthService();
        this.init();
    }
    
    async init(): Promise<void> {
        const container = document.getElementById('app');
        if (!container) return;
        
        const token = localStorage.getItem('token');
        
        if (!token) {
            this.renderLogin();
        } else {
            try {
                const user = await this.authService.getCurrentUserFromAPI();
                this.renderMain(user);
            } catch (error) {
                this.renderLogin();
            }
        }
    }
    
    renderLogin() {
        const container = document.getElementById('app');
        if (!container) return;
        
        container.innerHTML = `
            <div class="login-container">
                <div class="login-card">
                    <h2>Staffing System</h2>
                    <input type="text" id="username" placeholder="用户名" value="admin">
                    <input type="password" id="password" placeholder="密码" value="123456">
                    <button onclick="window.app.login()">登录</button>
                    <div id="error" class="error"></div>
                </div>
            </div>
        `;
        
        (window as any).app = this;
    }
    
    async login() {
        const username = (document.getElementById('username') as HTMLInputElement).value;
        const password = (document.getElementById('password') as HTMLInputElement).value;
        
        try {
            const result = await this.authService.login(username, password);
            this.renderMain(result.user);
        } catch (error: any) {
            const errorDiv = document.getElementById('error');
            if (errorDiv) errorDiv.textContent = error.message || '登录失败';
        }
    }
    
    renderMain(user: any) {
        const container = document.getElementById('app');
        if (!container) return;
        
        container.innerHTML = `
            <div class="header">
                <h2>Staffing System</h2>
                <div>
                    <span>${user.real_name} (${user.role})</span>
                    <button onclick="window.app.logout()">退出</button>
                </div>
            </div>
            <div class="container">
                <div class="sidebar">
                    <a href="#" onclick="window.app.loadPage('daily')">日报管理</a>
                    <a href="#" onclick="window.app.loadPage('clock')">打卡管理</a>
                </div>
                <div class="content" id="pageContent">
                    <div class="card">欢迎使用 Staffing System</div>
                </div>
            </div>
        `;
        
        (window as any).app = this;
    }
    
    async loadPage(page: string) {
        const content = document.getElementById('pageContent');
        if (!content) return;
        
        if (page === 'daily') {
            content.innerHTML = '<div class="card">加载中...</div>';
            try {
                const response = await fetch('/api/daily-logs?page=1&page_size=20', {
                    headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
                });
                const data = await response.json();
                content.innerHTML = `
                    <div class="card">
                        <h3>日报列表</h3>
                        <table>
                            <thead><tr><th>日期</th><th>工作内容</th></tr></thead>
                            <tbody>
                                ${data.list?.map((log: any) => `
                                    <tr><td>${log.log_date}</td><td>${log.work_content?.substring(0, 50)}</td></tr>
                                `).join('') || '<tr><td colspan="2">暂无数据</td></tr>'}
                            </tbody>
                        </table>
                    </div>
                `;
            } catch(e) {
                content.innerHTML = '<div class="card">加载失败</div>';
            }
        }
    }
    
    logout() {
        localStorage.removeItem('token');
        localStorage.removeItem('user');
        this.renderLogin();
    }
}

new App();