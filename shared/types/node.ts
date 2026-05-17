// GridShare TypeScript type definitions - Node types

export type NodeStatus = 'online' | 'offline' | 'paused' | 'error';

export interface CPUResource {
  model: string;
  cores: number;
  threads: number;
  frequency: number;
  usage: number;
}

export interface GPUResource {
  model: string;
  memory: number;
  cuda: string;
  usage: number;
}

export interface MemoryResource {
  total: number;
  available: number;
  used: number;
  usage: number;
}

export interface DiskResource {
  total: number;
  available: number;
  usage: number;
}

export interface NetworkResource {
  download_speed: number;
  upload_speed: number;
  latency: number;
}

export interface ResourceInfo {
  cpu: CPUResource;
  gpu?: GPUResource[];
  memory: MemoryResource;
  disk: DiskResource;
  network: NetworkResource;
}

export interface Node {
  id: string;
  user_id: string;
  name: string;
  status: NodeStatus;
  platform: string;
  arch: string;
  version: string;
  resources: ResourceInfo;
  capabilities: string[];
  total_tasks: number;
  success_tasks: number;
  total_points: number;
  last_heartbeat: string;
  created_at: string;
  updated_at: string;
}

export interface RegisterNodeRequest {
  name: string;
  platform: 'windows' | 'darwin' | 'linux';
  arch: 'amd64' | 'arm64';
  version?: string;
  resources: ResourceInfo;
  capabilities?: string[];
}

export interface NodeStats {
  total_tasks: number;
  success_tasks: number;
  failed_tasks: number;
  success_rate: number;
  total_points: number;
  total_runtime: number;
}
