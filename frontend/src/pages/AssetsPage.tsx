import { FormEvent, useEffect, useState } from 'react'
import { api } from '../api/client'
import { Alert, PageHeader, StatusBadge } from '../components/ui'
import type { Asset, AssetCondition, Employee } from '../types'

const ACTOR = 'admin@example.com'

export default function AssetsPage() {
  const [assets, setAssets] = useState<Asset[]>([])
  const [employees, setEmployees] = useState<Employee[]>([])
  const [filters, setFilters] = useState({ q: '', status: '', type: '', assignee: '' })
  const [message, setMessage] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)

  async function load() {
    setLoading(true)
    setError(null)
    try {
      const [assetRows, employeeRows] = await Promise.all([
        api.searchAssets(filters),
        api.listEmployees(),
      ])
      setAssets(assetRows)
      setEmployees(employeeRows)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load assets')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [])

  async function handleSearch(e: FormEvent) {
    e.preventDefault()
    await load()
  }

  async function handleAssign(assetId: number) {
    const employeeId = Number(prompt('Assign to employee ID:'))
    if (!employeeId) return
    setMessage(null)
    setError(null)
    try {
      await api.assignAsset(assetId, { employee_id: employeeId, actor: ACTOR })
      setMessage('Asset assigned successfully')
      await load()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Assignment failed')
    }
  }

  async function handleReturn(assetId: number) {
    const condition = (prompt('Return condition (new/good/fair/poor):', 'good') ?? 'good') as AssetCondition
    setMessage(null)
    setError(null)
    try {
      await api.returnAsset(assetId, { condition, actor: ACTOR })
      setMessage('Asset returned successfully')
      await load()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Return failed')
    }
  }

  return (
    <div className="stack">
      <PageHeader
        title="Assets"
        subtitle={`Search, assign, and return company assets. Employee IDs: ${employees.map((e) => `${e.id}=${e.name}`).join(', ') || 'loading...'}`}
      />

      {error && <Alert message={error} />}
      {message && <Alert message={message} kind="success" />}

      <section className="card">
        <form className="filters" onSubmit={handleSearch}>
          <label>
            Search
            <input value={filters.q} onChange={(e) => setFilters({ ...filters, q: e.target.value })} placeholder="Model, tag, serial..." />
          </label>
          <label>
            Status
            <select value={filters.status} onChange={(e) => setFilters({ ...filters, status: e.target.value })}>
              <option value="">All</option>
              <option value="available">Available</option>
              <option value="assigned">Assigned</option>
              <option value="maintenance">Maintenance</option>
              <option value="retired">Retired</option>
            </select>
          </label>
          <label>
            Type
            <input value={filters.type} onChange={(e) => setFilters({ ...filters, type: e.target.value })} placeholder="laptop, monitor..." />
          </label>
          <label>
            Assignee
            <input value={filters.assignee} onChange={(e) => setFilters({ ...filters, assignee: e.target.value })} placeholder="Name or email" />
          </label>
          <div style={{ display: 'flex', alignItems: 'end' }}>
            <button type="submit">Apply filters</button>
          </div>
        </form>

        {loading ? (
          <p className="muted">Loading assets...</p>
        ) : (
          <table>
            <thead>
              <tr>
                <th>Tag</th>
                <th>Type / Model</th>
                <th>Status</th>
                <th>Condition</th>
                <th>Assignee</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {assets.map((asset) => (
                <tr key={asset.id}>
                  <td>{asset.asset_tag}</td>
                  <td>{asset.asset_type} ù {asset.model}</td>
                  <td><StatusBadge status={asset.status} /></td>
                  <td>{asset.condition}</td>
                  <td>{asset.assignee?.name ?? 'ù'}</td>
                  <td>
                    <div className="row-actions">
                      {asset.status === 'available' && (
                        <button type="button" onClick={() => handleAssign(asset.id)}>Assign</button>
                      )}
                      {asset.status === 'assigned' && (
                        <button type="button" className="secondary" onClick={() => handleReturn(asset.id)}>Return</button>
                      )}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>

      <section className="card">
        <h3>Employees (for assignment)</h3>
        <table>
          <thead>
            <tr><th>ID</th><th>Name</th><th>Email</th><th>Department</th></tr>
          </thead>
          <tbody>
            {employees.map((employee) => (
              <tr key={employee.id}>
                <td>{employee.id}</td>
                <td>{employee.name}</td>
                <td>{employee.email}</td>
                <td>{employee.department}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>
    </div>
  )
}
