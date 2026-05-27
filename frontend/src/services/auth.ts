import { api } from './api';

interface LoginResponse {
    token: string;
    user: {
        id: number;
        username: string;
        real_name: string;
        email: string;
        team: string;
        role: string;
    };
}

export class AuthService {
    async login(username: string, password: string): Promise<LoginResponse> {
        const response = await fetch('/api/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, password })
        });
        
        if (!response.ok) {
            throw new Error('登录失败');
        }
        
        const data = await response.json();
        localStorage.setItem('token', data.token);
        localStorage.setItem('user', JSON.stringify(data.user));
        return data;
    }
    
    logout(): void {
        localStorage.removeItem('token');
        localStorage.removeItem('user');
        window.location.href = '/login';
    }
    
    getToken(): string | null {
        return localStorage.getItem('token');
    }
    
    getCurrentUser(): any {
        const user = localStorage.getItem('user');
        return user ? JSON.parse(user) : null;
    }
    
    setCurrentUser(user: any): void {
        localStorage.setItem('user', JSON.stringify(user));
    }
    
    isLoggedIn(): boolean {
        return !!this.getToken();
    }
    
    async getCurrentUserFromAPI(): Promise<any> {
        const response = await api.get('/user/me');
        return response.data;
    }
}