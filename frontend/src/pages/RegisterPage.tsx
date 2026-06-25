import { FormEvent, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../api/client'
import { Alert, PageHeader } from '../components/ui'
import type { AssetCondition } from '../types'

const ACTOR = 'admin@example.com'

export default function RegisterPage() {
  const navigate = useNavigate()
  const [error, setError] = useState<string | null>(null)
  const [success, setSuccess] = useState<string | null>(null)
  const [form, setForm] = useState({
    asset_type: 'laptop',
    model: '',
    serial_number: '',
    asset_tag: '',
    condition: 'good' as AssetCondition,
    notes: '',
  })

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setSuccess(null)
    try {
      const asset = await api.createAsset({
        ...form,
        notes: form.notes || undefined,
        actor: ACTOR,
      })
      setSuccess(`Registered ${asset.asset_tag} successfully`)
      setTimeout(() => navigate('/'), 800)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Registration failed')
    }
  }

  return (
    <div className="stack">
      <PageHeader title="Register Asset" subtitle="Add a new asset to the catalog with type, model, serial/tag, and condition." />

      {error && <Alert message={error} />}
      {success && <Alert message={success} kind="success" />}

      <section className="card">
        <form onSubmit={handleSubmit}>
          <label>
            Asset type
            <select value={form.asset_type} onChange={(e) => setForm({ ...form, asset_type: e.target.value })}>
              <option value="laptop">Laptop</option>
              <option value="monitor">Monitor</option>
              <option value="phone">Phone</option>
              <option value="license">License</option>
              <option value="peripheral">Peripheral</option>
            </select>
          </label>
          <label>
            Model
            <input required value={form.model} onChange={(e) => setForm({ ...form, model: e.target.value })} />
          </label>
          <label>
            Serial number
            <input required value={form.serial_number} onChange={(e) => setForm({ ...form, serial_number: e.target.value })} />
          </label>
          <label>
            Asset tag
            <input required value={form.asset_tag} onChange={(e) => setForm({ ...form, asset_tag: e.target.value })} />
          </label>
          <label>
            Condition
            <select value={form.condition} onChange={(e) => setForm({ ...form, condition: e.target.value as AssetCondition })}>
              <option value="new">New</option>
              <option value="good">Good</option>
              <option value="fair">Fair</option>
              <option value="poor">Poor</option>
            </select>
          </label>
          <label>
            Notes
            <textarea value={form.notes} onChange={(e) => setForm({ ...form, notes: e.target.value })} rows={3} />
          </label>
          <button type="submit">Register asset</button>
        </form>
      </section>
    </div>
  )
}
