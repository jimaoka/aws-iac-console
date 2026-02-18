import client from './client'
import type {
  ClusterListResponse,
  ClusterDetailResponse,
  PRResponse,
  CreateClusterRequest,
  UpdateClusterRequest,
} from '../types/cluster'

const BASE = '/api/v1/clusters'

export async function listClusters(type?: string): Promise<ClusterListResponse> {
  const params = type ? { type } : undefined
  const { data } = await client.get<ClusterListResponse>(BASE, { params })
  return data
}

export async function getCluster(type: string, identifier: string): Promise<ClusterDetailResponse> {
  const { data } = await client.get<ClusterDetailResponse>(`${BASE}/${type}/${identifier}`)
  return data
}

export async function createCluster(req: CreateClusterRequest): Promise<PRResponse> {
  const { data } = await client.post<PRResponse>(BASE, req)
  return data
}

export async function updateCluster(
  type: string,
  identifier: string,
  params: UpdateClusterRequest,
): Promise<PRResponse> {
  const { data } = await client.patch<PRResponse>(`${BASE}/${type}/${identifier}`, params)
  return data
}

export async function deleteCluster(type: string, identifier: string): Promise<PRResponse> {
  const { data } = await client.delete<PRResponse>(`${BASE}/${type}/${identifier}`)
  return data
}
