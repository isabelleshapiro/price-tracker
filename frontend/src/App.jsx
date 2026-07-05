import { useState, useEffect } from 'react'

const API = 'http://localhost:8080/api'

function App() {
  const [items, setItems] = useState([])
  const [url, setUrl] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    fetchItems()
  }, [])

  async function fetchItems() {
    const res = await fetch(`${API}/items`)
    const data = await res.json()
    setItems(data)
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

  return (
    <div className="min-h-screen bg-gray-50">
      <div className="max-w-2xl mx-auto px-4 py-12">

        <h1 className="text-3xl font-bold text-gray-900 mb-2">Price Tracker</h1>
        <p className="text-gray-500 mb-8">Paste a link to any product and we'll track the price for you.</p>

        <form onSubmit={addItem} className="flex gap-2 mb-6">
          <input
            type="url"
            value={url}
            onChange={e => setUrl(e.target.value)}
            placeholder="https://www.amazon.com/..."
            className="flex-1 border border-gray-300 rounded-lg px-4 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
            disabled={loading}
          />
          <button
            type="submit"
            disabled={loading || !url.trim()}
            className="bg-blue-600 text-white px-5 py-2 rounded-lg text-sm font-medium hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            {loading ? 'Tracking…' : 'Track'}
          </button>
        </form>

        {error && (
          <div className="bg-red-50 border border-red-200 text-red-700 text-sm rounded-lg px-4 py-3 mb-6">
            {error}
          </div>
        )}

        {loading && (
          <div className="text-center text-gray-400 text-sm py-4">
            Loading page and extracting price — this may take up to 30 seconds…
          </div>
        )}

        {items.length === 0 && !loading ? (
          <div className="text-center text-gray-400 text-sm py-12">
            No items tracked yet. Paste a URL above to get started.
          </div>
        ) : (
          <ul className="space-y-3">
            {items.map(item => (
              <li key={item.id} className="bg-white border border-gray-200 rounded-xl px-5 py-4 flex items-center justify-between shadow-sm">
                <div className="min-w-0 flex-1">
                  <p className="font-medium text-gray-900 truncate">{item.name || 'Unknown item'}</p>
                  <a
                    href={item.url}
                    target="_blank"
                    rel="noreferrer"
                    className="text-xs text-blue-500 hover:underline truncate block"
                  >
                    {item.url}
                  </a>
                  <p className="text-xs text-gray-400 mt-1">Added {new Date(item.created_at).toLocaleDateString()}</p>
                </div>
                <div className="ml-4 flex items-center gap-4">
                  <span className="text-lg font-semibold text-green-600">
                    {item.current_price > 0 ? `$${item.current_price.toFixed(2)}` : 'N/A'}
                  </span>
                  <button
                    onClick={() => deleteItem(item.id)}
                    className="text-gray-300 hover:text-red-400 transition-colors text-lg leading-none"
                    title="Remove"
                  >
                    ×
                  </button>
                </div>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  )
}

export default App
