import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Box,
  Button,
  Card,
  CardContent,
  TextField,
  Typography,
  Select,
  MenuItem,
  FormControl,
  InputLabel,
  Alert,
  Grid,
  Slider,
  Switch,
  FormControlLabel,
} from '@mui/material';
import { taskApi } from '../api/client';
import { useAuthStore } from '../stores/authStore';

const TaskSubmitPage: React.FC = () => {
  const navigate = useNavigate();
  const { user } = useAuthStore();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [priority, setPriority] = useState('normal');
  const [image, setImage] = useState('');
  const [tag, setTag] = useState('latest');
  const [command, setCommand] = useState('');
  const [timeout, setTimeout_] = useState(3600);
  const [networkMode, setNetworkMode] = useState('none');
  const [cpuCores, setCpuCores] = useState(1);
  const [memoryMB, setMemoryMB] = useState(2048);
  const [gpuCount, setGpuCount] = useState(0);
  const [diskMB, setDiskMB] = useState(10240);
  const [envText, setEnvText] = useState('');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setSuccess('');
    setLoading(true);

    try {
      const envPairs = envText.split('\n').filter((l) => l.trim());
      const env: Record<string, string> = {};
      for (const pair of envPairs) {
        const [key, ...rest] = pair.split('=');
        if (key) env[key.trim()] = rest.join('=').trim();
      }

      const commandList = command ? command.split(' ').filter(Boolean) : undefined;

      const response = await taskApi.submit({
        name,
        description,
        priority,
        docker: {
          image,
          tag,
          command: commandList,
          env,
          resources: {
            cpu: cpuCores,
            memory: memoryMB,
            gpu: gpuCount,
            disk: diskMB,
          },
          timeout,
          network_mode: networkMode,
          privileged: false,
        },
      });

      const taskId = response.data.data?.id;
      setSuccess(`Task submitted successfully! ID: ${taskId}`);
      setTimeout(() => navigate(`/tasks/${taskId}`), 1500);
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : 'Failed to submit task';
      setError(message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <Box>
      <Typography variant="h4" fontWeight={700} sx={{ mb: 3 }}>
        Submit Task
      </Typography>

      {error && <Alert severity="error" sx={{ mb: 2 }}>{error}</Alert>}
      {success && <Alert severity="success" sx={{ mb: 2 }}>{success}</Alert>}

      <form onSubmit={handleSubmit}>
        <Grid container spacing={3}>
          <Grid item xs={12} md={8}>
            <Card>
              <CardContent>
                <Typography variant="h6" fontWeight={600} sx={{ mb: 2 }}>
                  Task Configuration
                </Typography>
                <TextField
                  fullWidth label="Task Name" value={name} onChange={(e) => setName(e.target.value)}
                  margin="normal" required placeholder="e.g., Image Classification Training"
                />
                <TextField
                  fullWidth label="Description" value={description} onChange={(e) => setDescription(e.target.value)}
                  margin="normal" multiline rows={2} placeholder="Describe what this task does"
                />
                <FormControl fullWidth margin="normal">
                  <InputLabel>Priority</InputLabel>
                  <Select value={priority} label="Priority" onChange={(e) => setPriority(e.target.value)}>
                    <MenuItem value="low">Low</MenuItem>
                    <MenuItem value="normal">Normal</MenuItem>
                    <MenuItem value="high">High</MenuItem>
                    <MenuItem value="urgent">Urgent</MenuItem>
                  </Select>
                </FormControl>
              </CardContent>
            </Card>

            <Card sx={{ mt: 3 }}>
              <CardContent>
                <Typography variant="h6" fontWeight={600} sx={{ mb: 2 }}>
                  Docker Configuration
                </Typography>
                <Grid container spacing={2}>
                  <Grid item xs={12} sm={8}>
                    <TextField
                      fullWidth label="Docker Image" value={image} onChange={(e) => setImage(e.target.value)}
                      required placeholder="e.g., pytorch/pytorch:2.1.0-cuda12.1-cudnn8-runtime"
                    />
                  </Grid>
                  <Grid item xs={12} sm={4}>
                    <TextField
                      fullWidth label="Tag" value={tag} onChange={(e) => setTag(e.target.value)}
                      placeholder="latest"
                    />
                  </Grid>
                </Grid>
                <TextField
                  fullWidth label="Command" value={command} onChange={(e) => setCommand(e.target.value)}
                  margin="normal" placeholder="e.g., python train.py"
                  helperText="Space-separated command to run inside the container"
                />
                <TextField
                  fullWidth label="Environment Variables" value={envText} onChange={(e) => setEnvText(e.target.value)}
                  margin="normal" multiline rows={3}
                  placeholder="KEY=value (one per line)"
                  helperText="One KEY=value per line"
                />
                <Grid container spacing={2} sx={{ mt: 1 }}>
                  <Grid item xs={12} sm={6}>
                    <FormControl fullWidth>
                      <InputLabel>Network Mode</InputLabel>
                      <Select value={networkMode} label="Network Mode" onChange={(e) => setNetworkMode(e.target.value)}>
                        <MenuItem value="none">None (no network)</MenuItem>
                        <MenuItem value="bridge">Bridge</MenuItem>
                      </Select>
                    </FormControl>
                  </Grid>
                  <Grid item xs={12} sm={6}>
                    <TextField
                      fullWidth label="Timeout (seconds)" type="number" value={timeout}
                      onChange={(e) => setTimeout_(parseInt(e.target.value) || 3600)}
                      helperText="Max execution time"
                    />
                  </Grid>
                </Grid>
              </CardContent>
            </Card>
          </Grid>

          <Grid item xs={12} md={4}>
            <Card>
              <CardContent>
                <Typography variant="h6" fontWeight={600} sx={{ mb: 2 }}>
                  Resource Requirements
                </Typography>
                <Typography variant="body2" color="text.secondary" gutterBottom>
                  CPU Cores: {cpuCores}
                </Typography>
                <Slider value={cpuCores} onChange={(_, v) => setCpuCores(v as number)}
                  min={0.5} max={64} step={0.5} marks={[{ value: 1, label: '1' }, { value: 4, label: '4' }, { value: 8, label: '8' }]}
                />
                <TextField
                  fullWidth label="Memory (MB)" type="number" value={memoryMB}
                  onChange={(e) => setMemoryMB(parseInt(e.target.value) || 2048)}
                  margin="normal" helperText="1024 = 1GB"
                />
                <TextField
                  fullWidth label="GPU Count" type="number" value={gpuCount}
                  onChange={(e) => setGpuCount(parseInt(e.target.value) || 0)}
                  margin="normal"
                />
                <TextField
                  fullWidth label="Disk (MB)" type="number" value={diskMB}
                  onChange={(e) => setDiskMB(parseInt(e.target.value) || 10240)}
                  margin="normal"
                />
              </CardContent>
            </Card>

            <Card sx={{ mt: 3 }}>
              <CardContent>
                <Typography variant="h6" fontWeight={600} sx={{ mb: 2 }}>
                  Cost Estimate
                </Typography>
                <Box sx={{ display: 'flex', justifyContent: 'space-between', mb: 1 }}>
                  <Typography>Estimated Cost:</Typography>
                  <Typography fontWeight={700} color="primary">
                    ~{Math.max(1, Math.round(cpuCores * 10 + (memoryMB / 1024) * 5 + gpuCount * 50))} pts
                  </Typography>
                </Box>
                <Box sx={{ display: 'flex', justifyContent: 'space-between', mb: 2 }}>
                  <Typography>Your Balance:</Typography>
                  <Typography fontWeight={600}>{user?.points ?? 0} pts</Typography>
                </Box>
                <Button
                  type="submit" fullWidth variant="contained" size="large"
                  disabled={loading || !name || !image}
                >
                  {loading ? 'Submitting...' : 'Submit Task'}
                </Button>
              </CardContent>
            </Card>
          </Grid>
        </Grid>
      </form>
    </Box>
  );
};

export default TaskSubmitPage;
