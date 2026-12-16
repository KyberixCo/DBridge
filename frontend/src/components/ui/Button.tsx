import React from 'react';

type Variant = 'primary' | 'secondary' | 'ghost' | 'danger';
type Size = 'sm' | 'md';

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: Variant;
  size?: Size;
  icon?: React.ReactNode;
}

const variants: Record<Variant, string> = {
  primary: 'bg-[#d9ff3f] text-[#050505] border-[#d9ff3f] hover:bg-[#e6ff7a]',
  secondary: 'bg-transparent text-[#f2efe6] border-[#383838] hover:border-[#d9ff3f] hover:text-[#d9ff3f]',
  ghost: 'bg-transparent text-[#a7a49c] border-transparent hover:text-[#f2efe6] hover:bg-[#141414]',
  danger: 'bg-transparent text-[#fb7185] border-[#e11d48]/60 hover:bg-[#e11d48] hover:text-white hover:border-[#e11d48]',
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
