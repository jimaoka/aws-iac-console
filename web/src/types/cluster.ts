export type ClusterType = 'aurora-mysql' | 'rds-mysql-cluster' | 'rds-mysql-instance'

export interface ClusterSummary {
  type: ClusterType
  identifier: string
}

export interface ClusterDetail {
  type: ClusterType
  identifier: string
  params: Record<string, unknown>
}

export interface ClusterListResponse {
  clusters: ClusterSummary[]
}

export interface ClusterDetailResponse {
  cluster: ClusterDetail
}

export interface PRInfo {
  number: number
  url: string
  branch: string
}

export interface PRResponse {
  message: string
  pr: PRInfo
}

export interface ErrorResponse {
  code: string
  message: string
}

export interface CreateClusterRequest {
  type: string
  identifier: string
  params: Record<string, unknown>
}

export interface UpdateClusterRequest {
  params: Record<string, unknown>
}
