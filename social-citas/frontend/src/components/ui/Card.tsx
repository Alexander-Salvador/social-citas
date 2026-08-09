import { type HTMLAttributes, type ReactNode } from 'react';

type Variant = 'default' | 'elevated' | 'glass' | 'premium';

interface CardProps extends HTMLAttributes<HTMLDivElement> {
  variant?: Variant;
  children: ReactNode;
}

const variants: Record<Variant, string> = {
  default:  'bg-bg-surface border border-bg-divider rounded-lg shadow-md',
  elevated: 'bg-bg-elevated border border-bg-divider rounded-lg shadow-lg',
  glass:    'bg-white/[0.03] backdrop-blur-xl border border-white/[0.06] rounded-lg',
  premium:  'surface-premium rounded-lg',
};

export function Card({ variant = 'default', className = '', children, ...props }: CardProps) {
  return (
    <div className={`${variants[variant]} p-4 ${className}`} {...props}>
      {children}
    </div>
  );
}
