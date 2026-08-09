import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { renderHook, act } from '@testing-library/react';
import { useInactivityCountdown } from './useInactivityCountdown';

describe('useInactivityCountdown', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('shows remaining time in HH:MM:SS', () => {
    const lastActivity = new Date('2026-07-27T10:00:00Z');
    vi.setSystemTime(new Date('2026-07-27T11:00:00Z')); // 1h after

    const { result } = renderHook(() => useInactivityCountdown(lastActivity));
    expect(result.current.expired).toBe(false);
    expect(result.current.remaining).toBe('07:00:00');
  });

  it('marks expired when past window', () => {
    const lastActivity = new Date('2026-07-27T00:00:00Z');
    vi.setSystemTime(new Date('2026-07-27T09:00:00Z')); // 9h after

    const { result } = renderHook(() => useInactivityCountdown(lastActivity));
    expect(result.current.expired).toBe(true);
    expect(result.current.remaining).toBe('00:00:00');
  });

  it('activates warning when 1h before expiry', () => {
    const lastActivity = new Date('2026-07-27T00:00:00Z');
    vi.setSystemTime(new Date('2026-07-27T07:30:00Z')); // 7.5h after (30min to expiry)

    const { result } = renderHook(() => useInactivityCountdown(lastActivity));
    expect(result.current.expired).toBe(false);
    expect(result.current.warningActive).toBe(true);
  });

  it('updates each second', () => {
    const lastActivity = new Date('2026-07-27T00:00:00Z');
    vi.setSystemTime(new Date('2026-07-27T07:59:59Z'));

    const { result } = renderHook(() => useInactivityCountdown(lastActivity));
    expect(result.current.remaining).toBe('00:00:01');

    act(() => {
      vi.advanceTimersByTime(1000);
    });
    // After 1 sec of real time, 1 more sec has elapsed
    expect(result.current.remaining).toBe('00:00:00');
    expect(result.current.expired).toBe(true);
  });
});
