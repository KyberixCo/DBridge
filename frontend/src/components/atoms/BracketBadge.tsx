import React from 'react'

interface BracketBadgeProps {
  label: string
  variant?: 'acid' | 'mint' | 'purple' | 'amber' | 'cyan' | 'danger' | 'dim' | 'solid-acid' | 'solid-crimson'
  pulse?: boolean
}

export const BracketBadge: React.FC<BracketBadgeProps> = ({
  label,
  variant = 'acid',
  pulse = false,
}) => {
  if (variant === 'solid-acid') {
    return (
      <span className="inline-flex items-center gap-1.5 px-2 py-0.5 font-mono text-[10px] font-black uppercase bg-accent text-fg-on-accent">
        {pulse && <span className="w-1.5 h-1.5 bg-bg animate-ping shrink-0" />}
        <span>{label}</span>
      </span>
    )
  }

  if (variant === 'solid-crimson') {
    return (
      <span className="inline-flex items-center gap-1.5 px-2 py-0.5 font-mono text-[10px] font-black uppercase bg-danger text-fg-on-danger">
        {pulse && <span className="w-1.5 h-1.5 bg-fg-on-danger animate-ping shrink-0" />}
        <span>{label}</span>
      </span>
    )
  }

  const colorClasses = {
    acid: "text-accent border-border-strong bg-surface-1",
    mint: "text-success border-border-strong bg-surface-1",
    purple: "text-accent-2 border-border-strong bg-surface-1",
    amber: "text-warn border-border-strong bg-surface-1",
    cyan: "text-info border-border-strong bg-surface-1",
    danger: "text-danger-soft border-border-strong bg-surface-1",
    dim: "text-fg-muted border-border bg-surface-1",
  }[variant] || "text-accent border-border-strong bg-surface-1"

  return (
    <span className={`inline-flex items-center gap-1.5 px-2 py-0.5 font-mono text-[10px] font-extrabold uppercase border ${colorClasses}`}>
      {pulse && (
        <span className="w-1.5 h-1.5 rounded-full bg-current animate-pulse shrink-0" />
      )}
      <span>[ {label} ]</span>
    </span>
  )
}
