import { type ReactNode } from 'react';

type Size = 'xs' | 'sm' | 'md' | 'lg' | 'xl' | '2xl';

interface AvatarProps {
  src?: string;
  alt?: string;
  name?: string;
  size?: Size;
  ring?: 'verified' | 'premium' | 'none';
  badge?: ReactNode;
  group?: string[];
  className?: string;
}

const sizes: Record<Size, string> = {
  xs:   'w-8 h-8',
  sm:   'w-10 h-10',
  md:   'w-12 h-12',
  lg:   'w-16 h-16',
  xl:   'w-24 h-24',
  '2xl': 'w-32 h-32',
};

const ringStyles = {
  verified: 'ring-2 ring-success ring-offset-2 ring-offset-bg-base',
  premium:  'ring-2 ring-accent ring-offset-2 ring-offset-bg-base glow-accent',
  none:     '',
};

function getInitials(name?: string) {
  if (!name) return '?';
  return name.split(' ').slice(0, 2).map(s => s[0]).join('').toUpperCase();
}

export function Avatar({
  src, alt, name, size = 'md', ring = 'none', badge, group, className = ''
}: AvatarProps) {
  if (group && group.length > 0) {
    return (
      <div className={`flex -space-x-2 ${className}`}>
        {group.slice(0, 3).map((s, i) => (
          <img
            key={i}
            src={s}
            alt=""
            className={`${sizes[size]} rounded-full border-2 border-bg-base object-cover`}
          />
        ))}
      </div>
    );
  }

  return (
    <div className="relative inline-flex">
      {src ? (
        <img
          src={src}
          alt={alt ?? (name ? `Foto de perfil de ${name}` : 'Foto de perfil')}
          className={`${sizes[size]} rounded-full object-cover ${ringStyles[ring]} ${className}`}
        />
      ) : (
        <div
          role="img"
          aria-label={name ? `Avatar de ${name}` : 'Avatar de usuario'}
          className={`${sizes[size]} rounded-full bg-bg-elevated flex items-center justify-center text-text-secondary font-semibold ${ringStyles[ring]} ${className}`}
        >
          {getInitials(name)}
        </div>
      )}
      {badge && <span className="absolute -bottom-1 -right-1">{badge}</span>}
    </div>
  );
}
