import React, { useEffect, useState } from 'react';
import {
  Box, Typography, Card, CardContent, Chip, Table, TableBody, TableCell,
  TableContainer, TableHead, TableRow, IconButton, Button,
} from '@mui/material';
import { Delete, Refresh } from '@mui/icons-material';
import { nodeApi } from '../api/client';

const NodesPage: React.FC = () => {
  const [nodes, setNodes] = useState<Array<Record<string, unknown>>>([]);
  const [loading, setLoading] = useState(false);

  const fetchNodes = async () => {
    setLoading(true);
    try {
      const res = await nodeApi.list();
      setNodes(res.data.data || []);
    } catch { /* ignore */ }
    setLoading(false);
  };

  useEffect(() => { fetchNodes(); }, []);

  const handleDelete = async (id: string) => {
    try { await nodeApi.delete(id); fetchNodes(); } catch { /* ignore */ }
  };

  const handleStatusToggle = async (id: string, currentStatus: string) => {
    const newStatus = currentStatus === 'paused' ? 'online' : 'paused';
    try { await nodeApi.updateStatus(id, newStatus); fetchNodes(); } catch { /* ignore */ }
  };

  return (
    <Box>
      <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 3 }}>
        <Typography variant="h4" fontWeight={700}>My Nodes</Typography>
        <IconButton onClick={fetchNodes}><Refresh /></IconButton>
      </Box>

      <Card>
        <CardContent>
          {nodes.length === 0 ? (
            <Box sx={{ textAlign: 'center', py: 4 }}>
              <Typography color="text.secondary">No nodes registered yet</Typography>
              <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>
                Install the GridShare client to register a node
              </Typography>
            </Box>
          ) : (
            <TableContainer>
              <Table>
                <TableHead>
                  <TableRow>
                    <TableCell>Name</TableCell>
                    <TableCell>Status</TableCell>
                    <TableCell>Platform</TableCell>
                    <TableCell>CPU</TableCell>
                    <TableCell>Memory</TableCell>
                    <TableCell>Tasks</TableCell>
                    <TableCell>Last Heartbeat</TableCell>
                    <TableCell align="right">Actions</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {nodes.map((node) => (
                    <TableRow key={node.id as string}>
                      <TableCell><Typography fontWeight={500}>{node.name as string}</Typography></TableCell>
                      <TableCell>
                        <Chip
                          label={node.status as string}
                          color={node.status === 'online' ? 'success' : node.status === 'paused' ? 'warning' : 'default'}
                          size="small"
                          onClick={() => handleStatusToggle(node.id as string, node.status as string)}
                          sx={{ cursor: 'pointer' }}
                        />
                      </TableCell>
                      <TableCell>{node.platform as string}/{node.arch as string}</TableCell>
                      <TableCell>
                        {((node.resources as Record<string, unknown>)?.cpu as Record<string, unknown>)?.model as string || '-'}
                      </TableCell>
                      <TableCell>
                        {((node.resources as Record<string, unknown>)?.memory as Record<string, unknown>)?.total as number
                          ? `${Math.round(((node.resources as Record<string, unknown>)?.memory as Record<string, unknown>)?.total as number / 1024)}GB`
                          : '-'}
                      </TableCell>
                      <TableCell>{node.total_tasks as number} ({node.success_tasks as number} success)</TableCell>
                      <TableCell>
                        {node.last_heartbeat ? new Date(node.last_heartbeat as string).toLocaleString() : 'Never'}
                      </TableCell>
                      <TableCell align="right">
                        <IconButton size="small" onClick={() => handleDelete(node.id as string)} title="Delete">
                          <Delete fontSize="small" />
                        </IconButton>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TableContainer>
          )}
        </CardContent>
      </Card>
    </Box>
  );
};

export default NodesPage;
