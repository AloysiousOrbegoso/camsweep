// Stand-in for the Go side, used only by the dev server: open
// http://localhost:5173/?demo=flagged to see a screen without scanning anything.
// Other values: clean, isolated, error, offline, large, slow.
import type { AccessPoint, Device, NetworkInfo, NetworkView, Progress, ScanResult, WifiView } from './types'

const scenario = new URLSearchParams(location.search).get('demo') ?? 'flagged'

const info: NetworkInfo = {
  interface: 'Wi-Fi',
  address: '192.168.20.14',
  router: '192.168.20.1',
  wifiName: 'Seaside Loft Guest',
  ranges: '192.168.20.0/24',
  partOf: '',
  addresses: 254,
  notes: [],
  error: '',
}

const device = (d: Partial<Device> & Pick<Device, 'ip' | 'name'>): Device => ({
  title: `${d.ip} ${d.name}`,
  role: '',
  band: 'Unlikely',
  score: 0,
  reasons: [],
  facts: [],
  mac: '',
  vendor: '',
  randomized: false,
  ...d,
})

const camera = device({
  ip: '192.168.20.31',
  name: 'Hangzhou Hikvision',
  vendor: 'Hangzhou Hikvision',
  mac: '44:19:b6:2a:7c:10',
  band: 'Likely camera',
  score: 100,
  reasons: [
    { points: 70, text: 'announces itself as a network video transmitter (ONVIF, the standard network cameras use)' },
    { points: 45, text: 'answers video streaming (RTSP) requests on port 554' },
    { points: 35, text: 'uses the camera-related word "ip camera" in its web page title: "IP Camera"' },
    { points: 40, text: 'network hardware made by Hikvision, a company known for cameras' },
  ],
  facts: [
    { label: 'Hardware address', text: '44:19:b6:2a:7c:10' },
    { label: 'Open ports', text: '80, 554, 8000' },
    { label: 'Web page title', text: 'IP Camera' },
  ],
})

const plug = device({
  ip: '192.168.20.47',
  name: 'Espressif',
  vendor: 'Espressif',
  mac: '84:f3:eb:11:02:9d',
  band: 'Worth checking',
  score: 25,
  reasons: [
    { points: 15, text: 'network hardware made by Espressif, whose parts are used in some cameras and many other gadgets' },
    { points: 10, text: 'has port 6668 open, used by Tuya smart-home devices, which include some cameras' },
  ],
  facts: [{ label: 'Open ports', text: '6668' }],
})

const quiet = [
  device({ ip: '192.168.20.1', name: 'TP-Link', vendor: 'TP-Link', role: 'router' }),
  device({ ip: '192.168.20.14', name: 'This computer', role: 'this computer', band: '' }),
  device({ ip: '192.168.20.22', name: 'private address (usually a phone or laptop)', randomized: true }),
  device({ ip: '192.168.20.53', name: 'Living room TV', vendor: 'Samsung' }),
  device({ ip: '192.168.20.60', name: 'unknown device' }),
]

const view = (devices: Device[], notice = ''): NetworkView => {
  const flagged = devices.filter((d) => d.band && d.band !== 'Unlikely').length
  return {
    when: '',
    at: new Date().toISOString(),
    interface: info.interface,
    address: info.address,
    ranges: info.ranges,
    addresses: info.addresses,
    notice,
    summary: [`${devices.length} devices answered.`],
    flagged,
    devices,
    notes:
      scenario === 'large'
        ? ['This network is very large, so only part of it was scanned. Use --cidr to scan another part.']
        : [],
  }
}

const ap = (label: string, over: Partial<AccessPoint> = {}): AccessPoint => ({
  name: label,
  facts: '',
  flags: [],
  label,
  bssid: '02:11:22:33:44:55',
  vendor: '',
  signalDbm: -62,
  signalEstimated: false,
  channel: 6,
  band: '2.4 GHz',
  security: 'WPA2-Personal',
  connected: false,
  ...over,
})

