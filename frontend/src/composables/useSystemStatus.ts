import { onMounted, ref } from 'vue'

import { fetchSystemStatus, type SystemStatus } from '../services/systemStatusService'

export function useSystemStatus() {
  const systemStatus = ref<SystemStatus | 'checking'>('checking')

  async function checkSystemStatus() {
    systemStatus.value = 'checking'
    systemStatus.value = await fetchSystemStatus()
  }

  onMounted(checkSystemStatus)

  return { systemStatus, checkSystemStatus }
}
