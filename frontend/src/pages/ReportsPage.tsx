import { useEffect, useState } from 'react'
import { api } from '../api/client'
import { Alert, PageHeader } from '../components/ui'
import type { ReportSummary } from '../types'

export default function ReportsPage() {
  const [summary, setSummary] = useState<ReportSummary | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    api.reportSummary()
      .then(setSummary)
      .catch((err) => setError(err instanceof Error ? err.message : 'Failed to load report'))
  }, [])

  return (
    <div className="stack">
      <PageHeader title="Reports" subtitle="Inventory summary by status and type, plus overdue assignments." />
      {error && <Alert message={error} />}

      {summary && (
        <>
          <section className="grid stats">
            <div className="card"><div className="muted">Total</div><div className="stat-value">{summary.total_assets}</div></div>
            <div className="card"><div className="muted">Available</div><div className="stat-value">{summary.available_count}</div></div>
            <div className="card"><div className="muted">Assigned</div><div className="stat-value">{summary.assigned_count}</div></div>
            <div className="card"><div className="muted">Maintenance</div><div className="stat-value">{summary.maintenance_count}</div></div>
            <div className="card"><div className="muted">Overdue (&gt;90d)</div><div className="stat-value">{summary.overdue_count}</div></div>
          </section>

          <section className="card">
            <h3>By asset type</h3>
            <table>
              <thead>
                <tr><th>Type</th><th>Count</th></tr>
              </thead>
              <tbody>
                {Object.entries(summary.by_type).map(([type, count]) => (
                  <tr key={type}>
                    <td>{type}</td>
                    <td>{count}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </section>
        </>
      )}
    </div>
  )
}
