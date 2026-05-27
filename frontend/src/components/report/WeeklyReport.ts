import { api } from '../../services/api';

interface WeeklyReportData {
    id: number;
    user_id: number;
    year_week: string;
    week_start_date: string;
    week_end_date: string;
    summary: string;
    next_week_plan: string;
    issues: string;
    created_at: string;
}

interface User {
    id: number;
    real_name: string;
    team: string;
}

export class WeeklyReport {
    private currentUser: any;
    private reports: WeeklyReportData[] = [];
    private users: User[] = [];
    private total: number = 0;
    private page: number = 1;
    private pageSize: number = 20;
    private selectedUserId: string = '';
    private showForm: boolean = false;
    private editingReport: WeeklyReportData | null = null;
    
    constructor() {
        this.currentUser = JSON.parse(localStorage.getItem('user') || '{}');
    }
    
    async render() {
        const container = document.getElementById('page-content');
        if (!container) return;
        
        await this.loadUsers();
        await this.loadWeeklyReports();
        
        container.innerHTML = `
            <div class="page-header">
                <h2>周报管理</h2>
                <button class="btn-primary" id="createBtn">+ 新建周报</button>
            </div>
            
            ${this.currentUser.role !== 'employee' ? `
            <div class="filter-bar card">
                <div class="filter-row">
                    <div class="filter-group">
                        <label>员工</label>
                        <select id="userIdFilter">
                            <option value="">全部</option>
                            ${this.users.map(u => `<option value="${u.id}" ${String(this.selectedUserId) === String(u.id) ? 'selected' : ''}>${u.real_name}</option>`).join('')}
                        </select>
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
                                <th>周次</th>
                                <th>日期范围</th>
                                ${this.currentUser.role !== 'employee' ? '<th>员工</th>' : ''}
                                <th>本周总结</th>
                                <th>下周计划</th>
                                <th>操作</th>
                            </tr>
                        </thead>
                        <tbody>
                            ${this.reports.length === 0 ? `
                            <tr>
                                <td colspan="${this.currentUser.role !== 'employee' ? 6 : 5}" style="text-align: center;">暂无数据</td>
                            </tr>
                            ` : this.reports.map(report => `
                            <tr>
                                <td>${report.year_week}</td>
                                <td>${report.week_start_date} ~ ${report.week_end_date}</td>
                                ${this.currentUser.role !== 'employee' ? `<td>${this.getUserName(report.user_id)}</td>` : ''}
                                <td class="content-cell">${this.truncate(report.summary, 50)}</td>
                                <td class="content-cell">${this.truncate(report.next_week_plan, 40)}</td>
                                <td>
                                    <button class="btn-warning btn-sm" onclick="window.weeklyReport.view(${report.id})">查看</button>
                                    <button class="btn-warning btn-sm" onclick="window.weeklyReport.edit(${report.id})">编辑</button>
                                    <button class="btn-danger btn-sm" onclick="window.weeklyReport.delete(${report.id})">删除</button>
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
        (window as any).weeklyReport = this;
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
    
    async loadWeeklyReports() {
        try {
            const params: any = {
                page: this.page,
                page_size: this.pageSize
            };
            
            if (this.currentUser.role === 'employee') {
                // 普通员工只能看自己的周报
            } else if (this.selectedUserId) {
                params.user_id = parseInt(this.selectedUserId);
            }
            
            const response = await api.get('/weekly-reports', { params });
            this.reports = response.data.list || [];
            this.total = response.data.total || 0;
        } catch (error) {
            console.error('加载周报失败:', error);
            this.reports = [];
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
            pages += `<button class="${i === this.page ? 'active' : ''}" onclick="window.weeklyReport.goToPage(${i})">${i}</button>`;
        }
        
        return `
            <div class="pagination">
                <button onclick="window.weeklyReport.goToPage(${this.page - 1})" ${this.page <= 1 ? 'disabled' : ''}>上一页</button>
                ${pages}
                <button onclick="window.weeklyReport.goToPage(${this.page + 1})" ${this.page >= totalPages ? 'disabled' : ''}>下一页</button>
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
                this.selectedUserId = userIdFilter?.value || '';
                this.page = 1;
                this.render();
            };
        }
        
        const resetBtn = document.getElementById('resetBtn');
        if (resetBtn) {
            resetBtn.onclick = () => {
                this.selectedUserId = '';
                this.page = 1;
                this.render();
            };
        }
    }
    
    getCurrentWeekInfo() {
        const now = new Date();
        const startOfWeek = new Date(now);
        const day = now.getDay();
        const diff = day === 0 ? 6 : day - 1;
        startOfWeek.setDate(now.getDate() - diff);
        
        const endOfWeek = new Date(startOfWeek);
        endOfWeek.setDate(startOfWeek.getDate() + 6);
        
        const year = startOfWeek.getFullYear();
        const weekNum = Math.ceil((((startOfWeek.getTime() - new Date(year, 0, 1).getTime()) / 86400000) + 1) / 7);
        
        return {
            year_week: `${year}-W${weekNum}`,
            week_start_date: startOfWeek.toISOString().split('T')[0],
            week_end_date: endOfWeek.toISOString().split('T')[0]
        };
    }
    
