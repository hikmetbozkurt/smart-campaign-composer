import { texts } from '../texts/tr'

/** The code of an answer that never arrived or could not be read. The API itself does not send it. */
export const connectionLostCode = 'connectionLost'
export const versionConflictCode = 'versionConflict'
export const notEditableCode = 'campaignNotEditable'
export const approvalBlockedCode = 'approvalBlocked'

const defaultTimeoutMs = 15_000

/** An error with a message that the marketer can read. The interface decides by its code. */
export class ApiError extends Error {
  constructor(
    readonly code: string,
    message: string,
    /** What the api adds to some codes (docs/api.md). */
    readonly details?: unknown,
  ) {
    super(message)
  }
}

export function createConnectionLostError() {
  return new ApiError(connectionLostCode, texts.connectionLost)
}

export async function requestJson<Answer>(
  method: string,
  path: string,
  body?: object,
  timeoutMs = defaultTimeoutMs,
): Promise<Answer> {
  const response = await sendRequest(method, path, body, AbortSignal.timeout(timeoutMs))
  try {
    return (await response.json()) as Answer
  } catch {
    throw createConnectionLostError()
  }
}

/** Returns only a successful response. Every failure becomes an ApiError. */
export async function sendRequest(
  method: string,
  path: string,
  body?: object,
  signal?: AbortSignal,
): Promise<Response> {
  let response: Response
  try {
    response = await fetch(path, {
      method,
      headers: body && { 'Content-Type': 'application/json' },
      body: body && JSON.stringify(body),
      signal,
    })
  } catch {
    throw createConnectionLostError()
  }
  if (!response.ok) throw readApiError(await response.json().catch(() => null))
  return response
}

/** An error page of the proxy has no API error in it: the real answer is unknown. */
export function readApiError(body: unknown): ApiError {
  const error = (
    body as { error?: { code?: unknown; message?: unknown; details?: unknown } } | null
  )?.error
  return typeof error?.code === 'string' && typeof error.message === 'string'
    ? new ApiError(error.code, error.message, error.details)
    : createConnectionLostError()
}
