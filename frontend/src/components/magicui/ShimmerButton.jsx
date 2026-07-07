import { cn } from '@/lib/utils'

export function ShimmerButton({ children, className, disabled, ...props }) {
  return (
    <button
      className={cn(
        'relative inline-flex items-center justify-center overflow-hidden rounded-lg px-6 py-2.5',
        'bg-[linear-gradient(110deg,#6366f1,45%,#a5b4fc,55%,#6366f1)]',
        'bg-[length:200%_100%] font-medium text-white text-sm',
        'transition-[background-position] duration-500 hover:bg-[position:100%]',
        'disabled:opacity-50 disabled:cursor-not-allowed',
        'shadow-[0_0_20px_rgba(99,102,241,0.4)]',
        className,
      )}
      disabled={disabled}
      {...props}
    >
      {children}
    </button>
  )
}
