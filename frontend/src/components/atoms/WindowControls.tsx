import React from 'react'
import {
  WindowMinimise,
  WindowToggleMaximise,
  Quit,
} from '../../../wailsjs/runtime/runtime'

export type PlatformType = 'darwin' | 'windows' | 'other'

interface WindowControlsProps {
  platform?: PlatformType
}

export const WindowControls: React.FC<WindowControlsProps> = ({ platform = 'darwin' }) => {
  const isMac = platform === 'darwin'

  if (isMac) {
    return (
      <div
        style={{ '--wails-draggable': 'no-drag' } as React.CSSProperties}
        className="flex items-center h-full shrink-0 border-r border-border font-mono select-none"
      >
        {/* Terminate / Close (macOS Leftmost - Red) */}
        <button
          type="button"
          onClick={() => Quit()}
          title="CERRAR // [SYS_KILL]"
          aria-label="Cerrar ventana"
          className="h-full px-3 flex items-center justify-center gap-0.5 text-fg-muted hover:text-fg-on-accent hover:bg-danger-soft border-r border-border transition-colors cursor-pointer group"
        >
          <span className="text-[10px] font-bold text-danger-soft/70 group-hover:text-fg-on-accent opacity-60 group-hover:opacity-100">[</span>
          <span className="font-black text-xs leading-none text-danger-soft group-hover:text-fg-on-accent">✕</span>
          <span className="text-[10px] font-bold text-danger-soft/70 group-hover:text-fg-on-accent opacity-60 group-hover:opacity-100">]</span>
        </button>

        {/* Minimise (macOS Center - Amber/Yellow) */}
        <button
          type="button"
          onClick={() => WindowMinimise()}
          title="MINIMIZAR // [SYS_MIN]"
          aria-label="Minimizar ventana"
          className="h-full px-3 flex items-center justify-center gap-0.5 text-fg-muted hover:text-fg-on-accent hover:bg-warn border-r border-border transition-colors cursor-pointer group"
        >
          <span className="text-[10px] font-bold text-warn/70 group-hover:text-fg-on-accent opacity-60 group-hover:opacity-100">[</span>
          <span className="font-black text-xs leading-none -translate-y-0.5 text-warn group-hover:text-fg-on-accent">_</span>
          <span className="text-[10px] font-bold text-warn/70 group-hover:text-fg-on-accent opacity-60 group-hover:opacity-100">]</span>
        </button>

        {/* Toggle Maximise (macOS Rightmost - Mint/Green) */}
        <button
          type="button"
          onClick={() => WindowToggleMaximise()}
          title="MAXIMIZAR / RESTAURAR // [SYS_EXPAND]"
          aria-label="Maximizar o restaurar ventana"
          className="h-full px-3 flex items-center justify-center gap-0.5 text-fg-muted hover:text-fg-on-accent hover:bg-success transition-colors cursor-pointer group"
        >
          <span className="text-[10px] font-bold text-success/70 group-hover:text-fg-on-accent opacity-60 group-hover:opacity-100">[</span>
          <span className="font-black text-[11px] leading-none text-success group-hover:text-fg-on-accent">⛶</span>
          <span className="text-[10px] font-bold text-success/70 group-hover:text-fg-on-accent opacity-60 group-hover:opacity-100">]</span>
        </button>
      </div>
    )
  }

  // Windows / Linux / Standard Controls (Far Right)
  return (
    <div
      style={{ '--wails-draggable': 'no-drag' } as React.CSSProperties}
      className="flex items-center h-full shrink-0 border-l border-border font-mono select-none"
    >
      <button
        type="button"
        onClick={() => WindowMinimise()}
        title="MINIMIZAR // [SYS_MIN]"
        aria-label="Minimizar ventana"
        className="h-full px-3 flex items-center justify-center gap-0.5 text-fg-muted hover:text-fg-on-accent hover:bg-accent border-r border-border transition-colors cursor-pointer group"
      >
        <span className="text-[10px] font-bold opacity-50 group-hover:opacity-100">[</span>
        <span className="font-black text-xs leading-none -translate-y-0.5">_</span>
        <span className="text-[10px] font-bold opacity-50 group-hover:opacity-100">]</span>
      </button>

      <button
        type="button"
        onClick={() => WindowToggleMaximise()}
        title="MAXIMIZAR / RESTAURAR // [SYS_EXPAND]"
        aria-label="Maximizar o restaurar ventana"
        className="h-full px-3 flex items-center justify-center gap-0.5 text-fg-muted hover:text-fg-on-accent hover:bg-accent border-r border-border transition-colors cursor-pointer group"
      >
        <span className="text-[10px] font-bold opacity-50 group-hover:opacity-100">[</span>
        <span className="font-black text-[11px] leading-none">⛶</span>
        <span className="text-[10px] font-bold opacity-50 group-hover:opacity-100">]</span>
      </button>

      <button
        type="button"
        onClick={() => Quit()}
        title="TERMINAR // [SYS_KILL]"
        aria-label="Cerrar ventana"
        className="h-full px-3.5 flex items-center justify-center gap-0.5 text-fg-muted hover:text-fg-on-accent hover:bg-danger-soft transition-colors cursor-pointer group"
      >
        <span className="text-[10px] font-bold opacity-50 group-hover:opacity-100">[</span>
        <span className="font-black text-xs leading-none">✕</span>
        <span className="text-[10px] font-bold opacity-50 group-hover:opacity-100">]</span>
      </button>
    </div>
  )
}
