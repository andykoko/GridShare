import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Box,
  Button,
  Card,
  CardContent,
  Chip,
  IconButton,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Typography,
  FormControl,
  InputLabel,
  Select,
  MenuItem,
  SelectChangeEvent,
} from '@mui/material';
import {
  Add as AddIcon,
  Refresh as RefreshIcon,
  Cancel as CancelIcon,
  Delete as DeleteIcon,
  Replay as RetryIcon,
} from '@mui/icons-material';
import { taskApi } from '../api/client';
import { useTaskStore } from '../stores/taskStore';

const TasksPage: React.FC = () => {
  const navigate = useNavigate();
  const { tasks, total, page, pageSize, loading, setTasks, setPage, setLoading } = useTaskStore();
  const [statusFilter, setStatusFilter] = useState('');

  const fetchTasks = async () => {
    setLoading(true);
    try {
      const params: Record<string, unknown> = { page, page_size: pageSize };
      if (statusFilter) params.status = statusFilter;
      const res = await taskApi.list(params);
      const data = res.data.data;
      setTasks(data?.items || [], data?.total || 0);
    } catch {
      // Handle error
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchTasks();
  }, [page, statusFilter]);

  const handleCancel = async (id: string) => {
    try {
      await taskApi.cancel(id);
      fetchTasks();
    } catch {
      // Handle error
    }
  };

  const handleDelete = async (id: string) => {
    try {
      await taskApi.delete(id);
      fetchTasks();
    } catch {
      // Handle error
    }
  };

  const handleRetry = async (id: string) => {
    try {
      await taskApi.retry(id);
      fetchTasks();
    } catch {
      // Handle error
    }
  };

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
        <Typography variant="h4" fontWeight={700}>
          My Tasks
        </Typography>
        <Button variant="contained" startIcon={<AddIcon />} onClick={() => navigate('/tasks/submit')}>
          Submit Task
        </Button>
      </Box>

      <Card>
        <CardContent>
          <Box sx={{ display: 'flex', justifyContent: 'space-between', mb: 2 }}>
            <FormControl size="small" sx={{ minWidth: 150 }}>
              <InputLabel>Status</InputLabel>
              <Select
                value={statusFilter}
                label="Status"
                onChange={(e: SelectChangeEvent) => setStatusFilter(e.target.value)}
              >
                <MenuItem value="">All</MenuItem>
                <MenuItem value="pending">Pending</MenuItem>
                <MenuItem value="scheduled">Scheduled</MenuItem>
                <MenuItem value="running">Running</MenuItem>
                <MenuItem value="success">Success</MenuItem>
                <MenuItem value="failed">Failed</MenuItem>
                <MenuItem value="timeout">Timeout</MenuItem>
                <MenuItem value="cancelled">Cancelled</MenuItem>
              </Select>
            </FormControl>
            <IconButton onClick={fetchTasks}>
              <RefreshIcon />
            </IconButton>
          </Box>

          <TableContainer>
            <Table>
              <TableHead>
                <TableRow>
                  <TableCell>Name</TableCell>
                  <TableCell>Priority</TableCell>
                  <TableCell>Status</TableCell>
                  <TableCell>Points Cost</TableCell>
                  <TableCell>Created</TableCell>
                  <TableCell align="right">Actions</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {tasks.map((task) => (
                  <TableRow
                    key={task.id}
                    hover
                    sx={{ cursor: 'pointer' }}
                    onClick={() => navigate(`/tasks/${task.id}`)}
                  >
                    <TableCell>
                      <Typography fontWeight={500}>{task.name}</Typography>
                    </TableCell>
                    <TableCell>
                      <Chip label={task.priority} size="small" variant="outlined" />
                    </TableCell>
                    <TableCell>
                      <Chip label={task.status} color={getStatusColor(task.status)} size="small" />
                    </TableCell>
                    <TableCell>{task.points_cost} pts</TableCell>
                    <TableCell>{new Date(task.created_at).toLocaleDateString()}</TableCell>
                    <TableCell align="right">
                      {(task.status === 'pending' || task.status === 'scheduled') && (
                        <IconButton
                          size="small"
                          onClick={(e) => { e.stopPropagation(); handleCancel(task.id); }}
                          title="Cancel"
                        >
                          <CancelIcon fontSize="small" />
                        </IconButton>
                      )}
                      {(task.status === 'failed' || task.status === 'timeout') && (
                        <IconButton
                          size="small"
                          onClick={(e) => { e.stopPropagation(); handleRetry(task.id); }}
                          title="Retry"
                        >
                          <RetryIcon fontSize="small" />
                        </IconButton>
                      )}
                      {task.status !== 'running' && (
                        <IconButton
                          size="small"
                          onClick={(e) => { e.stopPropagation(); handleDelete(task.id); }}
                          title="Delete"
                        >
                          <DeleteIcon fontSize="small" />
                        </IconButton>
                      )}
                    </TableCell>
                  </TableRow>
                ))}
                {tasks.length === 0 && (
                  <TableRow>
                    <TableCell colSpan={6} align="center" sx={{ py: 4 }}>
                      <Typography color="text.secondary">No tasks found</Typography>
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
          </TableContainer>

          {total > pageSize && (
            <Box sx={{ display: 'flex', justifyContent: 'center', mt: 2, gap: 1 }}>
              <Button disabled={page <= 1} onClick={() => setPage(page - 1)}>Previous</Button>
              <Button disabled={page * pageSize >= total} onClick={() => setPage(page + 1)}>Next</Button>
            </Box>
          )}
        </CardContent>
      </Card>
    </Box>
  );
};

export default TasksPage;
