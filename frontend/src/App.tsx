import { NavLink, Route, Routes } from 'react-router-dom'
import AssetsPage from './pages/AssetsPage'
import RegisterPage from './pages/RegisterPage'
import AuditPage from './pages/AuditPage'
import ReportsPage from './pages/ReportsPage'

export default function App() {
  return (
    <div className="app-shell">
      <header className="topbar">
        <strong>Asset Inventory</strong>
        <nav>
          <NavLink to="/" end>Assets</NavLink>
          <NavLink to="/register">Register</NavLink>
          <NavLink to="/audit">Audit Trail</NavLink>
          <NavLink to="/reports">Reports</NavLink>
        </nav>
      </header>
      <main className="content">
        <Routes>
          <Route path="/" element={<AssetsPage />} />
          <Route path="/register" element={<RegisterPage />} />
          <Route path="/audit" element={<AuditPage />} />
          <Route path="/reports" element={<ReportsPage />} />
        </Routes>
      </main>
    </div>
  )
}
