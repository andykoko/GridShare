// GridShare TypeScript type definitions - Task types

export type TaskStatus = 'pending' | 'scheduled' | 'running' | 'success' | 'failed' | 'timeout' | 'cancelled';
export type TaskPriority = 'low' | 'normal' | 'high' | 'urgent';

export interface VolumeMount {
  type: 'bind' | 'volume' | 'tmpfs';
  source: string;
  target: string;
  read_only: boolean;
}

export interface ResourceRequest {
  cpu: number;
  memory: number;
  gpu: number;
  disk: number;
}

export interface DockerConfig {
  image: string;
  tag: string;
  command?: string[];
  args?: string[];
  env?: Record<string, string>;
  volumes?: VolumeMount[];
  resources: ResourceRequest;
  timeout: number;
  network_mode: 'none' | 'bridge';
  privileged: boolean;
  security_opt?: string[];
}

export interface Task {
  id: string;
  user_id: string;
  name: string;
  description: string;
  priority: TaskPriority;
  status: TaskStatus;
  docker_config: DockerConfig;
  input_data?: Record<string, unknown>;
  node_id?: string;
  node_name?: string;
  result_id?: string;
  points_cost: number;
  points_reward: number;
  scheduled_at?: string;
  started_at?: string;
  finished_at?: string;
  created_at: string;
  updated_at: string;
}

export interface SubmitTaskRequest {
  name: string;
  description?: string;
  priority?: TaskPriority;
  docker: DockerConfig;
  input_data?: Record<string, unknown>;
}

export interface TaskResult {
  id: string;
  task_id: string;
  exit_code: number;
  status: string;
  output: string;
  error_output: string;
  logs?: LogEntry[];
  resource_usage?: ResourceUsage;
  output_files?: OutputFile[];
  started_at: string;
  finished_at: string;
  created_at: string;
}

export interface LogEntry {
  timestamp: string;
  level: 'INFO' | 'WARN' | 'ERROR';
  message: string;
}

export interface ResourceUsage {
  cpu_seconds: number;
  max_memory: number;
  gpu_seconds: number;
  network_in: number;
  network_out: number;
}

export interface OutputFile {
  name: string;
  size: number;
  url: string;
}

export interface TaskListParams {
  page?: number;
  page_size?: number;
  status?: TaskStatus;
  priority?: TaskPriority;
  sort_by?: string;
  sort_desc?: boolean;
}
