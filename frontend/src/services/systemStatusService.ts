export type SystemStatus = 'ready' | 'databaseUnavailable' | 'unreachable'

const readinessPath = '/readyz'
const requestTimeoutMs = 5000

export async function fetchSystemStatus(): Promise<SystemStatus> {
  try {
    const response = await fetch(readinessPath, { signal: AbortSignal.timeout(requestTimeoutMs) })
    const body: unknown = await response.json()
    return readStatus(body)
  } catch {
    // A network error, a timeout and a proxy error page all mean the same to the user.
    return 'unreachable'
  }
}

function readStatus(body: unknown): SystemStatus {
  if (typeof body !== 'object' || body === null || !('status' in body)) return 'unreachable'
  return body.status === 'ready' || body.status === 'databaseUnavailable'
    ? body.status
    : 'unreachable'
}
