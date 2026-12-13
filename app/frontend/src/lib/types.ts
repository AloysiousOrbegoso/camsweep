// These mirror the JSON of internal/report's View types and of app.go.

export interface Reason {
  points: number
  text: string
}

export interface Fact {
  label: string
  text: string
}

export interface Device {
  title: string
  ip: string
  name: string
  role: string
  band: string // empty for the computer running the scan
  score: number
  reasons: Reason[]
  facts: Fact[]
}

export interface NetworkView {
  when: string
  interface: string
  address: string
  ranges: string
  addresses: number
  notice: string
  summary: string[]
  flagged: number
  devices: Device[]
  notes: string[]
}

export interface AccessPoint {
  name: string
  facts: string
  flags: string[]
}

export interface WifiView {
  when: string
  notices: string[]
  summary: string
  flagged: number
  networks: AccessPoint[]
}

export interface View {
  network: NetworkView | null
  wifi: WifiView | null
}

export interface ScanResult {
  view: View
  networkError: string
  wifiError: string
  cancelled: boolean
}

export interface NetworkInfo {
  interface: string
  address: string
  wifiName: string
  ranges: string
  addresses: number
  notes: string[]
  error: string
}

export interface Progress {
  stage: string
  done: number
  total: number
}

export type Format = 'html' | 'text' | 'json'
