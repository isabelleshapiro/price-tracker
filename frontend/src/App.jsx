import { useState, useEffect } from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import {
  TrendingDown, TrendingUp, Minus, Trash2, ExternalLink,
  Package, DollarSign, Tag,
} from 'lucide-react'
import { NumberTicker } from '@/components/magicui/NumberTicker'
import { ShimmerButton } from '@/components/magicui/ShimmerButton'
import { Sparkles } from '@/components/magicui/Sparkles'
import { PriceChart } from '@/components/PriceChart'
import { cn } from '@/lib/utils'

const API = 'http://localhost:8080/api'

function storeName(url) {
  try {
    return new URL(url).hostname.replace('www.', '').split('.')[0]
  } catch {
    return 'store'
  }
}

function faviconURL(url) {
  try {
    const { origin } = new URL(url)
    return `${origin}/favicon.ico`
  } catch {
    return null
  }
}

function PriceChange({ item }) {
  const history = item.history
  if (!history || history.length < 2) return null
  const prev = history[history.length - 2].price
  const curr = item.current_price
  const diff = curr - prev
  const pct = Math.abs(diff / prev) * 100

  if (Math.abs(diff) < 0.01) return (
    <span className="flex items-center gap-1 text-xs text-slate-500">
      <Minus size={12} /> No change
    </span>
  )
  if (diff < 0) return (
    <span className="flex items-center gap-1 text-xs font-medium text-emerald-400">
      <TrendingDown size={12} /> −${Math.abs(diff).toFixed(2)} ({pct.toFixed(1)}% off)
    </span>
  )
  return (
    <span className="flex items-center gap-1 text-xs font-medium text-rose-400">
      <TrendingUp size={12} /> +${diff.toFixed(2)} ({pct.toFixed(1)}%)
    </span>
  )
}

