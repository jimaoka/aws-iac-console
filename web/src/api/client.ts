import axios from 'axios'
import type { ErrorResponse } from '../types/cluster'

const client = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '',
  headers: { 'Content-Type': 'application/json' },
})

client.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.data) {
      const data = error.response.data as ErrorResponse
      return Promise.reject(new ApiError(data.code, data.message, error.response.status))
    }
    return Promise.reject(new ApiError('NETWORK_ERROR', error.message, 0))
  },
)

export class ApiError extends Error {
  constructor(
    public code: string,
    message: string,
    public status: number,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

export default client
