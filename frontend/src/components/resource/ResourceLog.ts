import { api } from '../../services/api';

interface ResourceLogData {
    id: number;
    resource_id: number;
    resource_name: string;
    action: string;
    operator_name: string;
    before_data: any;
    after_data: any;
    created_at: string;
}

interface Resource {
    id: number;
    resource_name: string;
    resource_type: string;
}

export class ResourceLog {
    private currentUser: any;
    private logs: ResourceLogData[] = [];
    private resources: Resource[] = [];
    private total: number = 0;
    private page: number = 1;
    private pageSize: number = 20;
    private filters: any = {
        resource_id: '',
        start_date: '',
        end_date: ''
    };
    
    constructor() {
        this.currentUser = JSON.parse(localStorage.getItem('user') || '{}');
    }
    
    async render() {
        const container = document.getElementById('page-content');
        if (!container) return;
        
        // 检查权限
        if (this.currentUser.role !== 'admin' && this.currentUser.role !== 'hrbp') {
            container.innerHTML = `
                <div class="card">
                    <h3>权限不足</h3>
                    <p>您没有权限访问资源日志，请联系管理员。</p>
                </div>
            `;
            return;
        }
        
        await this.loadResources();
        await this.loadResourceLogs();
        
        container.innerHTML = `
            <div class="page-header">
                <h2>资源操作日志</h2>
            </div>
            
            <div class="filter-bar card">
                <div class="filter-row">
                    <div class="filter-group">
                        <label>资源</label>
                        <select id="resourceFilter">
                            <option value="">全部</option>
                            ${this.resources.map(r => `<option value="${r.id}" ${String(this.filters.resource_id) === String(r.id) ? 'selected' : ''}>${r.resource_name}</option>`).join('')}
                        </select>
                    </div>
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
                                <th>时间</th>
                                <th>资源</th>
                                <th>操作类型</th>
                                <th>操作人</th>
                                <th>变更详情</th>
                            </tr>
                        </thead>
                        <tbody>
                            ${this.logs.length === 0 ? `
                            <tr>
                                <td colspan="5" style="text-align: center;">暂无日志数据</td>
                            </tr>
                            ` : this.logs.map(log => `
                            <tr>
                                <td>${log.created_at.replace('T', ' ').substring(0, 19)}</td>
                                <td>${log.resource_name || '-'}</td>
                                <td><span class="action-badge action-${this.getActionClass(log.action)}">${log.action}</span></td>
                                <td>${log.operator_name || '-'}</td>
                                <td>
                                    <div class="log-detail">
                                        ${this.renderChangeDetail(log)}
                                    </div>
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
        (window as any).resourceLog = this;
    }
    
    getActionClass(action: string): string {
        const map: Record<string, string> = {
            '创建': 'create',
            '修改': 'update',
            '删除': 'delete',
            '预约': 'book',
            '取消预约': 'cancel'
        };
        return map[action] || 'default';
    }
    
    renderChangeDetail(log: ResourceLogData): string {
        if (log.action === '创建' && log.after_data) {
            return `<span class="detail-text">创建资源: ${log.after_data.resource_name || '-'}</span>`;
        } else if (log.action === '修改' && log.before_data && log.after_data) {
            const changes: string[] = [];
            if (log.before_data.resource_name !== log.after_data.resource_name) {
                changes.push(`名称: ${log.before_data.resource_name} → ${log.after_data.resource_name}`);
            }
            if (log.before_data.status !== log.after_data.status) {
                changes.push(`状态: ${log.before_data.status} → ${log.after_data.status}`);
            }
            return `<span class="detail-text">${changes.join('; ') || '更新了资源信息'}</span>`;
        } else if (log.action === '删除' && log.before_data) {
            return `<span class="detail-text">删除资源: ${log.before_data.resource_name}</span>`;
        } else if (log.action === '预约' && log.after_data) {
            return `<span class="detail-text">预约: ${log.after_data.book_date} ${log.after_data.time_slot} - ${log.after_data.purpose}</span>`;
        } else if (log.action === '取消预约') {
            return `<span class="detail-text">取消预约</span>`;
        }
        return `<span class="detail-text">-</span>`;
    }
    
    async loadResources() {
        try {
            const response = await api.get('/resources', { params: { page: 1, page_size: 100 } });
            this.resources = response.data.list || [];
        } catch (error) {
            console.error('加载资源列表失败:', error);
        }
    }
    
    async loadResourceLogs() {
        try {
            const params: any = {
                page: this.page,
                page_size: this.pageSize
            };
            
            if (this.filters.resource_id) {
                params.resource_id = parseInt(this.filters.resource_id);
            }
            if (this.filters.start_date) params.start_date = this.filters.start_date;
            if (this.filters.end_date) params.end_date = this.filters.end_date;
            
            const response = await api.get('/resource-logs', { params });
            this.logs = response.data.list || [];
            this.total = response.data.total || 0;
        } catch (error) {
            console.error('加载资源日志失败:', error);
            this.logs = [];
        }
    }
    
    renderPagination(): string {
        const totalPages = Math.ceil(this.total / this.pageSize);
        if (totalPages <= 1) return '';
        
        let pages = '';
        for (let i = 1; i <= Math.min(totalPages, 10); i++) {
            pages += `<button class="${i === this.page ? 'active' : ''}" onclick="window.resourceLog.goToPage(${i})">${i}</button>`;
        }
        
        return `
            <div class="pagination">
                <button onclick="window.resourceLog.goToPage(${this.page - 1})" ${this.page <= 1 ? 'disabled' : ''}>上一页</button>
                ${pages}
                <button onclick="window.resourceLog.goToPage(${this.page + 1})" ${this.page >= totalPages ? 'disabled' : ''}>下一页</button>
            </div>
        `;
    }
    
    bindEvents() {
        const searchBtn = document.getElementById('searchBtn');
        if (searchBtn) {
            searchBtn.onclick = () => {
                const resourceFilter = document.getElementById('resourceFilter') as HTMLSelectElement;
                const startDateFilter = document.getElementById('startDateFilter') as HTMLInputElement;
                const endDateFilter = document.getElementById('endDateFilter') as HTMLInputElement;
                
                this.filters.resource_id = resourceFilter?.value || '';
                this.filters.start_date = startDateFilter?.value || '';
                this.filters.end_date = endDateFilter?.value || '';
                this.page = 1;
                this.render();
            };
        }
        
        const resetBtn = document.getElementById('resetBtn');
        if (resetBtn) {
            resetBtn.onclick = () => {
                this.filters = { resource_id: '', start_date: '', end_date: '' };
                this.page = 1;
                this.render();
            };
        }
    }
    
    goToPage(page: number) {
        this.page = page;
        this.render();
    }
    
    destroy() {
        delete (window as any).resourceLog;
    }
}