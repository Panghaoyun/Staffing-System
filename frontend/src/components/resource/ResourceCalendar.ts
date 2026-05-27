import { api } from '../../services/api';

interface Resource {
    id: number;
    resource_name: string;
    resource_type: string;
    location: string;
    capacity: number;
    status: string;
}

interface Booking {
    id: number;
    resource_id: number;
    resource_name: string;
    user_name: string;
    book_date: string;
    time_slot: string;
    start_time: string;
    end_time: string;
    purpose: string;
    status: string;
}

export class ResourceCalendar {
    private currentUser: any;
    private resources: Resource[] = [];
    private bookings: Booking[] = [];
    private selectedResourceId: number | null = null;
    private currentDate: Date = new Date();
    private selectedDate: string = '';
    
    constructor() {
        this.currentUser = JSON.parse(localStorage.getItem('user') || '{}');
    }
    
    async render() {
        const container = document.getElementById('page-content');
        if (!container) return;
        
        await this.loadResources();
        await this.loadBookings();
        
        container.innerHTML = `
            <div class="page-header">
                <h2>资源日历</h2>
            </div>
            <div class="resource-layout">
                <div class="resource-sidebar card">
                    <h3>资源列表</h3>
                    <div class="resource-list">
                        ${this.resources.map(resource => `
                            <div class="resource-item ${this.selectedResourceId === resource.id ? 'active' : ''}" 
                                 onclick="window.resourceCalendar.selectResource(${resource.id})">
                                <div class="resource-name">${resource.resource_name}</div>
                                <div class="resource-info">${resource.resource_type} | ${resource.location || '-'}</div>
                                <div class="resource-status ${resource.status === '可用' ? 'available' : 'maintenance'}">${resource.status}</div>
                            </div>
                        `).join('')}
                    </div>
                </div>
                <div class="calendar-main">
                    <div class="calendar-header card">
                        <button class="btn-secondary" id="prevMonthBtn">&lt; 上月</button>
                        <h3>${this.currentDate.getFullYear()}年${this.currentDate.getMonth() + 1}月</h3>
                        <button class="btn-secondary" id="nextMonthBtn">下月 &gt;</button>
                        <button class="btn-primary" id="todayBtn">今天</button>
                    </div>
                    <div class="calendar-grid card">
                        ${this.renderCalendar()}
                    </div>
                </div>
            </div>
        `;
        
        this.bindEvents();
        (window as any).resourceCalendar = this;
    }
    
    async loadResources() {
        try {
            const response = await api.get('/resources', { params: { page: 1, page_size: 100 } });
            this.resources = response.data.list || [];
            if (this.resources.length > 0 && !this.selectedResourceId) {
                this.selectedResourceId = this.resources[0].id;
            }
        } catch (error) {
            console.error('加载资源失败:', error);
        }
    }
    
    async loadBookings() {
        if (!this.selectedResourceId) return;
        
        const year = this.currentDate.getFullYear();
        const month = this.currentDate.getMonth() + 1;
        const startDate = `${year}-${String(month).padStart(2, '0')}-01`;
        const endDate = `${year}-${String(month).padStart(2, '0')}-${new Date(year, month, 0).getDate()}`;
        
        try {
            const response = await api.get('/resource-bookings', {
                params: {
                    resource_id: this.selectedResourceId,
                    start_date: startDate,
                    end_date: endDate,
                    page: 1,
                    page_size: 100
                }
            });
            this.bookings = response.data.list || [];
        } catch (error) {
            console.error('加载预约失败:', error);
        }
    }
    