const wifi = (withFlags: boolean): WifiView => {
  const networks = [
    ...(withFlags
      ? [
          ap('IPC-8F2A91', {
            flags: ['Its name looks like a camera in setup mode', 'Open network with a very strong signal'],
            signalDbm: -38,
            security: 'Open',
            vendor: 'Shenzhen Anyka',
          }),
        ]
      : []),
    ap('Seaside Loft Guest', { connected: true, signalDbm: -47, channel: 36, band: '5 GHz' }),
    ap('Seaside Loft', { signalDbm: -51 }),
    ap('(hidden name)', { signalDbm: -66, signalEstimated: true }),
    ap('Harbour-Cafe', { signalDbm: -71, security: 'Open' }),
    ap('NETGEAR-4411', { signalDbm: -74, channel: 11 }),
    ap('DIRECT-7a-Printer', { signalDbm: 0, security: '' }),
    ap('Flat 3', { signalDbm: -82, channel: 1 }),
  ]
  return {
    when: '',
    notices: [],
    summary: `${networks.length} networks seen.`,
    flagged: withFlags ? 1 : 0,
    networks,
  }
}

function result(wifiOnly: boolean): ScanResult {
  const out: ScanResult = { view: { network: null, wifi: null }, networkError: '', wifiError: '', cancelled: false }
  const flagged = scenario === 'flagged' || scenario === 'large' || scenario === 'slow'
  if (scenario === 'error') {
    out.networkError = 'no active network interface with a default route'
    out.wifiError = 'no wireless interface found'
    return out
  }
  out.view.wifi = wifi(flagged)
  if (wifiOnly) return out
  if (scenario === 'isolated') {
    out.view.network = view(
      quiet.slice(0, 2),
      'Only the router answered. Guest isolation probably hid other devices, so a clean result here means little.',
    )
  } else {
    out.view.network = view(flagged ? [camera, plug, ...quiet] : quiet)
  }
  return out
}

export function install() {
  const listeners = new Set<(p: Progress) => void>()
  let cancelled = false
  const pause = () => new Promise((done) => setTimeout(done, scenario === 'slow' ? 4000 : 150))

  async function run(wifiOnly: boolean): Promise<ScanResult> {
    cancelled = false
    const steps: Progress[] = wifiOnly
      ? [{ stage: 'checking Wi-Fi', done: 0, total: 0 }]
      : [
          { stage: 'finding devices', done: 120, total: 254 },
          { stage: 'finding devices', done: 254, total: 254 },
          { stage: 'identifying devices', done: 4, total: 11 },
          { stage: 'identifying devices', done: 11, total: 11 },
          { stage: 'checking Wi-Fi', done: 0, total: 0 },
        ]
    for (const step of steps) {
      await pause()
      if (cancelled) return { ...result(wifiOnly), cancelled: true }
      listeners.forEach((l) => l(step))
    }
    await pause()
    return result(wifiOnly)
  }

  window.runtime = {
    EventsOn: (_name, callback) => {
      listeners.add(callback)
      return () => listeners.delete(callback)
    },
  }
  window.go = {
    main: {
      App: {
        Version: async () => 'demo',
        Network: async () => {
          if (scenario === 'offline') {
            return { ...info, address: '', wifiName: '', error: 'no active network interface with a default route' }
          }
          if (scenario === 'large') {
            return { ...info, ranges: '10.20.4.0/24, 10.20.0.1/32', partOf: '10.20.0.0/16', addresses: 255 }
          }
          return info
        },
        ScanNetwork: () => run(false),
        ScanWifi: () => run(true),
        Cancel: async () => {
          cancelled = true
        },
        Export: async (format) => `C:\\Users\\you\\Documents\\camsweep-report.${format === 'text' ? 'txt' : format}`,
      },
    },
  }
}
