// Wording for values the Go side reports.
import type { AccessPoint, Device } from './types'

export const plural = (n: number, one: string, many = one + 's'): string =>
  `${n.toLocaleString('en-GB')} ${n === 1 ? one : many}`

export function when(at: string): string {
  const d = new Date(at)
  const day = d.toLocaleDateString('en-GB', { day: 'numeric', month: 'short' })
  const time = d.toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' })
  return `${day} at ${time}`
}

const privateAddress = 'private address (usually a phone or laptop)'

export function deviceLabel(d: Device): string {
  if (d.role === 'router') return d.vendor ? `Router  ${d.vendor}` : 'Router'
  if (d.role === 'this computer') return 'This computer'
  if (d.name === privateAddress) return 'Phone or laptop, private address'
  if (d.name === 'unknown device') return 'Unnamed device'
  if (d.name === d.vendor) return `Unnamed device  ${d.vendor}`
  return d.name
}

export const points = (n: number): string => (n < 0 ? `−${-n}` : `+${n}`)

export function security(s: string, long = false): string {
  if (s === 'Open') return long ? 'Open, no password' : 'Open'
  return s.replace(/-Personal$/, '')
}

// signal is empty when the system did not report a strength.
export function signal(a: AccessPoint): string {
  if (!a.signalDbm) return ''
  return `−${Math.abs(a.signalDbm)}`
}

export const signalUnit = (a: AccessPoint): string =>
  !a.signalDbm ? 'signal unknown' : a.signalEstimated ? 'dBm, estimated' : 'dBm signal'

export const accessPointName = (a: AccessPoint): string =>
  a.connected ? `${a.label}  (you’re on this)` : a.label

export const accessPointMeta = (a: AccessPoint): string =>
  [security(a.security, true), a.channel ? `Channel ${a.channel}` : '', a.band]
    .filter(Boolean)
    .join('   ')
