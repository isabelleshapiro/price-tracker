import { useEffect, useRef } from 'react'
import { useInView, useMotionValue, useSpring } from 'framer-motion'
import { cn } from '@/lib/utils'

export function NumberTicker({ value, decimalPlaces = 2, className, prefix = '' }) {
  const ref = useRef(null)
  const motionVal = useMotionValue(0)
  const spring = useSpring(motionVal, { damping: 60, stiffness: 100 })
  const isInView = useInView(ref, { once: true, margin: '0px' })

  useEffect(() => {
    if (isInView) motionVal.set(value)
  }, [isInView, motionVal, value])

  useEffect(() => {
    return spring.on('change', latest => {
      if (ref.current) {
        ref.current.textContent = prefix + latest.toFixed(decimalPlaces)
      }
    })
  }, [spring, decimalPlaces, prefix])

  return (
    <span ref={ref} className={cn('tabular-nums tracking-tight', className)}>
      {prefix}0{decimalPlaces > 0 ? '.' + '0'.repeat(decimalPlaces) : ''}
    </span>
  )
}
