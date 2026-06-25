import type { AssetStatus } from '../types'

export function StatusBadge({ status }: { status: AssetStatus }) {
  return <span className={`badge ${status}`}>{status}</span>
}

export function PageHeader({ title, subtitle }: { title: string; subtitle?: string }) {
  return (
    <div style={{ marginBottom: '1rem' }}>
      <h1 style={{ margin: 0 }}>{title}</h1>
      {subtitle && <p className="muted" style={{ margin: '0.35rem 0 0' }}>{subtitle}</p>}
    </div>
  )
}

export function Alert({ message, kind = 'error' }: { message: string; kind?: 'error' | 'success' }) {
  return <div className={kind}>{message}</div>
}
