import { Login } from '../components/auth/Login';
import { DailyReport } from '../components/report/DailyReport';
import { WeeklyReport } from '../components/report/WeeklyReport';
import { ClockRecord } from '../components/clock/ClockRecord';
import { ProjectClockRecord } from '../components/project_clock/ProjectClockRecord';
import { ResourceCalendar } from '../components/resource/ResourceCalendar';
import { ResourceLog } from '../components/resource/ResourceLog';

const routes: Record<string, any> = {
    '/login': Login,
    '/dashboard': DailyReport,
    '/daily-report': DailyReport,
    '/weekly-report': WeeklyReport,
    '/clock': ClockRecord,
    '/project-clock': ProjectClockRecord,
    '/resource': ResourceCalendar,
    '/resource-logs': ResourceLog
};

export const router = {
    currentComponent: null as any,
    
    init() {
        window.addEventListener('popstate', () => this.loadRoute());
        this.loadRoute();
    },
    
    loadRoute() {
        const path = window.location.pathname;
        const Component = routes[path] || routes['/dashboard'];
        
        if (Component) {
            if (this.currentComponent && typeof this.currentComponent.destroy === 'function') {
                this.currentComponent.destroy();
            }
            this.currentComponent = new Component();
            if (typeof this.currentComponent.render === 'function') {
                this.currentComponent.render();
            }
        }
    },
    
    navigate(path: string) {
        window.history.pushState({}, '', path);
        this.loadRoute();
    }
};