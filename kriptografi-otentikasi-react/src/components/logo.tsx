// components/logo.tsx
export function Logo({ className = "" }: { className?: string }) {
  return (
    <img
      src="/shadcnblocks-admin-logo.svg"
      className={`h-auto ${className}`} // ✅ height auto, lebar diatur oleh className
      alt="Shadcnblocks"
    />
  )
}
