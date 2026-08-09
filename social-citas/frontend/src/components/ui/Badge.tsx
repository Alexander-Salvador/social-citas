import { type ReactNode } from 'react';

type BadgeKind = 'trust' | 'verified' | 'online' | 'premium' | 'anon' | 'new';

interface BadgeProps {
  kind: BadgeKind;
  children: ReactNode;
  className?: string;
}

const styles: Record<BadgeKind, string> = {
  trust:    'bg-trust/15 text-trust border-trust/30',
  verified: 'bg-success/15 text-success border-success/30',
  online:   'bg-success/15 text-success border-success/30',
  premium:  'bg-accent/15 text-accent border-accent/30 glow-accent',
  anon:     'bg-mode-anon/15 text-mode-anon border-mode-anon/30',
  new:      'bg-primary/15 text-primary border-primary/30',
};

export function Badge({ kind, children, className = '' }: BadgeProps) {
  return (
    <span className={`inline-flex items-center gap-1 px-2.5 py-1 rounded-sm border text-xs font-semibold uppercase ${styles[kind]} ${className}`}>
      {children}
    </span>
  );
}
