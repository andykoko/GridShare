import React, { useEffect, useState } from 'react';
import {
  Box, Typography, Card, CardContent, Grid, LinearProgress, Table, TableBody,
  TableCell, TableContainer, TableHead, TableRow, Chip,
} from '@mui/material';
import { useAuthStore } from '../stores/authStore';
import { pointsApi } from '../api/client';

const PointsPage: React.FC = () => {
  const { user } = useAuthStore();
  const [history, setHistory] = useState<Array<Record<string, unknown>>>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);

  useEffect(() => {
    if (!user?.id) return;
    const fetchHistory = async () => {
      try {
        const res = await pointsApi.getHistory(user.id, { page, page_size: 20 });
        const data = res.data.data;
        setHistory(data?.items || []);
        setTotal(data?.total || 0);
      } catch { /* ignore */ }
    };
    fetchHistory();
  }, [user?.id, page]);

  const getTypeColor = (type: string) => {
    const map: Record<string, 'default' | 'primary' | 'secondary' | 'error' | 'info' | 'success' | 'warning'> = {
      earn: 'success', spend: 'error', refund: 'info', bonus: 'primary', penalty: 'warning',
    };
    return map[type] || 'default';
  };

  return (
    <Box>
      <Typography variant="h4" fontWeight={700} sx={{ mb: 3 }}>Points</Typography>

      <Grid container spacing={3} sx={{ mb: 3 }}>
        <Grid item xs={12} md={4}>
          <Card><CardContent>
            <Typography color="text.secondary" gutterBottom>Current Balance</Typography>
            <Typography variant="h3" fontWeight={700} color="primary">{user?.points ?? 0}</Typography>
          </CardContent></Card>
        </Grid>
        <Grid item xs={12} md={4}>
          <Card><CardContent>
            <Typography color="text.secondary" gutterBottom>Total Earned</Typography>
            <Typography variant="h3" fontWeight={700} color="success.main">+{user?.total_earned ?? 0}</Typography>
          </CardContent></Card>
        </Grid>
        <Grid item xs={12} md={4}>
          <Card><CardContent>
            <Typography color="text.secondary" gutterBottom>Total Spent</Typography>
            <Typography variant="h3" fontWeight={700} color="error.main">-{user?.total_spent ?? 0}</Typography>
          </CardContent></Card>
        </Grid>
      </Grid>

      <Card>
        <CardContent>
          <Typography variant="h6" fontWeight={600} sx={{ mb: 2 }}>Transaction History</Typography>
          <TableContainer>
            <Table>
              <TableHead>
                <TableRow>
                  <TableCell>Type</TableCell>
                  <TableCell>Amount</TableCell>
                  <TableCell>Balance After</TableCell>
                  <TableCell>Description</TableCell>
                  <TableCell>Date</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {history.map((tx) => (
                  <TableRow key={tx.id as string}>
                    <TableCell><Chip label={tx.type as string} color={getTypeColor(tx.type as string)} size="small" /></TableCell>
                    <TableCell>
                      <Typography fontWeight={600} color={((tx.amount as number) >= 0) ? 'success.main' : 'error.main'}>
                        {(tx.amount as number) >= 0 ? '+' : ''}{tx.amount as number}
                      </Typography>
                    </TableCell>
                    <TableCell>{tx.balance_after as number}</TableCell>
                    <TableCell>{tx.description as string || '-'}</TableCell>
                    <TableCell>{new Date(tx.created_at as string).toLocaleString()}</TableCell>
                  </TableRow>
                ))}
                {history.length === 0 && (
                  <TableRow><TableCell colSpan={5} align="center"><Typography color="text.secondary">No transactions yet</Typography></TableCell></TableRow>
                )}
              </TableBody>
            </Table>
          </TableContainer>
        </CardContent>
      </Card>
    </Box>
  );
};

export default PointsPage;
