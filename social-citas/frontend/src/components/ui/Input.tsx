import { type InputHTMLAttributes, forwardRef, useState, useId, type ReactNode } from 'react';

interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  error?: string;
  helpText?: string;
  icon?: ReactNode;
}

const base = 'w-full h-12 px-4 rounded-md bg-bg-surface text-text-primary ' +
             'border border-bg-divider font-sans text-base transition-all ' +
             'placeholder:text-text-muted focus:outline-none focus:border-primary ' +
             'focus:shadow-[0_0_0_3px_var(--color-primary-glow)]';

export const Input = forwardRef<HTMLInputElement, InputProps>(
  ({ label, error, helpText, icon, className = '', id: providedId, ...props }, ref) => {
    const autoId = useId();
    const id = providedId ?? autoId;
    const helpId = helpText ? `${id}-help` : undefined;
    const errorId = error ? `${id}-error` : undefined;

    const [focused, setFocused] = useState(false);
    const state = error ? 'border-danger' : focused ? 'border-primary' : 'border-bg-divider';

    return (
      <div className="flex flex-col gap-1.5">
        {label && (
          <label
            htmlFor={id}
            className="text-xs text-text-secondary uppercase tracking-wider font-medium"
          >
            {label}
          </label>
        )}
        <div className="relative">
          {icon && (
            <span className="absolute left-4 top-1/2 -translate-y-1/2 text-text-muted" aria-hidden="true">
              {icon}
            </span>
          )}
          <input
            ref={ref}
            id={id}
            onFocus={(e) => { setFocused(true); props.onFocus?.(e); }}
            onBlur={(e)  => { setFocused(false); props.onBlur?.(e); }}
            aria-invalid={error ? 'true' : undefined}
            aria-describedby={[helpId, errorId].filter(Boolean).join(' ') || undefined}
            className={`${base} ${state} ${icon ? 'pl-11' : ''} ${className}`}
            {...props}
          />
        </div>
        {helpText && !error && (
          <span id={helpId} className="text-xs text-text-muted">
            {helpText}
          </span>
        )}
        {error && (
          <span id={errorId} role="alert" className="text-xs text-danger">
            {error}
          </span>
        )}
      </div>
    );
  }
);
Input.displayName = 'Input';
