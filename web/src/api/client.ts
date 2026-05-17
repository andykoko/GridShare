import axios from 'axios';
import { useAuthStore } from '../stores/authStore';

const API_BASE_URL = '/api/v1';

const apiClient = axios.create({
  baseURL: API_BASE_URL,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor to add auth token
apiClient.interceptors.request.use(
  (config) => {
    const token = useAuthStore.getState().token;
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error),
);

// Response interceptor for error handling
apiClient.interceptors.response.use(
  (response) => {
    const data = response.data;
    if (data.code !== undefined && data.code !== 0) {
      return Promise.reject(new Error(data.message || 'Request failed'));
    }
    return response;
  },
  (error) => {
    if (error.response?.status === 401) {
      useAuthStore.getState().logout();
      window.location.href = '/login';
    }
    return Promise.reject(error);
  },
);

// Auth API
export const authApi = {
  register: (data: { username: string; email: string; password: string; role: string }) =>
    apiClient.post('/auth/register', data),
  login: (data: { username: string; password: string }) =>
    apiClient.post('/auth/login', data),
  refresh: (refreshToken: string) =>
    apiClient.post('/auth/refresh', { refresh_token: refreshToken }),
  getMe: () => apiClient.get('/auth/me'),
};

// Task API
export const taskApi = {
  submit: (data: Record<string, unknown>) => apiClient.post('/tasks', data),
  list: (params?: Record<string, unknown>) => apiClient.get('/tasks', { params }),
  getById: (id: string) => apiClient.get(`/tasks/${id}`),
  cancel: (id: string) => apiClient.put(`/tasks/${id}/cancel`),
  delete: (id: string) => apiClient.delete(`/tasks/${id}`),
  retry: (id: string) => apiClient.post(`/tasks/${id}/retry`),
  getLogs: (id: string) => apiClient.get(`/tasks/${id}/logs`),
};

// Node API
export const nodeApi = {
  register: (data: Record<string, unknown>) => apiClient.post('/nodes/register', data),
  list: () => apiClient.get('/nodes'),
  getById: (id: string) => apiClient.get(`/nodes/${id}`),
  updateStatus: (id: string, status: string) => apiClient.put(`/nodes/${id}/status`, { status }),
  heartbeat: (id: string, resources: Record<string, unknown>) =>
    apiClient.put(`/nodes/${id}/heartbeat`, { resources, timestamp: new Date().toISOString() }),
  delete: (id: string) => apiClient.delete(`/nodes/${id}`),
  getStats: (id: string) => apiClient.get(`/nodes/${id}/stats`),
  listAll: (params?: Record<string, unknown>) => apiClient.get('/admin/nodes', { params }),
};

// Points API
export const pointsApi = {
  getBalance: (userId: string) => apiClient.get(`/users/${userId}/points`),
  getHistory: (userId: string, params?: Record<string, unknown>) =>
    apiClient.get(`/users/${userId}/points/history`, { params }),
  transfer: (data: { to_user_id: string; amount: number }) =>
    apiClient.post('/points/transfer', data),
};

// Admin API
export const adminApi = {
  getStats: () => apiClient.get('/admin/stats'),
  listNodes: (params?: Record<string, unknown>) => apiClient.get('/admin/nodes', { params }),
  listTasks: (params?: Record<string, unknown>) => apiClient.get('/admin/tasks', { params }),
  disableNode: (id: string) => apiClient.put(`/admin/nodes/${id}/disable`),
};

export default apiClient;
