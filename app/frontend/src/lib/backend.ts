import type { Format, NetworkInfo, Progress, ScanResult } from './types'

// The methods of App in app.go, as Wails exposes them to the window.
interface Backend {
  Version(): Promise<string>
  Network(): Promise<NetworkInfo>
  ScanNetwork(): Promise<ScanResult>
  ScanWifi(): Promise<ScanResult>
  Cancel(): Promise<void>
  Export(format: Format): Promise<string>
}

declare global {
  interface Window {
    go: { main: { App: Backend } }
    runtime: {
      EventsOn(name: string, callback: (data: Progress) => void): () => void
    }
  }
}

export const backend = (): Backend => window.go.main.App

export const onProgress = (callback: (p: Progress) => void): (() => void) =>
  window.runtime.EventsOn('progress', callback)
