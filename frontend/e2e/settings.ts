// @types/node would bring the Node globals into the browser code as well.
declare const process: { env: Record<string, string | undefined> }

export function readSetting(name: 'WEB_URL' | 'MOCK_PROVIDER_URL') {
  const setting = process.env[name]
  if (!setting) throw new Error(`${name} is missing: run the tests with compose.e2e.yaml`)
  return setting
}
