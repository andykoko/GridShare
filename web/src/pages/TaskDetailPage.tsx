import React, { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Box, Typography, Card, CardContent, Chip, Button, Grid, Divider, Alert, IconButton,
} from '@mui/material';
import { ArrowBack, Cancel, Replay, Delete } from '@mui/icons-material';
import { taskApi } from '../api/client';

const TaskDetailPage: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [task, setTask] = useState<Record<string, unknown> | null>(null);
  const [result, setResult] = useState<Record<string, unknown> | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!id) return;
    const fetchTask = async () => {
      try {
        const res = await taskApi.getById(id);
        setTask(res.data.data);
        const logsRes = await taskApi.getLogs(id);
        setResult(logsRes.data.data);
      } catch {
        setError('Failed to load task');
      }
    };
    fetchTask();
    const interval = setInterval(fetchTask, 5000);
    return () => clearInterval(interval);
  }, [id]);

  const handleCancel = async () => {
    if (!id) return;
    try { await taskApi.cancel(id); } catch { /* ignore */ }
  };

  const handleRetry = async () => {
    if (!id) return;
    try { await taskApi.retry(id); navigate('/tasks'); } catch { /* ignore */ }
  };

  const handleDelete = async () => {
    if (!id) return;
    try { await taskApi.delete(id); navigate('/tasks'); } catch { /* ignore */ }
  };

  const getStatusColor = (status: string) => {
    const map: Record<string, 'default' | 'primary' | 'secondary' | 'error' | 'info' | 'success' | 'warning'> = {
      pending: 'warning', scheduled: 'info', running: 'primary', success: 'success',
      failed: 'error', timeout: 'error', cancelled: 'default',
    };
    return map[status] || 'default';
  };

  if (error) return <Alert severity="error">{error}</Alert>;
  if (!task) return <Typography>Loading...</Typography>;

  return (
    <Box>
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, mb: 3 }}>
        <IconButton onClick={() => navigate('/tasks')}><ArrowBack /></IconButton>
        <Typography variant="h4" fontWeight={700}>{task.name as string}</Typography>
        <Chip label={task.status as string} color={getStatusColor(task.status as string)} />
        <Box sx={{ flexGrow: 1 }} />
        {(task.status === 'pending' || task.status === 'scheduled') && (
          <Button startIcon={<Cancel />} variant="outlined" color="warning" onClick={handleCancel}>Cancel</Button>
        )}
        {(task.status === 'failed' || task.status === 'timeout') && (
          <Button startIcon={<Replay />} variant="outlined" onClick={handleRetry}>Retry</Button>
        )}
        {task.status !== 'running' && (
          <Button startIcon={<Delete />} variant="outlined" color="error" onClick={handleDelete}>Delete</Button>
        )}
      </Box>

      <Grid container spacing={3}>
        <Grid item xs={12} md={8}>
          <Card><CardContent>
            <Typography variant="h6" fontWeight={600} sx={{ mb: 2 }}>Task Details</Typography>
            <Grid container spacing={2}>
              <Grid item xs={6}><Typography color="text.secondary">Task ID</Typography><Typography>{task.id as string}</Typography></Grid>
              <Grid item xs={6}><Typography color="text.secondary">Priority</Typography><Typography><Chip label={task.priority as string} size="small" /></Typography></Grid>
              <Grid item xs={6}><Typography color="text.secondary">Points Cost</Typography><Typography>{task.points_cost as number} pts</Typography></Grid>
              <Grid item xs={6}><Typography color="text.secondary">Node</Typography><Typography>{(task.node_id as string) || 'Not assigned'}</Typography></Grid>
              <Grid item xs={12}><Typography color="text.secondary">Description</Typography><Typography>{(task.description as string) || 'No description'}</Typography></Grid>
            </Grid>
          </CardContent></Card>

          {result && <Card sx={{ mt: 3 }}><CardContent>
            <Typography variant="h6" fontWeight={600} sx={{ mb: 2 }}>Execution Result</Typography>
            <Typography variant="subtitle2">Output:</Typography>
            <Box sx={{ bgcolor: '#1e1e1e', color: '#d4d4d4', p: 2, borderRadius: 1, fontFamily: 'monospace', fontSize: '0.875rem', maxHeight: 400, overflow: 'auto', whiteSpace: 'pre-wrap' }}>
              {(result.output as string) || 'No output'}
            </Box>
            {result.error_output && <Box sx={{ mt: 2 }}>
              <Typography variant="subtitle2" color="error">Errors:</Typography>
              <Box sx={{ bgcolor: '#1e1e1e', color: '#f48771', p: 2, borderRadius: 1, fontFamily: 'monospace', fontSize: '0.875rem', maxHeight: 200, overflow: 'auto', whiteSpace: 'pre-wrap' }}>
                {result.error_output as string}
              </Box>
            </Box>}
          </CardContent></Card>}
        </Grid>

        <Grid item xs={12} md={4}>
          <Card><CardContent>
            <Typography variant="h6" fontWeight={600} sx={{ mb: 2 }}>Timeline</Typography>
            <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1.5 }}>
              <Box><Typography variant="body2" color="text.secondary">Created</Typography><Typography variant="body2">{task.created_at ? new Date(task.created_at as string).toLocaleString() : '-'}</Typography></Box>
              <Divider />
              <Box><Typography variant="body2" color="text.secondary">Scheduled</Typography><Typography variant="body2">{task.scheduled_at ? new Date(task.scheduled_at as string).toLocaleString() : '-'}</Typography></Box>
              <Divider />
              <Box><Typography variant="body2" color="text.secondary">Started</Typography><Typography variant="body2">{task.started_at ? new Date(task.started_at as string).toLocaleString() : '-'}</Typography></Box>
              <Divider />
              <Box><Typography variant="body2" color="text.secondary">Finished</Typography><Typography variant="body2">{task.finished_at ? new Date(task.finished_at as string).toLocaleString() : '-'}</Typography></Box>
            </Box>
          </CardContent></Card>

          <Card sx={{ mt: 3 }}><CardContent>
            <Typography variant="h6" fontWeight={600} sx={{ mb: 2 }}>Docker Config</Typography>
            <Typography variant="body2" color="text.secondary">Image</Typography>
            <Typography variant="body2" fontFamily="monospace" sx={{ wordBreak: 'break-all' }}>
              {(task.docker_config as Record<string, unknown>)?.image as string || '-'}
            </Typography>
            <Box sx={{ mt: 1 }}><Typography variant="body2" color="text.secondary">Timeout</Typography><Typography variant="body2">{(task.docker_config as Record<string, unknown>)?.timeout as number || 3600}s</Typography></Box>
          </CardContent></Card>
        </Grid>
      </Grid>
    </Box>
  );
};

export default TaskDetailPage;
