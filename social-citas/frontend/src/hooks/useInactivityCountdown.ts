/**
 * useInactivityCountdown — tick cada segundo para mostrar HH:MM:SS del chat.
 * SPEC §3: "Chat ephemeral por inactividad (8h)".
 */

import { useEffect, useState } from 'react';
import {
  computeInactivity,
  formatRemaining,
  DEFAULT_INACTIVITY_HOURS,
} from '../lib/inactivity';

export function useInactivityCountdown(
  lastActivityAt: Date,
  windowHours: number = DEFAULT_INACTIVITY_HOURS
) {
  const [state, setState] = useState(() =>
    computeInactivity(lastActivityAt, new Date(), windowHours)
  );

  useEffect(() => {
    const interval = setInterval(() => {
      setState(computeInactivity(lastActivityAt, new Date(), windowHours));
    }, 1000);

    return () => clearInterval(interval);
  }, [lastActivityAt, windowHours]);

  return {
    expired: state.expired,
    warningActive: state.warningActive,
    remainingMs: state.remainingMs,
    remaining: formatRemaining(state.remainingMs),
    expiresAt: state.expiresAt,
  };
}
