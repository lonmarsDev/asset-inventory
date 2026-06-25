import { useEffect, useState } from 'react'
import { api } from '../api/client'
import { Alert, PageHeader } from '../components/ui'
import type { AuditLog } from '../types'

export default function AuditPage() {
  const [logs, setLogs] = useState<AuditLog[]>([])
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    api.listAudit()
      .then(setLogs)
      .catch((err) => setError(err instanceof Error ? err.message : 'Failed to load audit trail'))
  }, [])

  return (
    <div className="stack">
      <PageHeader title="Audit Trail" subtitle="Tamper-evident history of create, assign, and return actions." />
      {error && <Alert message={error} />}

      <section className="card">
        <table>
          <thead>
            <tr>
              <th>When</th>
              <th>Entity</th>
              <th>Action</th>
              <th>Actor</th>
              <th>Before</th>
              <th>After</th>
            </tr>
          </thead>
          <tbody>
            {logs.map((log) => (
              <tr key={log.id}>
                <td>{new Date(log.created_at).toLocaleString()}</td>
                <td>{log.entity_type} #{log.entity_id}</td>
                <td>{log.action}</td>
                <td>{log.actor}</td>
                <td><code>{log.before_state ?? '—'}</code></td>
                <td><code>{log.after_state ?? '—'}</code></td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>
    </div>
  )
}
