import { create } from 'zustand';

interface Task {
  id: string;
  name: string;
  description: string;
  status: string;
  priority: string;
  points_cost: number;
  created_at: string;
  started_at?: string;
  finished_at?: string;
}

interface TaskState {
  tasks: Task[];
  total: number;
  page: number;
  pageSize: number;
  loading: boolean;
  error: string | null;
  setTasks: (tasks: Task[], total: number) => void;
  setPage: (page: number) => void;
  setPageSize: (pageSize: number) => void;
  setLoading: (loading: boolean) => void;
  setError: (error: string | null) => void;
  addTask: (task: Task) => void,
  updateTask: (id: string, updates: Partial<Task>) => void;
  removeTask: (id: string) => void;
  reset: () => void;
}

const initialState = {
  tasks: [],
  total: 0,
  page: 1,
  pageSize: 20,
  loading: false,
  error: null,
};

export const useTaskStore = create<TaskState>()((set) => ({
  ...initialState,
  setTasks: (tasks, total) => set({ tasks, total }),
  setPage: (page) => set({ page }),
  setPageSize: (pageSize) => set({ pageSize }),
  setLoading: (loading) => set({ loading }),
  setError: (error) => set({ error }),
  addTask: (task) => set((state) => ({ tasks: [task, ...state.tasks], total: state.total + 1 })),
  updateTask: (id, updates) =>
    set((state) => ({
      tasks: state.tasks.map((t) => (t.id === id ? { ...t, ...updates } : t)),
    })),
  removeTask: (id) =>
    set((state) => ({
      tasks: state.tasks.filter((t) => t.id !== id),
      total: state.total - 1,
    })),
  reset: () => set(initialState),
}));
