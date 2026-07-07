import { cn } from '@/lib/utils'

export function BorderBeam({ className, size = 200, duration = 12, delay = 0 }) {
  return (
    <div
      style={{
        '--size': size,
        '--duration': duration,
        '--delay': `-${delay}s`,
        '--border-width': '1.5px',
        '--color-from': '#6366f1',
        '--color-to': '#a78bfa',
      }}
      className={cn(
        'pointer-events-none absolute inset-0 rounded-[inherit] [border:var(--border-width)_solid_transparent]',
        '[background:linear-gradient(#1e1b4b,#1e1b4b)_padding-box,conic-gradient(from_calc(360deg*var(--delay)/var(--duration)),var(--color-from),var(--color-to),transparent_30%)_border-box]',
        '[animation:border-beam_var(--duration)s_linear_infinite]',
        '[animation-delay:var(--delay)]',
        className,
      )}
    />
  )
}
