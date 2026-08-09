import { type ButtonHTMLAttributes, forwardRef } from 'react';

type Variant = 'primary' | 'secondary' | 'ghost' | 'icon';
type Size = 'sm' | 'md' | 'lg';

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: Variant;
  size?: Size;
  loading?: boolean;
  glow?: boolean;
}

const base = 'inline-flex items-center justify-center gap-2 font-semibold transition-all ' +
             'touch-target select-none focus-visible:outline-none focus-visible:ring-2 ' +
             'focus-visible:ring-primary focus-visible:ring-offset-2 focus-visible:ring-offset-bg-base ' +
             'disabled:opacity-40 disabled:cursor-not-allowed';

const variants: Record<Variant, string> = {
  primary:   'bg-primary text-white rounded-md hover:bg-primary-soft active:scale-95',
  secondary: 'bg-bg-elevated text-text-primary rounded-md hover:bg-bg-divider active:scale-95 border border-bg-divider',
  ghost:     'bg-transparent text-text-primary rounded-md hover:bg-bg-glass active:scale-95',
  icon:      'bg-transparent text-text-primary rounded-full hover:bg-bg-elevated active:scale-90',
};

const sizes: Record<Size, string> = {
  sm: 'h-11 px-3 text-[14px]',  // 44px min (WCAG AAA touch target)
  md: 'h-12 px-5 text-base',
  lg: 'h-14 px-7 text-[17px]',
};

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(
  ({ variant = 'primary', size = 'md', className = '', glow, children, ...props }, ref) => (
    <button
      ref={ref}
      className={`${base} ${variants[variant]} ${variant !== 'icon' ? sizes[size] : 'w-12 h-12'} ${glow && variant === 'primary' ? 'glow-primary' : ''} ${className}`}
      {...props}
    >
      {children}
    </button>
  )
);
Button.displayName = 'Button';
