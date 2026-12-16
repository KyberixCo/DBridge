import React, { useEffect, useRef, useState } from 'react';
import { Check, ChevronDown } from '../../icons';
import { buttonClass } from './Button';
import { useOutsideClose } from './Menu';

export interface SelectOption {
  value: string;
  label: React.ReactNode;
  disabled?: boolean;
}

export interface SelectAction {
  label: React.ReactNode;
  icon?: React.ReactNode;
  onSelect: () => void;
}

export interface SelectProps {
  value: string;
  options: SelectOption[];
  onChange: (value: string) => void;
  placeholder?: React.ReactNode;
  action?: SelectAction;
  title?: string;
  ariaLabel?: string;
  disabled?: boolean;
  align?: 'left' | 'right';
  /** Extra classes for the trigger button (e.g. a max width). */
  className?: string;
  /** Extra classes for the list panel (e.g. a min width). */
  menuClassName?: string;
}

/**
 * Standard dropdown. Same visual language as the Query Studio File menu:
 * secondary small trigger, surface panel with border and shadow, mono rows
 * with a hover state and a check mark on the selected option.
 */
export const Select: React.FC<SelectProps> = ({
  value,
  options,
  onChange,
  placeholder,
  action,
  title,
  ariaLabel,
  disabled = false,
  align = 'left',
  className = '',
  menuClassName = '',
}) => {
  const [open, setOpen] = useState(false);
  const [activeIndex, setActiveIndex] = useState(-1);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const listRef = useOutsideClose(open, () => setOpen(false));

  const selectedIndex = options.findIndex((o) => o.value === value);
  const selected = selectedIndex >= 0 ? options[selectedIndex] : undefined;

  useEffect(() => {
    if (open) setActiveIndex(selectedIndex);
  }, [open, selectedIndex]);

  const move = (delta: number) => {
    if (options.length === 0) return;
    let next = activeIndex;
    for (let step = 0; step < options.length; step += 1) {
      next = (next + delta + options.length) % options.length;
      if (!options[next].disabled) {
        setActiveIndex(next);
        return;
      }
    }
  };

  const pick = (index: number) => {
    const option = options[index];
    if (!option || option.disabled) return;
    setOpen(false);
    if (option.value !== value) onChange(option.value);
  };

  const handleKeyDown = (event: React.KeyboardEvent<HTMLButtonElement>) => {
    if (disabled) return;
    if (!open) {
      if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(event.key)) {
        event.preventDefault();
        setOpen(true);
      }
      return;
    }
    switch (event.key) {
      case 'ArrowDown':
        event.preventDefault();
        move(1);
        break;
      case 'ArrowUp':
        event.preventDefault();
        move(-1);
        break;
      case 'Home':
        event.preventDefault();
        setActiveIndex(options.findIndex((o) => !o.disabled));
        break;
      case 'End': {
        event.preventDefault();
        for (let i = options.length - 1; i >= 0; i -= 1) {
          if (!options[i].disabled) {
            setActiveIndex(i);
            break;
          }
        }
        break;
      }
      case 'Enter':
      case ' ':
        event.preventDefault();
        if (activeIndex >= 0) pick(activeIndex);
        break;
      case 'Escape':
        event.preventDefault();
        setOpen(false);
        break;
      case 'Tab':
        setOpen(false);
        break;
      default:
        break;
    }
  };

  return (
    <div
      className="relative"
      ref={listRef}
      onKeyDown={(event) => {
        if (event.key === 'Escape' && open) {
          setOpen(false);
          triggerRef.current?.focus();
        }
      }}
    >
      <button
        ref={triggerRef}
        type="button"
        role="combobox"
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-label={ariaLabel}
        title={title}
        disabled={disabled}
        onClick={() => setOpen((current) => !current)}
        onKeyDown={handleKeyDown}
        className={`${buttonClass('secondary', 'sm')} justify-between gap-2 min-w-[140px] ${className}`}
      >
        <span className={`truncate ${selected ? '' : 'text-fg-muted'}`}>{selected ? selected.label : placeholder}</span>
        <ChevronDown className="w-3 h-3 shrink-0" />
      </button>
      {open && (
        <div
          role="listbox"
          aria-label={ariaLabel}
          className={`absolute top-full mt-1 z-40 min-w-full max-h-72 overflow-y-auto bg-surface-1 border border-border shadow-xl py-1 ${
            align === 'right' ? 'right-0' : 'left-0'
          } ${menuClassName}`}
        >
          {options.map((option, index) => {
            const isSelected = option.value === value;
            return (
              <button
                key={option.value}
                type="button"
                role="option"
                aria-selected={isSelected}
                disabled={option.disabled}
                onMouseEnter={() => setActiveIndex(index)}
                onClick={() => pick(index)}
                className={`w-full flex items-center gap-2 px-3 py-1.5 text-left text-xs font-mono hover:bg-surface-3 disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer ${
                  isSelected ? 'text-accent' : 'text-fg'
                } ${index === activeIndex ? 'bg-surface-3' : ''}`}
              >
                <Check className={`w-3 h-3 shrink-0 ${isSelected ? 'opacity-100' : 'opacity-0'}`} />
                <span className="flex-1 truncate">{option.label}</span>
              </button>
            );
          })}
          {action && (
            <>
              <div className="my-1 border-t border-border-subtle" />
              <button
                type="button"
                role="option"
                aria-selected={false}
                onClick={() => {
                  setOpen(false);
                  action.onSelect();
                }}
                className="w-full flex items-center gap-2 px-3 py-1.5 text-left text-xs font-mono text-fg hover:bg-surface-3 cursor-pointer"
              >
                {action.icon ? (
                  <span className="shrink-0 text-fg-muted">{action.icon}</span>
                ) : (
                  <span className="w-3 shrink-0" aria-hidden="true" />
                )}
                <span className="flex-1 truncate">{action.label}</span>
              </button>
            </>
          )}
        </div>
      )}
    </div>
  );
};
