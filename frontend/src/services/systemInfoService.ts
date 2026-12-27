import { requestJson } from './apiClient'

export interface SystemInfo {
  llmMode: 'mock' | 'claude'
  llmModel: string | null
}

export function fetchSystemInfo() {
  return requestJson<SystemInfo>('GET', '/api/system')
}
