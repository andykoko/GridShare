// GridShare TypeScript type definitions - Points types

export type TransactionType = 'earn' | 'spend' | 'refund' | 'bonus' | 'penalty';
export type TransactionStatus = 'pending' | 'completed' | 'failed' | 'cancelled';

export interface PointsTransaction {
  id: string;
  user_id: string;
  type: TransactionType;
  status: TransactionStatus;
  amount: number;
  balance_before: number;
  balance_after: number;
  task_id?: string;
  node_id?: string;
  order_id?: string;
  description: string;
  completed_at?: string;
  created_at: string;
  updated_at: string;
}

export interface PointsBalance {
  user_id: string;
  points: number;
  total_earned: number;
  total_spent: number;
}

export interface TransferRequest {
  to_user_id: string;
  amount: number;
}

export interface PointsHistoryParams {
  page?: number;
  page_size?: number;
  type?: TransactionType;
  status?: TransactionStatus;
}