    renderCalendar(): string {
        const year = this.currentDate.getFullYear();
        const month = this.currentDate.getMonth();
        const firstDay = new Date(year, month, 1);
        const lastDay = new Date(year, month + 1, 0);
        const startWeekday = firstDay.getDay();
        const daysInMonth = lastDay.getDate();
        
        let html = '<div class="calendar-weekdays">';
        const weekdays = ['日', '一', '二', '三', '四', '五', '六'];
        weekdays.forEach(day => {
            html += `<div class="weekday">${day}</div>`;
        });
        html += '</div><div class="calendar-days">';
        
        for (let i = 0; i < startWeekday; i++) {
            html += '<div class="calendar-day empty"></div>';
        }
        
        for (let day = 1; day <= daysInMonth; day++) {
            const dateStr = `${year}-${String(month + 1).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
            const dayBookings = this.bookings.filter(b => b.book_date === dateStr);
            const isToday = dateStr === new Date().toISOString().split('T')[0];
            
            html += `
                <div class="calendar-day ${isToday ? 'today' : ''}" onclick="window.resourceCalendar.openBookingForm('${dateStr}')">
                    <div class="day-number">${day}</div>
                    <div class="day-bookings">
                        ${dayBookings.map(b => `
                            <div class="booking-tag ${b.status === '已预约' ? 'booked' : 'cancelled'}">
                                ${b.time_slot}: ${b.purpose}
                            </div>
                        `).join('')}
                    </div>
                </div>
            `;
        }
        
        html += '</div>';
        return html;
    }
    
    bindEvents() {
        const prevBtn = document.getElementById('prevMonthBtn');
        const nextBtn = document.getElementById('nextMonthBtn');
        const todayBtn = document.getElementById('todayBtn');
        
        if (prevBtn) prevBtn.onclick = () => { this.currentDate.setMonth(this.currentDate.getMonth() - 1); this.refresh(); };
        if (nextBtn) nextBtn.onclick = () => { this.currentDate.setMonth(this.currentDate.getMonth() + 1); this.refresh(); };
        if (todayBtn) todayBtn.onclick = () => { this.currentDate = new Date(); this.refresh(); };
    }
    
    async selectResource(resourceId: number) {
        this.selectedResourceId = resourceId;
        await this.loadBookings();
        await this.render();
    }
    
    async refresh() {
        await this.loadBookings();
        await this.render();
    }
    
    async openBookingForm(date: string) {
        this.selectedDate = date;
        const container = document.getElementById('page-content');
        if (!container) return;
        
        const selectedResource = this.resources.find(r => r.id === this.selectedResourceId);
        
        container.innerHTML = `
            <div class="card">
                <h3>预约资源</h3>
                <form id="bookingForm">
                    <div class="form-group"><label>资源</label><input type="text" readonly value="${selectedResource?.resource_name || ''}"></div>
                    <div class="form-group"><label>预约日期</label><input type="text" readonly value="${date}"></div>
                    <div class="form-group">
                        <label>时间段 *</label>
                        <select id="timeSlot" required>
                            <option value="全天">全天</option>
                            <option value="上午">上午 (09:00-12:00)</option>
                            <option value="下午">下午 (14:00-18:00)</option>
                            <option value="晚上">晚上 (19:00-21:00)</option>
                        </select>
                    </div>
                    <div class="form-group"><label>用途 *</label><input type="text" id="purpose" required placeholder="请填写预约用途"></div>
                    <div class="form-group"><label>备注</label><textarea id="remark" rows="3" placeholder="备注信息..."></textarea></div>
                    <div class="form-actions">
                        <button type="submit" class="btn-primary">提交预约</button>
                        <button type="button" class="btn-secondary" id="cancelBtn">取消</button>
                    </div>
                </form>
            </div>
        `;
        
        document.getElementById('bookingForm')?.addEventListener('submit', async (e) => {
            e.preventDefault();
            await this.createBooking();
        });
        document.getElementById('cancelBtn')?.addEventListener('click', () => { this.render(); });
    }
    
    async createBooking() {
        const timeSlot = (document.getElementById('timeSlot') as HTMLSelectElement).value;
        const purpose = (document.getElementById('purpose') as HTMLInputElement).value;
        const remark = (document.getElementById('remark') as HTMLTextAreaElement).value;
        
        if (!purpose) { alert('请填写用途'); return; }
        
        const selectedResource = this.resources.find(r => r.id === this.selectedResourceId);
        
        try {
            await api.post('/resource-bookings', {
                resource_id: this.selectedResourceId,
                resource_name: selectedResource?.resource_name,
                book_date: this.selectedDate,
                time_slot: timeSlot,
                purpose: purpose,
                remark: remark
            });
            alert('预约成功');
            await this.loadBookings();
            await this.render();
        } catch (error: any) {
            alert(error.response?.data?.error || '预约失败');
        }
    }
    
    destroy() {
        delete (window as any).resourceCalendar;
    }
}