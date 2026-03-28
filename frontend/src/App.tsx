import { useEffect, useMemo, useState } from 'react'
import { BarChart, Bar, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { MetricCard } from './components/MetricCard'
import { getJson, postJson } from './lib/api'

type Institution = { id: string; name: string; country: string; type: string }
type Account = { id: string; institution_id: string; owner: string; balances: Record<string, number> }
type Transfer = {
  id: string
  source_account_id: string
  destination_account_id: string
  source_currency: string
  destination_currency: string
  source_amount: number
  destination_amount: number
  fx_rate: number
  route: string
  fee: number
  status: string
  created_at: string
  failure_reason?: string
}
type LedgerEntry = { id: string; transfer_id: string; account_id: string; currency: string; delta: number; description: string; created_at: string }
type Metrics = {
  institutions: number
  accounts: number
  transfers: number
  settled_volume_usd: number
  failed_transfers: number
  status_breakdown: Record<string, number>
}

type TransferForm = {
  source_account_id: string
  destination_account_id: string
  source_currency: string
  destination_currency: string
  amount: number
  route_preference: string
}

const initialForm: TransferForm = {
  source_account_id: 'acct-alex-usd',
  destination_account_id: 'acct-ama-ghs',
  source_currency: 'USD',
  destination_currency: 'GHS',
  amount: 100,
  route_preference: 'cheapest',
}

export default function App() {
  const [institutions, setInstitutions] = useState<Institution[]>([])
  const [accounts, setAccounts] = useState<Account[]>([])
  const [transfers, setTransfers] = useState<Transfer[]>([])
  const [entries, setEntries] = useState<LedgerEntry[]>([])
  const [metrics, setMetrics] = useState<Metrics | null>(null)
  const [form, setForm] = useState<TransferForm>(initialForm)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  async function load() {
    setLoading(true)
    setError(null)
    try {
      const [i, a, t, l, m] = await Promise.all([
        getJson<Institution[]>('/api/institutions'),
        getJson<Account[]>('/api/accounts'),
        getJson<Transfer[]>('/api/transfers'),
        getJson<LedgerEntry[]>('/api/ledger'),
        getJson<Metrics>('/api/metrics'),
      ])
      setInstitutions(i)
      setAccounts(a)
      setTransfers(t)
      setEntries(l)
      setMetrics(m)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load data')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void load()
  }, [])

  const chartData = useMemo(() => {
    if (!metrics) return []
    return Object.entries(metrics.status_breakdown).map(([status, count]) => ({ status, count }))
  }, [metrics])

  async function submitTransfer(e: React.FormEvent) {
    e.preventDefault()
    setSubmitting(true)
    setError(null)
    try {
      await postJson<Transfer>('/api/transfers', form)
      await load()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not submit transfer')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="page">
      <header className="hero">
        <div>
          <p className="eyebrow">Portfolio Project</p>
          <h1>Cross-Border Payments Simulator</h1>
          <p className="hero-copy">
            Simulate payment routing, FX conversion, ledger movements, settlement outcomes, and dashboard analytics across banks and wallets.
          </p>
        </div>
        <button className="refresh-btn" onClick={() => void load()} disabled={loading}>
          Refresh data
        </button>
      </header>

      {error ? <div className="error-banner">{error}</div> : null}

      {metrics ? (
        <section className="metrics-grid">
          <MetricCard label="Institutions" value={metrics.institutions} />
          <MetricCard label="Accounts" value={metrics.accounts} />
          <MetricCard label="Transfers" value={metrics.transfers} />
          <MetricCard label="Settled Volume" value={`$${metrics.settled_volume_usd.toFixed(2)}`} helper="Normalized to USD" />
        </section>
      ) : null}

      <section className="content-grid">
        <div className="card">
          <h2>Create Transfer</h2>
          <form className="transfer-form" onSubmit={submitTransfer}>
            <label>
              Source Account
              <select value={form.source_account_id} onChange={(e) => setForm({ ...form, source_account_id: e.target.value })}>
                {accounts.map((account) => (
                  <option key={account.id} value={account.id}>{account.owner} ({account.id})</option>
                ))}
              </select>
            </label>
            <label>
              Destination Account
              <select value={form.destination_account_id} onChange={(e) => setForm({ ...form, destination_account_id: e.target.value })}>
                {accounts.map((account) => (
                  <option key={account.id} value={account.id}>{account.owner} ({account.id})</option>
                ))}
              </select>
            </label>
            <div className="inline-grid">
              <label>
                Send Currency
                <input value={form.source_currency} onChange={(e) => setForm({ ...form, source_currency: e.target.value.toUpperCase() })} />
              </label>
              <label>
                Receive Currency
                <input value={form.destination_currency} onChange={(e) => setForm({ ...form, destination_currency: e.target.value.toUpperCase() })} />
              </label>
            </div>
            <div className="inline-grid">
              <label>
                Amount
                <input type="number" min="1" step="0.01" value={form.amount} onChange={(e) => setForm({ ...form, amount: Number(e.target.value) })} />
              </label>
              <label>
                Routing Preference
                <select value={form.route_preference} onChange={(e) => setForm({ ...form, route_preference: e.target.value })}>
                  <option value="cheapest">Cheapest</option>
                  <option value="fastest">Fastest</option>
                  <option value="balanced">Balanced</option>
                </select>
              </label>
            </div>
            <button type="submit" disabled={submitting}>{submitting ? 'Submitting...' : 'Send Payment'}</button>
          </form>
        </div>

        <div className="card chart-card">
          <h2>Status Breakdown</h2>
          <div className="chart-wrap">
            <ResponsiveContainer width="100%" height={260}>
              <BarChart data={chartData}>
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="status" />
                <YAxis allowDecimals={false} />
                <Tooltip />
                <Bar dataKey="count" />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </div>
      </section>

      <section className="content-grid lower-grid">
        <div className="card">
          <h2>Accounts</h2>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Owner</th>
                  <th>Institution</th>
                  <th>Balances</th>
                </tr>
              </thead>
              <tbody>
                {accounts.map((account) => (
                  <tr key={account.id}>
                    <td>{account.owner}</td>
                    <td>{institutions.find((i) => i.id === account.institution_id)?.name ?? account.institution_id}</td>
                    <td>{Object.entries(account.balances).map(([currency, amount]) => `${currency} ${amount.toFixed(2)}`).join(', ')}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>

        <div className="card">
          <h2>Recent Transfers</h2>
          <div className="list-wrap">
            {transfers.map((transfer) => (
              <div key={transfer.id} className="list-item">
                <div>
                  <strong>{transfer.source_currency} {transfer.source_amount.toFixed(2)}</strong> to {transfer.destination_currency} {transfer.destination_amount.toFixed(2)}
                  <p>{transfer.route} · fee {transfer.fee.toFixed(2)} · {transfer.status}</p>
                </div>
                <span>{new Date(transfer.created_at).toLocaleString()}</span>
              </div>
            ))}
            {!transfers.length ? <p>No transfers yet.</p> : null}
          </div>
        </div>
      </section>

      <section className="card">
        <h2>Latest Ledger Entries</h2>
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Transfer</th>
                <th>Account</th>
                <th>Currency</th>
                <th>Delta</th>
                <th>Description</th>
              </tr>
            </thead>
            <tbody>
              {entries.map((entry) => (
                <tr key={entry.id}>
                  <td>{entry.transfer_id.slice(0, 8)}</td>
                  <td>{entry.account_id}</td>
                  <td>{entry.currency}</td>
                  <td>{entry.delta.toFixed(2)}</td>
                  <td>{entry.description}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      {loading ? <div className="loading">Loading...</div> : null}
    </div>
  )
}
