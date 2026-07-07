import { useEffect, useId, useState } from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import { cn } from '@/lib/utils'

function random(min, max) {
  return Math.random() * (max - min) + min
}

function useSparkles(count = 12) {
  const [sparkles, setSparkles] = useState([])

  useEffect(() => {
    const generate = () =>
      Array.from({ length: count }, (_, i) => ({
        id: i,
        x: random(0, 100),
        y: random(0, 100),
        size: random(4, 9),
        delay: random(0, 1.5),
        duration: random(0.8, 1.6),
      }))

    setSparkles(generate())
    const interval = setInterval(() => setSparkles(generate()), 2000)
    return () => clearInterval(interval)
  }, [count])

  return sparkles
}

export function Sparkles({ children, className, count = 12, color = '#a78bfa' }) {
  const sparkles = useSparkles(count)

  return (
    <span className={cn('relative inline-block', className)}>
      <AnimatePresence>
        {sparkles.map(s => (
          <motion.svg
            key={s.id}
            className="pointer-events-none absolute"
            style={{ left: `${s.x}%`, top: `${s.y}%`, width: s.size, height: s.size }}
            initial={{ opacity: 0, scale: 0 }}
            animate={{ opacity: [0, 1, 0], scale: [0, 1, 0] }}
            transition={{ duration: s.duration, delay: s.delay, ease: 'easeInOut' }}
            viewBox="0 0 160 160"
          >
            <path
              d="M80 7L93 67L153 80L93 93L80 153L67 93L7 80L67 67Z"
              fill={color}
            />
          </motion.svg>
        ))}
      </AnimatePresence>
      <span className="relative z-10">{children}</span>
    </span>
  )
}
