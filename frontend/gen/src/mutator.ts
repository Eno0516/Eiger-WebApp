import type { AxiosRequestConfig } from 'axios'
import { httpClient } from '@eiger/shared/api'

export const customMutator = <T>(config: AxiosRequestConfig): Promise<T> => {
  return httpClient.request<T, { data: T }>(config).then((r: { data: T }) => r.data)
}
