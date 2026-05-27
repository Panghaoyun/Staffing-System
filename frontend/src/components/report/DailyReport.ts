import { api } from '../../services/api';

interface DailyLog {
    id: number;
    user_id: number;
    log_date: string;
    work_content: string;
    plan_tomorrow: string;
    issues: string;
    created_at: string;
}

interface User {
    id: number;
    real_name: string;
    team: string;
}

export class DailyReport {
    private currentUser: any;
    private dailyLogs: DailyLog[] = [];
    private users: User[] = [];
    private total: number = 0;
    private page: number = 1;
    private pageSize: number = 20;
    private selectedUserId: string = '';
    private startDate: string = '';
    private endDate: string = '';
    private showForm: boolean = false;
    private editingLog: DailyLog | null = null;
    
    constructor() {
        this.currentUser = JSON.parse(localStorage.getItem('user') || '{}');
    }
    
    async render() {
        const container = document.getElementById('page-content');
        if (!container) return;
        
        await this.loadUsers();
        await this.loadDailyLogs();
        
        container.innerHTML = `
            <div class="page-header">
                <h2>日报管理</h2>
                <button class="btn-primary" id="createBtn">+ 新建日报</button>
            </div>
            
            ${this.currentUser.role !== 'employee' ? `
            <div class="filter-bar card">
                <div class="filter-row">
                    <div class="filter-group">
                        <label>员工</label>
                        <select id="userIdFilter">
                            <option value="">全部</option>
                            ${this.users.map(u => `<option value="${u.id}" ${String(this.selectedUserId) === String(u.id) ? 'selected' : ''}>${u.real_name} (${u.team || '-'})</option>`).join('')}
                        </select>
                    </div>
                    <div class="filter-group">
                        <label>开始日期</label>
                        <input type="date" id="startDateFilter" value="${this.startDate}">
                    </div>
                    <div class="filter-group">
                        <label>结束日期</label>
                        <input type="date" id="endDateFilter" value="${this.endDate}">
                    </div>
                    <div class="filter-group">
                        <button class="btn-primary" id="searchBtn">搜索</button>
                        <button class="btn-secondary" id="resetBtn">重置</button>
                    </div>
                </div>
            </div>
            ` : ''}
            
            <div class="card">
                <div class="table-container">
                    <table class="data-table">
                        <thead>
                            <tr>
                                <th>日期</th>
                                ${this.currentUser.role !== 'employee' ? '<th>员工</th>' : ''}
                                <th>工作内容</th>
                                <th>明日计划</th>
                                <th>问题</th>
                                <th>操作</th>
                            </tr>
                        </thead>
                        <tbody>
                            ${this.dailyLogs.length === 0 ? `
                            <tr>
                                <td colspan="${this.currentUser.role !== 'employee' ? 6 : 5}" style="text-align: center;">暂无数据</td>
                            </tr>
                            ` : this.dailyLogs.map(log => `
                            <tr>
                                <td>${log.log_date}</td>
                                ${this.currentUser.role !== 'employee' ? `<td>${this.getUserName(log.user_id)}</td>` : ''}
                                <td class="content-cell">${this.truncate(log.work_content, 50)}</td>
                                <td class="content-cell">${this.truncate(log.plan_tomorrow, 40)}</td>
                                <td class="content-cell">${this.truncate(log.issues, 30)}</td>
                                <td>
                                    <button class="btn-warning btn-sm" onclick="window.dailyReport.edit(${log.id})">编辑</button>
                                    <button class="btn-danger btn-sm" onclick="window.dailyReport.delete(${log.id})">删除</button>
                                </td>
                            </tr>
                            `).join('')}
                        </tbody>
                    </table>
                </div>
                ${this.renderPagination()}
            </div>
        `;
        
        this.bindEvents();
        (window as any).dailyReport = this;
    }
    
    async loadUsers() {
        if (this.currentUser.role === 'employee') return;
        try {
            const response = await api.get('/users', { params: { role: 'employee', page_size: 100 } });
            this.users = response.data.list || [];
        } catch (error) {
            console.error('加载员工列表失败:', error);
        }
    }
    
    async loadDailyLogs() {
        try {
            const params: any = {
                page: this.page,
                page_size: this.pageSize
            };
            
            if (this.currentUser.role === 'employee') {
                // 普通员工只能看自己的日报
            } else if (this.selectedUserId) {
                params.user_id = parseInt(this.selectedUserId);
            }
            
            if (this.startDate) params.start_date = this.startDate;
            if (this.endDate) params.end_date = this.endDate;
            
            const response = await api.get('/daily-logs', { params });
            this.dailyLogs = response.data.list || [];
            this.total = response.data.total || 0;
        } catch (error) {
            console.error('加载日报失败:', error);
            this.dailyLogs = [];
        }
    }
    
    getUserName(userId: number): string {
        const user = this.users.find(u => u.id === userId);
        return user ? user.real_name : `用户${userId}`;
    }
    
    truncate(str: string, len: number): string {
        if (!str) return '-';
        return str.length > len ? str.substring(0, len) + '...' : str;
    }
    