function ItemCard({ item, onDelete }) {
  const [expanded, setExpanded] = useState(false)
  const [history, setHistory] = useState(item.history || null)
  const [loadingHistory, setLoadingHistory] = useState(false)
  const favicon = faviconURL(item.url)

  async function toggleExpand() {
    if (!expanded && !history) {
      setLoadingHistory(true)
      try {
        const res = await fetch(`${API}/items/${item.id}/history`)
        const data = await res.json()
        setHistory(data)
        item.history = data
      } catch {
        setHistory([])
      } finally {
        setLoadingHistory(false)
      }
    }
    setExpanded(e => !e)
  }

  return (
    <motion.div
      layout
      initial={{ opacity: 0, y: 16 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, y: -12, scale: 0.97 }}
      transition={{ duration: 0.25 }}
      className="relative overflow-hidden rounded-2xl border border-white/10 bg-[#12122a]/80 backdrop-blur shadow-lg"
    >
      <div className="px-5 py-4 flex items-start gap-4">
        {/* Favicon / store icon */}
        <div className="flex-shrink-0 mt-0.5 w-9 h-9 rounded-lg bg-white/5 border border-white/10 flex items-center justify-center overflow-hidden">
          {favicon ? (
            <img src={favicon} className="w-5 h-5 object-contain" onError={e => { e.target.style.display='none' }} alt="" />
          ) : (
            <Package size={16} className="text-slate-500" />
          )}
        </div>

        {/* Name + store + change */}
        <div className="min-w-0 flex-1">
          <p className="font-semibold text-slate-100 leading-snug truncate">{item.name || 'Unknown item'}</p>
          <div className="flex items-center gap-2 mt-0.5">
            <span className="text-xs text-slate-500 capitalize">{storeName(item.url)}</span>
            <span className="text-slate-700">·</span>
            <PriceChange item={item} />
          </div>
          <a
            href={item.url}
            target="_blank"
            rel="noreferrer"
            className="inline-flex items-center gap-1 text-xs text-indigo-400 hover:text-indigo-300 mt-1 transition-colors"
          >
            View item <ExternalLink size={10} />
          </a>
        </div>

        {/* Price + actions */}
        <div className="flex flex-col items-end gap-2 flex-shrink-0">
          <span className="text-xl font-bold text-violet-300 tabular-nums">
            {item.current_price > 0 ? `$${item.current_price.toFixed(2)}` : 'N/A'}
          </span>
          <div className="flex items-center gap-2">
            <button
              onClick={toggleExpand}
              className={cn(
                'text-xs px-2.5 py-1 rounded-lg border transition-colors',
                expanded
                  ? 'bg-indigo-500/20 border-indigo-500/30 text-indigo-300'
                  : 'border-white/10 text-slate-400 hover:text-slate-200 hover:border-white/20'
              )}
            >
              Historical Price
            </button>
            <button
              onClick={() => onDelete(item.id)}
              className="text-slate-600 hover:text-rose-400 transition-colors"
              title="Stop tracking"
            >
              <Trash2 size={14} />
            </button>
          </div>
        </div>
      </div>

      {/* Expandable chart */}
      <AnimatePresence>
        {expanded && (
          <motion.div
            initial={{ height: 0, opacity: 0 }}
            animate={{ height: 'auto', opacity: 1 }}
            exit={{ height: 0, opacity: 0 }}
            transition={{ duration: 0.25 }}
            className="overflow-hidden border-t border-white/5"
          >
            <div className="px-4 py-3">
              {loadingHistory ? (
                <p className="py-4 text-center text-xs text-slate-500">Loading history…</p>
              ) : (
                <PriceChart history={history} />
              )}
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </motion.div>
  )
}

function StatCard({ icon: Icon, label, children }) {
  return (
    <div className="rounded-2xl border border-white/10 bg-[#12122a]/60 backdrop-blur px-5 py-4 flex items-center gap-4">
      <div className="w-10 h-10 rounded-xl bg-indigo-500/15 flex items-center justify-center flex-shrink-0">
        <Icon size={18} className="text-indigo-400" />
      </div>
      <div>
        <p className="text-xs text-slate-500 font-medium">{label}</p>
        <div className="text-lg font-bold text-slate-100">{children}</div>
      </div>
    </div>
  )
}

export default function App() {
  const [items, setItems] = useState([])
  const [url, setUrl] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [sort, setSort] = useState('added')

  useEffect(() => { fetchItems() }, [])

  async function fetchItems() {
    try {
      const res = await fetch(`${API}/items`)
      const data = await res.json()
      setItems(Array.isArray(data) ? data : [])
    } catch {
      setItems([])
    }
  }

  async function addItem(e) {
    e.preventDefault()
    if (!url.trim()) return
    setLoading(true)
    setError('')
    try {
      const res = await fetch(`${API}/items`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ url: url.trim() }),
      })
      const data = await res.json()
      if (!res.ok) {
        setError(data.error || 'Something went wrong.')
      } else {
        setUrl('')
        await fetchItems()
      }
    } catch {
      setError('Could not reach the server. Is the backend running?')
    } finally {
      setLoading(false)
    }
  }

  async function deleteItem(id) {
    await fetch(`${API}/items/${id}`, { method: 'DELETE' })
    setItems(items.filter(i => i.id !== id))
  }

  const totalValue = items.reduce((s, i) => s + (i.current_price || 0), 0)

  const sorted = [...items].sort((a, b) => {
    if (sort === 'price-asc') return a.current_price - b.current_price
    if (sort === 'price-desc') return b.current_price - a.current_price
    if (sort === 'name') return (a.name || '').localeCompare(b.name || '')
    return new Date(b.created_at) - new Date(a.created_at)
  })

  return (
    <div className="min-h-screen bg-[#070714] text-slate-100">
      {/* Ambient background glow */}
      <div className="pointer-events-none fixed inset-0 overflow-hidden">
        <div className="absolute -top-32 left-1/2 -translate-x-1/2 w-[600px] h-[400px] bg-indigo-600/20 rounded-full blur-3xl" />
        <div className="absolute top-1/3 right-0 w-[300px] h-[300px] bg-violet-700/10 rounded-full blur-3xl" />
      </div>

      <div className="relative max-w-4xl mx-auto px-4 py-14">

        {/* Header */}
        <div className="mb-10 text-center">
          <Sparkles count={10} color="#818cf8">
            <h1 className="text-4xl font-extrabold tracking-tight bg-gradient-to-br from-indigo-300 via-violet-300 to-purple-400 bg-clip-text text-transparent">
              Price Tracker
            </h1>
          </Sparkles>
          <p className="mt-2 text-sm text-slate-400">
            Paste any product URL and get emailed when the price drops.
          </p>
        </div>

        {/* Stats row */}
        {items.length > 0 && (
          <motion.div
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            className="grid grid-cols-2 gap-3 mb-8"
          >
            <StatCard icon={DollarSign} label="Total tracked value">
              <NumberTicker value={totalValue} prefix="$" decimalPlaces={2} className="text-lg font-bold text-slate-100" />
            </StatCard>
            <StatCard icon={Tag} label="Items tracked">
              <NumberTicker value={items.length} decimalPlaces={0} className="text-lg font-bold text-slate-100" />
            </StatCard>
          </motion.div>
        )}

        {/* Input form */}
        <form onSubmit={addItem} className="flex gap-2 mb-4">
          <input
            type="url"
            value={url}
            onChange={e => setUrl(e.target.value)}
            placeholder="https://shop.lululemon.com/..."
            className="flex-1 rounded-xl border border-white/10 bg-white/5 px-4 py-2.5 text-sm text-slate-100 placeholder:text-slate-600 focus:outline-none focus:ring-2 focus:ring-indigo-500/60 backdrop-blur transition"
            disabled={loading}
          />
          <ShimmerButton type="submit" disabled={loading || !url.trim()}>
            {loading ? 'Tracking…' : 'Track'}
          </ShimmerButton>
        </form>

        {loading && (
          <motion.p
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            className="text-center text-xs text-slate-500 mb-4"
          >
            Fetching price — may take up to 30 seconds for JS-rendered sites…
          </motion.p>
        )}

        {error && (
          <motion.div
            initial={{ opacity: 0, y: -6 }}
            animate={{ opacity: 1, y: 0 }}
            className="mb-4 rounded-xl border border-rose-500/30 bg-rose-500/10 px-4 py-3 text-sm text-rose-400"
          >
            {error}
          </motion.div>
        )}

        {/* Sort controls */}
        {items.length > 1 && (
          <div className="flex items-center justify-end gap-2 mb-3">
            <span className="text-xs text-slate-600">Sort:</span>
            {[['added', 'Date added'], ['price-asc', 'Price ↑'], ['price-desc', 'Price ↓'], ['name', 'Name']].map(([val, label]) => (
              <button
                key={val}
                onClick={() => setSort(val)}
                className={cn(
                  'text-xs px-2.5 py-1 rounded-lg transition-colors',
                  sort === val
                    ? 'bg-indigo-500/20 text-indigo-300 border border-indigo-500/30'
                    : 'text-slate-500 hover:text-slate-300'
                )}
              >
                {label}
              </button>
            ))}
          </div>
        )}

        {/* Items list */}
        {items.length === 0 && !loading ? (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            className="text-center py-20 text-slate-600 text-sm"
          >
            <Package size={36} className="mx-auto mb-3 opacity-30" />
            No items tracked yet. Paste a URL above to get started.
          </motion.div>
        ) : (
          <AnimatePresence mode="popLayout">
            <div className="grid grid-cols-2 gap-3">
              {sorted.map(item => (
                <ItemCard key={item.id} item={item} onDelete={deleteItem} />
              ))}
            </div>
          </AnimatePresence>
        )}
      </div>
    </div>
  )
}
