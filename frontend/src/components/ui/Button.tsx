import React from 'react';

type Variant = 'primary' | 'secondary' | 'ghost' | 'danger';
type Size = 'sm' | 'md';

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: Variant;
  size?: Size;
  icon?: React.ReactNode;
}

const variants: Record<Variant, string> = {
  primary: 'bg-accent text-fg-on-accent border-accent hover:bg-accent-hover',
  secondary: 'bg-transparent text-fg border-border-strong hover:border-accent hover:text-accent',
  ghost: 'bg-transparent text-fg-muted border-transparent hover:text-fg hover:bg-surface-3',
  danger: 'bg-transparent text-danger-soft border-danger/60 hover:bg-danger hover:text-fg-on-danger hover:border-danger',
};

const sizes: Record<Size, string> = {
  sm: 'px-2.5 py-1 text-[11px] min-h-[28px] gap-1.5',
  md: 'px-3.5 py-1.5 text-xs min-h-[34px] gap-2',
};

export const buttonClass = (variant: Variant = 'secondary', size: Size = 'md') =>
  `inline-flex items-center justify-center border font-mono font-bold transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed ${variants[variant]} ${sizes[size]}`;

export const Button: React.FC<ButtonProps> = ({
  variant = 'secondary',
  size = 'md',
  icon,
  className = '',
  type = 'button',
  children,
  ...props
}) => (
  <button type={type} className={`${buttonClass(variant, size)} ${className}`} {...props}>
    {icon && <span className="flex items-center shrink-0">{icon}</span>}
    {children}
  </button>
);
