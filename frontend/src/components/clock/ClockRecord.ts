import { api } from '../../services/api';

interface ClockRecordData {
    id: number;
    user_id: number;
    user_name: string;
    team: string;
    clock_date: string;
    work_type: string;
    clock_in_time: string;
    clock_out_time: string;
    work_hours: number;
    status: string;
    remark: string;
}

interface User {
    id: number;
    real_name: string;
    team: string;
}

export class ClockRecord {
    private currentUser: any;
    private records: ClockRecordData[] = [];
    private users: User[] = [];
    private total: number = 0;
    private page: number = 1;
    private pageSize: number = 20;
    private filters: any = {
        user_id: '',
        team: '',
        start_date: '',
        end_date: '',
        status: ''
    };
    private showForm: boolean = false;
    private editingRecord: ClockRecordData | null = null;
    
    private statusOptions: string[] = ['正常', '迟到', '早退', '缺卡', '请假', '出差', '外勤'];
    private workTypeOptions: string[] = ['正常班', '加班', '值班', '外勤', '培训'];
    
    constructor() {
        this.currentUser = JSON.parse(localStorage.getItem('user') || '{}');
    }
    
    async render() {
        const container = document.getElementById('page-content');
        if (!container) return;
        
        await this.loadUsers();
        await this.loadClockRecords();
        
        container.innerHTML = `
            <div class="page-header">
                <h2>普通打卡管理</h2>
                ${this.currentUser.role !== 'employee' ? '<button class="btn-primary" id="createBtn">+ 手动录入打卡</button>' : ''}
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
                        <label>状态</label>
                        <select id="statusFilter">
                            <option value="">全部</option>
                            ${this.statusOptions.map(s => `<option value="${s}" ${this.filters.status === s ? 'selected' : ''}>${s}</option>`).join('')}
                        </select>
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
                                <th>工作类型</th>
                                <th>上班时间</th>
                                <th>下班时间</th>
                                <th>工作时长</th>
                                <th>状态</th>
                                <th>备注</th>
                                <th>操作</th>
                            </tr>
                        </thead>
                        <tbody>
                            ${this.records.length === 0 ? `
                            <tr>
                                <td colspan="10" style="text-align: center;">暂无数据</td>
                            </tr>
                            ` : this.records.map(record => `
                            <tr>
                                <td>${record.clock_date}</td>
                                <td>${record.user_name}</td>
                                <td>${record.team || '-'}</td>
                                <td>${record.work_type}</td>
                                <td>${record.clock_in_time || '-'}</td>
                                <td>${record.clock_out_time || '-'}</td>
                                <td>${record.work_hours || '-'}</td>
                                <td><span class="status-${this.getStatusClass(record.status)}">${record.status}</span></td>
                                <td class="content-cell">${this.truncate(record.remark, 20)}</td>
                                <td>
                                    <button class="btn-warning btn-sm" onclick="window.clockRecord.edit(${record.id})">编辑</button>
                                    <button class="btn-danger btn-sm" onclick="window.clockRecord.delete(${record.id})">删除</button>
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
        (window as any).clockRecord = this;
    }
    
