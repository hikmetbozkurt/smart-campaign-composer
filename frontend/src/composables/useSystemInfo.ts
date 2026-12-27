import { onMounted, ref, shallowRef } from 'vue'

import { fetchSystemInfo, type SystemInfo } from '../services/systemInfoService'

export function useSystemInfo() {
  const systemInfo = shallowRef<SystemInfo | null>(null)
  const isUnavailable = ref(false)

  onMounted(async () => {
    systemInfo.value = await fetchSystemInfo().catch(() => null)
    isUnavailable.value = systemInfo.value === null
  })

  return { systemInfo, isUnavailable }
}
