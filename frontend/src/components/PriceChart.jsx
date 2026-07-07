import {
  ResponsiveContainer,
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
} from 'recharts'

function fmt(dateStr) {
  return new Date(dateStr).toLocaleDateString('en-US', { month: 'short', day: 'numeric' })
}

function CustomTooltip({ active, payload, label }) {
  if (!active || !payload?.length) return null
  return (
    <div className="rounded-lg border border-white/10 bg-[#0f0f1a]/90 px-3 py-2 shadow-xl backdrop-blur">
      <p className="text-xs text-slate-400">{fmt(label)}</p>
      <p className="text-sm font-semibold text-violet-300">${payload[0].value.toFixed(2)}</p>
    </div>
  )
}

export function PriceChart({ history }) {
  if (!history || history.length < 2) {
    return (
      <p className="py-4 text-center text-xs text-slate-500">
        Not enough data yet — check back after the next daily scan.
      </p>
    )
  }

  const data = history.map(h => ({ date: h.checked_at, price: h.price }))
  const prices = data.map(d => d.price)
  const minP = Math.min(...prices)
  const maxP = Math.max(...prices)
  const pad = (maxP - minP) * 0.2 || 5

  return (
    <ResponsiveContainer width="100%" height={160}>
      <AreaChart data={data} margin={{ top: 8, right: 4, left: 0, bottom: 0 }}>
        <defs>
          <linearGradient id="priceGrad" x1="0" y1="0" x2="0" y2="1">
            <stop offset="5%" stopColor="#818cf8" stopOpacity={0.3} />
            <stop offset="95%" stopColor="#818cf8" stopOpacity={0} />
          </linearGradient>
        </defs>
        <CartesianGrid strokeDasharray="3 3" stroke="rgba(255,255,255,0.05)" />
        <XAxis
          dataKey="date"
          tickFormatter={fmt}
          tick={{ fill: '#64748b', fontSize: 10 }}
          axisLine={false}
          tickLine={false}
        />
        <YAxis
          domain={[minP - pad, maxP + pad]}
          tickFormatter={v => `$${v.toFixed(0)}`}
          tick={{ fill: '#64748b', fontSize: 10 }}
          axisLine={false}
          tickLine={false}
          width={45}
        />
        <Tooltip content={<CustomTooltip />} />
        <Area
          type="monotone"
          dataKey="price"
          stroke="#818cf8"
          strokeWidth={2}
          fill="url(#priceGrad)"
          dot={false}
          activeDot={{ r: 4, fill: '#a78bfa', strokeWidth: 0 }}
        />
      </AreaChart>
    </ResponsiveContainer>
  )
}
