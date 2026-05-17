import React, { useEffect, useState } from 'react';
import {
  Box, Typography, Card, CardContent, Table, TableBody, TableCell,
  TableContainer, TableHead, TableRow, Chip, IconButton, Button,
} from '@mui/material';
import { Block, Refresh } from '@mui/icons-material';
import { adminApi } from '../api/client';

const AdminNodesPage: React.FC = () => {
  const [nodes, setNodes] = useState<Array<Record<string, unknown>>>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);

  const fetchNodes = async () => {
    try {
      const res = await adminApi.listNodes({ page, page_size: 20 });
      const data = res.data.data;
      setNodes(data?.items || []);
      setTotal(data?.total || 0);
    } catch { /* ignore */ }
  };

  useEffect(() => { fetchNodes(); }, [page]);

  const handleDisable = async (id: string) => {
    try { await adminApi.disableNode(id); fetchNodes(); } catch { /* ignore */ }
  };

  return (
    <Box>
      <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 3 }}>
        <Typography variant="h4" fontWeight={700}>Admin: All Nodes</Typography>
        <IconButton onClick={fetchNodes}><Refresh /></IconButton>
      </Box>

      <Card>
        <CardContent>
          <TableContainer>
            <Table>
              <TableHead>
                <TableRow>
                  <TableCell>ID</TableCell>
                  <TableCell>Name</TableCell>
                  <TableCell>User</TableCell>
                  <TableCell>Status</TableCell>
                  <TableCell>Platform</TableCell>
                  <TableCell>Total Tasks</TableCell>
                  <TableCell>Points</TableCell>
                  <TableCell align="right">Actions</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {nodes.map((node) => (
                  <TableRow key={node.id as string}>
                    <TableCell><Typography variant="body2" fontFamily="monospace" fontSize="0.75rem">{(node.id as string).substring(0, 8)}...</Typography></TableCell>
                    <TableCell>{node.name as string}</TableCell>
                    <TableCell><Typography variant="body2" fontFamily="monospace" fontSize="0.75rem">{(node.user_id as string).substring(0, 8)}...</Typography></TableCell>
                    <TableCell><Chip label={node.status as string} size="small" color={node.status === 'online' ? 'success' : node.status === 'error' ? 'error' : 'default'} /></TableCell>
                    <TableCell>{node.platform as string}</TableCell>
                    <TableCell>{node.total_tasks as number}</TableCell>
                    <TableCell>{node.total_points as number}</TableCell>
                    <TableCell align="right">
                      <IconButton size="small" onClick={() => handleDisable(node.id as string)} title="Disable" disabled={node.status === 'error'}>
                        <Block fontSize="small" />
                      </IconButton>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        </CardContent>
      </Card>
    </Box>
  );
};

export default AdminNodesPage;
