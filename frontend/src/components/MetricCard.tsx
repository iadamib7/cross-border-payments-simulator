type Props = {
  label: string
  value: string | number
  helper?: string
}

export function MetricCard({ label, value, helper }: Props) {
  return (
    <div className="card metric-card">
      <p className="eyebrow">{label}</p>
      <h3>{value}</h3>
      {helper ? <p className="helper">{helper}</p> : null}
    </div>
  )
}