    getStatusClass(status: string): string {
        const map: Record<string, string> = {
            '正常': 'normal',
            '迟到': 'late',
            '缺卡': 'absent',
            '请假': 'leave'
        };
        return map[status] || 'normal';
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
    
    async loadClockRecords() {
        try {
            const params: any = {
                page: this.page,
                page_size: this.pageSize
            };
            
            if (this.currentUser.role === 'employee') {
                // 普通员工只能看自己的打卡
            } else {
                if (this.filters.user_id) params.user_id = this.filters.user_id;
                if (this.filters.team) params.team = this.filters.team;
            }
            
            if (this.filters.start_date) params.start_date = this.filters.start_date;
            if (this.filters.end_date) params.end_date = this.filters.end_date;
            if (this.filters.status) params.status = this.filters.status;
            
            const response = await api.get('/clock-records', { params });
            this.records = response.data.list || [];
            this.total = response.data.total || 0;
        } catch (error) {
            console.error('加载打卡记录失败:', error);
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
            pages += `<button class="${i === this.page ? 'active' : ''}" onclick="window.clockRecord.goToPage(${i})">${i}</button>`;
        }
        
        return `
            <div class="pagination">
                <button onclick="window.clockRecord.goToPage(${this.page - 1})" ${this.page <= 1 ? 'disabled' : ''}>上一页</button>
                ${pages}
                <button onclick="window.clockRecord.goToPage(${this.page + 1})" ${this.page >= totalPages ? 'disabled' : ''}>下一页</button>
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
                const statusFilter = document.getElementById('statusFilter') as HTMLSelectElement;
                
                this.filters.user_id = userIdFilter?.value || '';
                this.filters.team = teamFilter?.value || '';
                this.filters.start_date = startDateFilter?.value || '';
                this.filters.end_date = endDateFilter?.value || '';
                this.filters.status = statusFilter?.value || '';
                this.page = 1;
                this.render();
            };
        }
        
        const resetBtn = document.getElementById('resetBtn');
        if (resetBtn) {
            resetBtn.onclick = () => {
                this.filters = { user_id: '', team: '', start_date: '', end_date: '', status: '' };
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
                <h3>${this.editingRecord ? '编辑打卡记录' : '手动录入打卡'}</h3>
                <form id="clockForm">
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
                            <label>状态 *</label>
                            <select id="status" required>
                                ${this.statusOptions.map(s => `<option value="${s}" ${this.editingRecord?.status === s ? 'selected' : ''}>${s}</option>`).join('')}
                            </select>
                        </div>
                    </div>
                    <div class="form-row">
                        <div class="form-group">
                            <label>上班时间</label>
                            <input type="time" id="clockInTime" value="${this.editingRecord?.clock_in_time || ''}">
                        </div>
                        <div class="form-group">
                            <label>下班时间</label>
                            <input type="time" id="clockOutTime" value="${this.editingRecord?.clock_out_time || ''}">
                        </div>
                        <div class="form-group">
                            <label>工作时长(小时)</label>
                            <input type="number" id="workHours" step="0.5" value="${this.editingRecord?.work_hours || ''}">
                        </div>
                    </div>
                    <div class="form-group">
                        <label>备注</label>
                        <textarea id="remark" rows="3" placeholder="备注信息...">${this.editingRecord?.remark || ''}</textarea>
                    </div>
                    <div class="form-actions">
                        <button type="submit" class="btn-primary">保存</button>
                        <button type="button" class="btn-secondary" id="cancelBtn">取消</button>
                    </div>
                </form>
            </div>
        `;
        
        // 自动计算工作时长
        const clockInTime = document.getElementById('clockInTime') as HTMLInputElement;
        const clockOutTime = document.getElementById('clockOutTime') as HTMLInputElement;
        const workHoursInput = document.getElementById('workHours') as HTMLInputElement;
        
        const calculateHours = () => {
            if (clockInTime.value && clockOutTime.value) {
                const start = clockInTime.value.split(':');
                const end = clockOutTime.value.split(':');
                const hours = parseInt(end[0]) - parseInt(start[0]) + (parseInt(end[1]) - parseInt(start[1])) / 60;
                if (hours > 0) workHoursInput.value = hours.toFixed(1);
            }
        };
        
        clockInTime?.addEventListener('change', calculateHours);
        clockOutTime?.addEventListener('change', calculateHours);
        
        document.getElementById('clockForm')?.addEventListener('submit', async (e) => {
            e.preventDefault();
            await this.saveClockRecord();
        });
        
        document.getElementById('cancelBtn')?.addEventListener('click', () => {
            this.showForm = false;
            this.render();
        });
    }
    
    async saveClockRecord() {
        const userId = this.currentUser.role !== 'employee'
            ? parseInt((document.getElementById('userId') as HTMLSelectElement).value)
            : this.currentUser.id;
        const clockDate = (document.getElementById('clockDate') as HTMLInputElement).value;
        const workType = (document.getElementById('workType') as HTMLSelectElement).value;
        const status = (document.getElementById('status') as HTMLSelectElement).value;
        const clockInTime = (document.getElementById('clockInTime') as HTMLInputElement).value;
        const clockOutTime = (document.getElementById('clockOutTime') as HTMLInputElement).value;
        const workHours = parseFloat((document.getElementById('workHours') as HTMLInputElement).value || '0');
        const remark = (document.getElementById('remark') as HTMLTextAreaElement).value;
        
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
        
        if (!userId || !clockDate || !status) {
            alert('请填写必填项');
            return;
        }
        
        const data = {
            user_id: userId,
            user_name: userName,
            team: team,
            clock_date: clockDate,
            work_type: workType,
            clock_in_time: clockInTime || null,
            clock_out_time: clockOutTime || null,
            work_hours: workHours,
            status: status,
            remark: remark
        };
        
        try {
            if (this.editingRecord) {
                await api.put('/clock-records', { ...data, id: this.editingRecord.id });
                alert('更新成功');
            } else {
                await api.post('/clock-records', data);
                alert('创建成功');
            }
            this.showForm = false;
            await this.loadClockRecords();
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
        if (!confirm('确定要删除这条打卡记录吗？')) return;
        try {
            await api.delete('/clock-records', { params: { id } });
            alert('删除成功');
            await this.loadClockRecords();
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
        delete (window as any).clockRecord;
    }
}