    renderPagination(): string {
        const totalPages = Math.ceil(this.total / this.pageSize);
        if (totalPages <= 1) return '';
        
        let pages = '';
        for (let i = 1; i <= Math.min(totalPages, 10); i++) {
            pages += `<button class="${i === this.page ? 'active' : ''}" onclick="window.dailyReport.goToPage(${i})">${i}</button>`;
        }
        
        return `
            <div class="pagination">
                <button onclick="window.dailyReport.goToPage(${this.page - 1})" ${this.page <= 1 ? 'disabled' : ''}>上一页</button>
                ${pages}
                <button onclick="window.dailyReport.goToPage(${this.page + 1})" ${this.page >= totalPages ? 'disabled' : ''}>下一页</button>
            </div>
        `;
    }
    
    bindEvents() {
        const createBtn = document.getElementById('createBtn');
        if (createBtn) createBtn.onclick = () => this.showCreateForm();
        
        const searchBtn = document.getElementById('searchBtn');
        if (searchBtn) {
            searchBtn.onclick = () => {
                const userIdFilter = document.getElementById('userIdFilter') as HTMLSelectElement;
                const startDateFilter = document.getElementById('startDateFilter') as HTMLInputElement;
                const endDateFilter = document.getElementById('endDateFilter') as HTMLInputElement;
                this.selectedUserId = userIdFilter?.value || '';
                this.startDate = startDateFilter?.value || '';
                this.endDate = endDateFilter?.value || '';
                this.page = 1;
                this.render();
            };
        }
        
        const resetBtn = document.getElementById('resetBtn');
        if (resetBtn) {
            resetBtn.onclick = () => {
                this.selectedUserId = '';
                this.startDate = '';
                this.endDate = '';
                this.page = 1;
                this.render();
            };
        }
    }
    
    async showCreateForm() {
        this.editingLog = null;
        this.showForm = true;
        await this.renderForm();
    }
    
    async edit(id: number) {
        const log = this.dailyLogs.find(l => l.id === id);
        if (log) {
            this.editingLog = log;
            this.showForm = true;
            await this.renderForm();
        }
    }
    
    async renderForm() {
        const container = document.getElementById('page-content');
        if (!container) return;
        
        container.innerHTML = `
            <div class="card">
                <h3>${this.editingLog ? '编辑日报' : '新建日报'}</h3>
                <form id="dailyForm">
                    ${this.currentUser.role !== 'employee' ? `
                    <div class="form-group">
                        <label>员工 *</label>
                        <select id="userId" required>
                            <option value="">请选择员工</option>
                            ${this.users.map(u => `<option value="${u.id}" ${this.editingLog?.user_id === u.id ? 'selected' : ''}>${u.real_name}</option>`).join('')}
                        </select>
                    </div>
                    ` : ''}
                    <div class="form-group">
                        <label>日期 *</label>
                        <input type="date" id="logDate" required value="${this.editingLog?.log_date || new Date().toISOString().split('T')[0]}">
                    </div>
                    <div class="form-group">
                        <label>工作内容 *</label>
                        <textarea id="workContent" rows="5" required placeholder="请填写今日工作内容...">${this.editingLog?.work_content || ''}</textarea>
                    </div>
                    <div class="form-group">
                        <label>明日计划</label>
                        <textarea id="planTomorrow" rows="3" placeholder="请填写明日工作计划...">${this.editingLog?.plan_tomorrow || ''}</textarea>
                    </div>
                    <div class="form-group">
                        <label>遇到的问题</label>
                        <textarea id="issues" rows="3" placeholder="请填写遇到的问题...">${this.editingLog?.issues || ''}</textarea>
                    </div>
                    <div class="form-actions">
                        <button type="submit" class="btn-primary">保存</button>
                        <button type="button" class="btn-secondary" id="cancelBtn">取消</button>
                    </div>
                </form>
            </div>
        `;
        
        document.getElementById('dailyForm')?.addEventListener('submit', async (e) => {
            e.preventDefault();
            await this.saveDailyLog();
        });
        
        document.getElementById('cancelBtn')?.addEventListener('click', () => {
            this.showForm = false;
            this.render();
        });
    }
    
    async saveDailyLog() {
        const userId = this.currentUser.role !== 'employee' 
            ? parseInt((document.getElementById('userId') as HTMLSelectElement).value)
            : this.currentUser.id;
        const logDate = (document.getElementById('logDate') as HTMLInputElement).value;
        const workContent = (document.getElementById('workContent') as HTMLTextAreaElement).value;
        const planTomorrow = (document.getElementById('planTomorrow') as HTMLTextAreaElement).value;
        const issues = (document.getElementById('issues') as HTMLTextAreaElement).value;
        
        if (!userId || !logDate || !workContent) {
            alert('请填写必填项');
            return;
        }
        
        const data = { 
            user_id: userId, 
            log_date: logDate, 
            work_content: workContent, 
            plan_tomorrow: planTomorrow, 
            issues: issues 
        };
        
        try {
            if (this.editingLog) {
                await api.put('/daily-logs', { ...data, id: this.editingLog.id });
                alert('更新成功');
            } else {
                await api.post('/daily-logs', data);
                alert('创建成功');
            }
            this.showForm = false;
            await this.loadDailyLogs();
            await this.render();
        } catch (error: any) {
            alert(error.response?.data?.error || '保存失败');
        }
    }
    
    async delete(id: number) {
        if (!confirm('确定要删除这条日报吗？')) return;
        try {
            await api.delete('/daily-logs', { params: { id } });
            alert('删除成功');
            await this.loadDailyLogs();
            await this.render();
        } catch (error: any) {
            alert(error.response?.data?.error || '删除失败');
        }
    }
    
    goToPage(page: number) {
        this.page = page;
        this.render();
    }
    
    destroy() {
        delete (window as any).dailyReport;
    }
}