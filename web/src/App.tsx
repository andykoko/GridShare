import React from 'react';
import { Routes, Route, Navigate } from 'react-router-dom';
import { useAuthStore } from './stores/authStore';
import Layout from './components/Layout';
import LoginPage from './pages/LoginPage';
import RegisterPage from './pages/RegisterPage';
import DashboardPage from './pages/DashboardPage';
import TasksPage from './pages/TasksPage';
import TaskSubmitPage from './pages/TaskSubmitPage';
import TaskDetailPage from './pages/TaskDetailPage';
import NodesPage from './pages/NodesPage';
import PointsPage from './pages/PointsPage';
import AdminNodesPage from './pages/AdminNodesPage';

const ProtectedRoute: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const { token } = useAuthStore();
  if (!token) {
    return <Navigate to="/login" replace />;
  }
  return <>{children}</>;
};

const AdminRoute: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const { token, user } = useAuthStore();
  if (!token) {
    return <Navigate to="/login" replace />;
  }
  if (user?.role !== 'admin') {
    return <Navigate to="/dashboard" replace />;
  }
  return <>{children}</>;
};

const App: React.FC = () => {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route path="/register" element={<RegisterPage />} />
      <Route
        path="/"
        element={
          <ProtectedRoute>
            <Layout />
          </ProtectedRoute>
        }
      >
        <Route index element={<Navigate to="/dashboard" replace />} />
        <Route path="dashboard" element={<DashboardPage />} />
        <Route path="tasks" element={<TasksPage />} />
        <Route path="tasks/submit" element={<TaskSubmitPage />} />
        <Route path="tasks/:id" element={<TaskDetailPage />} />
        <Route path="nodes" element={<NodesPage />} />
        <Route path="points" element={<PointsPage />} />
        <Route
          path="admin/nodes"
          element={
            <AdminRoute>
              <AdminNodesPage />
            </AdminRoute>
          }
        />
      </Route>
    </Routes>
  );
};

export default App;
