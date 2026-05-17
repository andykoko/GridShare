import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Box,
  Grid,
  Card,
  CardContent,
  Typography,
  Button,
  LinearProgress,
  Chip,
} from '@mui/material';
import {
  Assignment as TaskIcon,
  Computer as NodeIcon,
  AccountBalanceWallet as PointsIcon,
  AddTask as SubmitIcon,
} from '@mui/icons-material';
import { useAuthStore } from '../stores/authStore';
import { taskApi, nodeApi, adminApi } from '../api/client';

interface DashboardStats {
  totalUsers: number;
  totalNodes: number;
  totalTasks: number;
  onlineNodes: number;
}

const DashboardPage: React.FC = () => {
  const navigate = useNavigate();
  const { user } = useAuthStore();
  const [stats, setStats] = useState<DashboardStats>({ totalUsers: 0, totalNodes: 0, totalTasks: 0, onlineNodes: 0 });
  const [recentTasks, setRecentTasks] = useState<Array<Record<string, unknown>>>([]);
  const [nodes, setNodes] = useState<Array<Record<string, unknown>>>([]);

  useEffect(() => {
    const fetchData = async () => {
      try {
        if (user?.role === 'admin') {
          const statsRes = await adminApi.getStats();
          setStats(statsRes.data.data);
        }
        const tasksRes = await taskApi.list({ page: 1, page_size: 5 });
        setRecentTasks(tasksRes.data.data?.items || []);
        const nodesRes = await nodeApi.list();
        setNodes(nodesRes.data.data || []);
      } catch {
        // Silently handle errors
      }
    };
    fetchData();
  }, [user]);

  const getStatusColor = (status: string) => {
    const map: Record<string, 'default' | 'primary' | 'secondary' | 'error' | 'info' | 'success' | 'warning'> = {
      pending: 'warning',
      scheduled: 'info',
      running: 'primary',
      success: 'success',
      failed: 'error',
      timeout: 'error',
      cancelled: 'default',
    };
    return map[status] || 'default';
  };

  return (
    <Box>
      <Box sx={{ mb: 3, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <Box>
          <Typography variant="h4" fontWeight={700}>
            Dashboard
          </Typography>
          <Typography variant="body1" color="text.secondary">
            Welcome back, {user?.username}!
          </Typography>
        </Box>
        <Button
          variant="contained"
          startIcon={<SubmitIcon />}
          onClick={() => navigate('/tasks/submit')}
          size="large"
        >
          Submit Task
        </Button>
      </Box>

      <Grid container spacing={3} sx={{ mb: 3 }}>
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardContent>
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1 }}>
                <PointsIcon color="primary" />
                <Typography variant="body2" color="text.secondary">
                  Points Balance
                </Typography>
              </Box>
              <Typography variant="h4" fontWeight={700}>
                {user?.points ?? 0}
              </Typography>
            </CardContent>
          </Card>
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardContent>
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1 }}>
                <TaskIcon color="secondary" />
                <Typography variant="body2" color="text.secondary">
                  Total Tasks
                </Typography>
              </Box>
              <Typography variant="h4" fontWeight={700}>
                {stats.totalTasks}
              </Typography>
            </CardContent>
          </Card>
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardContent>
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1 }}>
                <NodeIcon color="success" />
                <Typography variant="body2" color="text.secondary">
                  My Nodes
                </Typography>
              </Box>
              <Typography variant="h4" fontWeight={700}>
                {nodes.length}
              </Typography>
            </CardContent>
          </Card>
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardContent>
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1 }}>
                <NodeIcon sx={{ color: '#4caf50' }} />
                <Typography variant="body2" color="text.secondary">
                  Online Nodes
                </Typography>
              </Box>
              <Typography variant="h4" fontWeight={700}>
                {nodes.filter((n: Record<string, unknown>) => n.status === 'online').length}
              </Typography>
            </CardContent>
          </Card>
        </Grid>
      </Grid>

      <Grid container spacing={3}>
        <Grid item xs={12} md={8}>
          <Card>
            <CardContent>
              <Typography variant="h6" fontWeight={600} sx={{ mb: 2 }}>
                Recent Tasks
              </Typography>
              {recentTasks.length === 0 ? (
                <Box sx={{ textAlign: 'center', py: 4 }}>
                  <Typography color="text.secondary">No tasks yet</Typography>
                  <Button variant="outlined" sx={{ mt: 2 }} onClick={() => navigate('/tasks/submit')}>
                    Submit your first task
                  </Button>
                </Box>
              ) : (
                recentTasks.map((task: Record<string, unknown>) => (
                  <Box
                    key={task.id as string}
                    sx={{
                      display: 'flex',
                      justifyContent: 'space-between',
                      alignItems: 'center',
                      py: 1.5,
                      borderBottom: '1px solid',
                      borderColor: 'divider',
                      cursor: 'pointer',
                      '&:hover': { bgcolor: 'action.hover' },
                    }}
                    onClick={() => navigate(`/tasks/${task.id}`)}
                  >
                    <Box>
                      <Typography fontWeight={500}>{task.name as string}</Typography>
                      <Typography variant="body2" color="text.secondary">
                        {task.priority as string} priority
                      </Typography>
                    </Box>
                    <Chip
                      label={task.status as string}
                      color={getStatusColor(task.status as string)}
                      size="small"
                    />
                  </Box>
                ))
              )}
            </CardContent>
          </Card>
        </Grid>
        <Grid item xs={12} md={4}>
          <Card>
            <CardContent>
              <Typography variant="h6" fontWeight={600} sx={{ mb: 2 }}>
                My Nodes
              </Typography>
              {nodes.length === 0 ? (
                <Box sx={{ textAlign: 'center', py: 4 }}>
                  <Typography color="text.secondary">No nodes registered</Typography>
                </Box>
              ) : (
                nodes.slice(0, 5).map((node: Record<string, unknown>) => (
                  <Box
                    key={node.id as string}
                    sx={{
                      display: 'flex',
                      justifyContent: 'space-between',
                      alignItems: 'center',
                      py: 1.5,
                      borderBottom: '1px solid',
                      borderColor: 'divider',
                    }}
                  >
                    <Box>
                      <Typography fontWeight={500}>{node.name as string}</Typography>
                      <Typography variant="body2" color="text.secondary">
                        {node.platform as string}/{node.arch as string}
                      </Typography>
                    </Box>
                    <Chip
                      label={node.status as string}
                      color={node.status === 'online' ? 'success' : 'default'}
                      size="small"
                    />
                  </Box>
                ))
              )}
            </CardContent>
          </Card>
          <Card sx={{ mt: 3 }}>
            <CardContent>
              <Typography variant="h6" fontWeight={600} sx={{ mb: 1 }}>
                Points Summary
              </Typography>
              <Box sx={{ mt: 2 }}>
                <Box sx={{ display: 'flex', justifyContent: 'space-between', mb: 1 }}>
                  <Typography variant="body2" color="text.secondary">Earned</Typography>
                  <Typography variant="body2" fontWeight={600} color="success.main">
                    +{user?.total_earned ?? 0}
                  </Typography>
                </Box>
                <Box sx={{ display: 'flex', justifyContent: 'space-between', mb: 1 }}>
                  <Typography variant="body2" color="text.secondary">Spent</Typography>
                  <Typography variant="body2" fontWeight={600} color="error.main">
                    -{user?.total_spent ?? 0}
                  </Typography>
                </Box>
                <LinearProgress
                  variant="determinate"
                  value={user?.total_earned ? (user.points / user.total_earned) * 100 : 0}
                  sx={{ mt: 1, mb: 1 }}
                />
                <Typography variant="body2" color="text.secondary">
                  Balance: {user?.points ?? 0} pts
                </Typography>
              </Box>
            </CardContent>
          </Card>
        </Grid>
      </Grid>
    </Box>
  );
};

export default DashboardPage;