    async showCreateForm() {
        this.editingReport = null;
        this.showForm = true;
        await this.renderForm();
    }
    
    async view(id: number) {
        const report = this.reports.find(r => r.id === id);
        if (!report) return;
        
        const container = document.getElementById('page-content');
        if (!container) return;
        
        container.innerHTML = `
            <div class="card">
                <h3>周报详情</h3>
                <div class="detail-view">
                    <p><strong>员工：</strong>${this.getUserName(report.user_id)}</p>
                    <p><strong>周次：</strong>${report.year_week}</p>
                    <p><strong>日期范围：</strong>${report.week_start_date} ~ ${report.week_end_date}</p>
                    <p><strong>本周总结：</strong></p>
                    <div class="detail-content">${report.summary || '-'}</div>
                    <p><strong>下周计划：</strong></p>
                    <div class="detail-content">${report.next_week_plan || '-'}</div>
                    <p><strong>问题与风险：</strong></p>
                    <div class="detail-content">${report.issues || '-'}</div>
                    <button class="btn-secondary" id="backBtn">返回</button>
                </div>
            </div>
        `;
        
        document.getElementById('backBtn')?.addEventListener('click', () => this.render());
    }
    
    async renderForm() {
        const container = document.getElementById('page-content');
        if (!container) return;
        
        const weekInfo = this.getCurrentWeekInfo();
        
        container.innerHTML = `
            <div class="card">
                <h3>${this.editingReport ? '编辑周报' : '新建周报'}</h3>
                <form id="weeklyForm">
                    ${this.currentUser.role !== 'employee' ? `
                    <div class="form-group">
                        <label>员工 *</label>
                        <select id="userId" required>
                            <option value="">请选择员工</option>
                            ${this.users.map(u => `<option value="${u.id}" ${this.editingReport?.user_id === u.id ? 'selected' : ''}>${u.real_name}</option>`).join('')}
                        </select>
                    </div>
                    ` : ''}
                    <div class="form-group">
                        <label>周次</label>
                        <input type="text" id="yearWeek" readonly value="${this.editingReport?.year_week || weekInfo.year_week}">
                    </div>
                    <div class="form-group">
                        <label>本周总结 *</label>
                        <textarea id="summary" rows="6" required placeholder="请填写本周工作总结...">${this.editingReport?.summary || ''}</textarea>
                    </div>
                    <div class="form-group">
                        <label>下周计划</label>
                        <textarea id="nextWeekPlan" rows="4" placeholder="请填写下周工作计划...">${this.editingReport?.next_week_plan || ''}</textarea>
                    </div>
                    <div class="form-group">
                        <label>问题与风险</label>
                        <textarea id="issues" rows="3" placeholder="请填写遇到的问题和风险...">${this.editingReport?.issues || ''}</textarea>
                    </div>
                    <div class="form-actions">
                        <button type="submit" class="btn-primary">保存</button>
                        <button type="button" class="btn-secondary" id="cancelBtn">取消</button>
                    </div>
                </form>
            </div>
        `;
        
        document.getElementById('weeklyForm')?.addEventListener('submit', async (e) => {
            e.preventDefault();
            await this.saveWeeklyReport();
        });
        
        document.getElementById('cancelBtn')?.addEventListener('click', () => {
            this.showForm = false;
            this.render();
        });
    }
    
    async saveWeeklyReport() {
        const userId = this.currentUser.role !== 'employee' 
            ? parseInt((document.getElementById('userId') as HTMLSelectElement).value)
            : this.currentUser.id;
        const yearWeek = (document.getElementById('yearWeek') as HTMLInputElement).value;
        const summary = (document.getElementById('summary') as HTMLTextAreaElement).value;
        const nextWeekPlan = (document.getElementById('nextWeekPlan') as HTMLTextAreaElement).value;
        const issues = (document.getElementById('issues') as HTMLTextAreaElement).value;
        
        if (!userId || !summary) {
            alert('请填写必填项');
            return;
        }
        
        const weekInfo = this.getCurrentWeekInfo();
        const data = {
            user_id: userId,
            year_week: yearWeek,
            week_start_date: weekInfo.week_start_date,
            week_end_date: weekInfo.week_end_date,
            summary: summary,
            next_week_plan: nextWeekPlan,
            issues: issues
        };
        
        try {
            if (this.editingReport) {
                await api.put('/weekly-reports', { ...data, id: this.editingReport.id });
                alert('更新成功');
            } else {
                await api.post('/weekly-reports', data);
                alert('创建成功');
            }
            this.showForm = false;
            await this.loadWeeklyReports();
            await this.render();
        } catch (error: any) {
            alert(error.response?.data?.error || '保存失败');
        }
    }
    
    async edit(id: number) {
        const report = this.reports.find(r => r.id === id);
        if (report) {
            this.editingReport = report;
            this.showForm = true;
            await this.renderForm();
        }
    }
    
    async delete(id: number) {
        if (!confirm('确定要删除这条周报吗？')) return;
        try {
            await api.delete('/weekly-reports', { params: { id } });
            alert('删除成功');
            await this.loadWeeklyReports();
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
        delete (window as any).weeklyReport;
    }
}