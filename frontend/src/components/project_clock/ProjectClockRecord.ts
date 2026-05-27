import { api } from '../../services/api';

interface ProjectClockData {
    id: number;
    user_id: number;
    user_name: string;
    team: string;
    project_id: number;
    project_name: string;
    clock_date: string;
    work_type: string;
    start_time: string;
    end_time: string;
    work_hours: number;
    work_content: string;
    status: string;
    remark: string;
}

interface Project {
    id: number;
    project_name: string;
    project_code: string;
}

interface User {
    id: number;
    real_name: string;
    team: string;
}

export class ProjectClockRecord {
    private currentUser: any;
    private records: ProjectClockData[] = [];
    private projects: Project[] = [];
    private users: User[] = [];
    private total: number = 0;
    private page: number = 1;
    private pageSize: number = 20;
    private filters: any = {
        user_id: '',
        team: '',
        start_date: '',
        end_date: ''
    };
    private showForm: boolean = false;
    private editingRecord: ProjectClockData | null = null;
    
    private workTypeOptions: string[] = ['开发', '测试', '会议', '需求分析', '运维', '其他'];
    
    constructor() {
        this.currentUser = JSON.parse(localStorage.getItem('user') || '{}');
    }
    
    async render() {
        const container = document.getElementById('page-content');
        if (!container) return;
        
        await this.loadUsers();
        await this.loadProjects();
        await this.loadProjectClocks();
        
        container.innerHTML = `
            <div class="page-header">
                <h2>项目打卡管理 (OBG打卡)</h2>
                ${this.currentUser.role !== 'employee' ? '<button class="btn-primary" id="createBtn">+ 手动录入项目打卡</button>' : ''}
            </div>
            
            <div class="filter-bar card">
                <div class="filter-row">
                    ${this.currentUser.role !== 'employee' ? `
                    <div class="filter-group">
                        <label>员工</label>
                        <select id="userIdFilter">
                            <option value="">全部</option>
                            ${this.users.map(u => `<option value="${u.id}" ${this.filters.user_id == u.id ? 'selected' : ''}>${u.real_name}</option>`).join('')}
                        </select>
                    </div>
                    <div class="filter-group">
                        <label>团队</label>
                        <input type="text" id="teamFilter" placeholder="团队" value="${this.filters.team}">
                    </div>
                    ` : ''}
                    <div class="filter-group">
                        <label>开始日期</label>
                        <input type="date" id="startDateFilter" value="${this.filters.start_date}">
                    </div>
                    <div class="filter-group">
                        <label>结束日期</label>
                        <input type="date" id="endDateFilter" value="${this.filters.end_date}">
                    </div>
                    <div class="filter-group">
                        <button class="btn-primary" id="searchBtn">搜索</button>
                        <button class="btn-secondary" id="resetBtn">重置</button>
                    </div>
                </div>
            </div>
            
            <div class="card">
                <div class="table-container">
                    <table class="data-table">
                        <thead>
                            <tr>
                                <th>日期</th>
                                <th>员工姓名</th>
                                <th>团队</th>
                                <th>项目名称</th>
                                <th>工作类型</th>
                                <th>工作时长</th>
                                <th>工作内容</th>
                                <th>状态</th>
                                <th>操作</th>
                            </tr>
                        </thead>
                        <tbody>
                            ${this.records.length === 0 ? `
                            <tr>
                                <td colspan="9" style="text-align: center;">暂无数据</td>
                            </tr>
                            ` : this.records.map(record => `
                            <tr>
                                <td>${record.clock_date}</td>
                                <td>${record.user_name}</td>
                                <td>${record.team || '-'}</td>
                                <td>${record.project_name}</td>
                                <td>${record.work_type}</td>
                                <td>${record.work_hours || '-'}</td>
                                <td class="content-cell">${this.truncate(record.work_content, 30)}</td>
                                <td><span class="status-${record.status === '正常' ? 'normal' : 'absent'}">${record.status}</span></td>
                                <td>
                                    <button class="btn-warning btn-sm" onclick="window.projectClockRecord.edit(${record.id})">编辑</button>
                                    <button class="btn-danger btn-sm" onclick="window.projectClockRecord.delete(${record.id})">删除</button>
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
        (window as any).projectClockRecord = this;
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
    
    async loadProjects() {
        try {
            const response = await api.get('/projects');
            this.projects = response.data || [];
        } catch (error) {
            console.error('加载项目列表失败:', error);
        }
    }
    
    async loadProjectClocks() {
        try {
            const params: any = {
                page: this.page,
                page_size: this.pageSize
            };
            
            if (this.currentUser.role === 'employee') {
                // 普通员工只能看自己的项目打卡
            } else {
                if (this.filters.user_id) params.user_id = this.filters.user_id;
                if (this.filters.team) params.team = this.filters.team;
            }
            
            if (this.filters.start_date) params.start_date = this.filters.start_date;
            if (this.filters.end_date) params.end_date = this.filters.end_date;
            
            const response = await api.get('/project-clocks', { params });
            this.records = response.data.list || [];
            this.total = response.data.total || 0;
        } catch (error) {
            console.error('加载项目打卡失败:', error);
            this.records = [];
        }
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
            pages += `<button class="${i === this.page ? 'active' : ''}" onclick="window.projectClockRecord.goToPage(${i})">${i}</button>`;
        }
        
        return `
            <div class="pagination">
                <button onclick="window.projectClockRecord.goToPage(${this.page - 1})" ${this.page <= 1 ? 'disabled' : ''}>上一页</button>
                ${pages}
                <button onclick="window.projectClockRecord.goToPage(${this.page + 1})" ${this.page >= totalPages ? 'disabled' : ''}>下一页</button>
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
                const teamFilter = document.getElementById('teamFilter') as HTMLInputElement;
                const startDateFilter = document.getElementById('startDateFilter') as HTMLInputElement;
                const endDateFilter = document.getElementById('endDateFilter') as HTMLInputElement;
                
                this.filters.user_id = userIdFilter?.value || '';
                this.filters.team = teamFilter?.value || '';
                this.filters.start_date = startDateFilter?.value || '';
                this.filters.end_date = endDateFilter?.value || '';
                this.page = 1;
                this.render();
            };
        }
        
        const resetBtn = document.getElementById('resetBtn');
        if (resetBtn) {
            resetBtn.onclick = () => {
                this.filters = { user_id: '', team: '', start_date: '', end_date: '' };
                this.page = 1;
                this.render();
            };
        }
    }
    
    async showCreateForm() {
        this.editingRecord = null;
        this.showForm = true;
        await this.renderForm();
    }
    
    async renderForm() {
        const container = document.getElementById('page-content');
        if (!container) return;
        
        container.innerHTML = `
            <div class="card">
                <h3>${this.editingRecord ? '编辑项目打卡' : '手动录入项目打卡'}</h3>
                <form id="projectClockForm">
                    ${this.currentUser.role !== 'employee' ? `
                    <div class="form-group">
                        <label>员工 *</label>
                        <select id="userId" required>
                            <option value="">请选择员工</option>
                            ${this.users.map(u => `<option value="${u.id}" ${this.editingRecord?.user_id === u.id ? 'selected' : ''}>${u.real_name} (${u.team || '-'})</option>`).join('')}
                        </select>
                    </div>
                    ` : ''}
                    <div class="form-group">
                        <label>项目 *</label>
                        <select id="projectId" required>
                            <option value="">请选择项目</option>
                            ${this.projects.map(p => `<option value="${p.id}" ${this.editingRecord?.project_id === p.id ? 'selected' : ''}>${p.project_name} (${p.project_code || ''})</option>`).join('')}
                        </select>
                    </div>
                    <div class="form-group">
                        <label>打卡日期 *</label>
                        <input type="date" id="clockDate" required value="${this.editingRecord?.clock_date || new Date().toISOString().split('T')[0]}">
                    </div>
                    <div class="form-row">
                        <div class="form-group">
                            <label>工作类型</label>
                            <select id="workType">
                                ${this.workTypeOptions.map(t => `<option value="${t}" ${this.editingRecord?.work_type === t ? 'selected' : ''}>${t}</option>`).join('')}
                            </select>
                        </div>
                        <div class="form-group">
                            <label>状态</label>
                            <select id="status">
                                <option value="正常" ${this.editingRecord?.status === '正常' ? 'selected' : ''}>正常</option>
                                <option value="缺卡" ${this.editingRecord?.status === '缺卡' ? 'selected' : ''}>缺卡</option>
                            </select>
                        </div>
                    </div>
                    <div class="form-row">
                        <div class="form-group">
                            <label>开始时间</label>
                            <input type="time" id="startTime" value="${this.editingRecord?.start_time || ''}">
                        </div>
                        <div class="form-group">
                            <label>结束时间</label>
                            <input type="time" id="endTime" value="${this.editingRecord?.end_time || ''}">
                        </div>
                        <div class="form-group">
                            <label>工作时长(小时) *</label>
                            <input type="number" id="workHours" step="0.5" required value="${this.editingRecord?.work_hours || ''}">
                        </div>
                    </div>
                    <div class="form-group">
                        <label>工作内容 *</label>
                        <textarea id="workContent" rows="4" required placeholder="请填写项目工作内容...">${this.editingRecord?.work_content || ''}</textarea>
                    </div>
                    <div class="form-group">
                        <label>备注</label>
                        <textarea id="remark" rows="2" placeholder="备注信息...">${this.editingRecord?.remark || ''}</textarea>
                    </div>
                    <div class="form-actions">
                        <button type="submit" class="btn-primary">保存</button>
                        <button type="button" class="btn-secondary" id="cancelBtn">取消</button>
                    </div>
                </form>
            </div>
        `;
        
        // 自动计算工作时长
        const startTime = document.getElementById('startTime') as HTMLInputElement;
        const endTime = document.getElementById('endTime') as HTMLInputElement;
        const workHoursInput = document.getElementById('workHours') as HTMLInputElement;
        
        const calculateHours = () => {
            if (startTime.value && endTime.value) {
                const start = startTime.value.split(':');
                const end = endTime.value.split(':');
                const hours = parseInt(end[0]) - parseInt(start[0]) + (parseInt(end[1]) - parseInt(start[1])) / 60;
                if (hours > 0) workHoursInput.value = hours.toFixed(1);
            }
        };
        
        startTime?.addEventListener('change', calculateHours);
        endTime?.addEventListener('change', calculateHours);
        
        document.getElementById('projectClockForm')?.addEventListener('submit', async (e) => {
            e.preventDefault();
            await this.saveProjectClock();
        });
        
        document.getElementById('cancelBtn')?.addEventListener('click', () => {
            this.showForm = false;
            this.render();
        });
    }
    
    async saveProjectClock() {
        const userId = this.currentUser.role !== 'employee'
            ? parseInt((document.getElementById('userId') as HTMLSelectElement).value)
            : this.currentUser.id;
        const projectId = parseInt((document.getElementById('projectId') as HTMLSelectElement).value);
        const clockDate = (document.getElementById('clockDate') as HTMLInputElement).value;
        const workType = (document.getElementById('workType') as HTMLSelectElement).value;
        const status = (document.getElementById('status') as HTMLSelectElement).value;
        const startTime = (document.getElementById('startTime') as HTMLInputElement).value;
        const endTime = (document.getElementById('endTime') as HTMLInputElement).value;
        const workHours = parseFloat((document.getElementById('workHours') as HTMLInputElement).value || '0');
        const workContent = (document.getElementById('workContent') as HTMLTextAreaElement).value;
        const remark = (document.getElementById('remark') as HTMLTextAreaElement).value;
        
        // 获取项目名称
        const project = this.projects.find(p => p.id === projectId);
        if (!project) {
            alert('请选择项目');
            return;
        }
        
        // 获取员工信息
        let userName = this.currentUser.real_name;
        let team = this.currentUser.team;
        if (this.currentUser.role !== 'employee' && userId) {
            const user = this.users.find(u => u.id === userId);
            if (user) {
                userName = user.real_name;
                team = user.team;
            }
        }
        
        if (!userId || !projectId || !clockDate || !workHours || !workContent) {
            alert('请填写必填项');
            return;
        }
        
        const data = {
            user_id: userId,
            user_name: userName,
            team: team,
            project_id: projectId,
            project_name: project.project_name,
            clock_date: clockDate,
            work_type: workType,
            start_time: startTime || null,
            end_time: endTime || null,
            work_hours: workHours,
            work_content: workContent,
            status: status,
            remark: remark
        };
        
        try {
            if (this.editingRecord) {
                await api.put('/project-clocks', { ...data, id: this.editingRecord.id });
                alert('更新成功');
            } else {
                await api.post('/project-clocks', data);
                alert('创建成功');
            }
            this.showForm = false;
            await this.loadProjectClocks();
            await this.render();
        } catch (error: any) {
            alert(error.response?.data?.error || '保存失败');
        }
    }
    
    async edit(id: number) {
        const record = this.records.find(r => r.id === id);
        if (record) {
            this.editingRecord = record;
            this.showForm = true;
            await this.renderForm();
        }
    }
    
    async delete(id: number) {
        if (!confirm('确定要删除这条项目打卡记录吗？')) return;
        try {
            await api.delete('/project-clocks', { params: { id } });
            alert('删除成功');
            await this.loadProjectClocks();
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
        delete (window as any).projectClockRecord;
    }
}