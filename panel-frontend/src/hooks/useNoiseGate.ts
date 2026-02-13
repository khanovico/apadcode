import { useCallback, useRef, useState } from 'react';

export interface NoiseGateOptions {
  warningThreshold?: number;
  clearThreshold?: number;
  warningHoldMs?: number;
  clearHoldMs?: number;
  smoothingFactor?: number;
}

export interface UseNoiseGateResult {
  normalizedLevel: number;
  isNoisy: boolean;
  ingestLevel: (rawLevel: number, nowMs?: number) => void;
  reset: () => void;
}

const clampLevel = (value: number): number => {
  if (!Number.isFinite(value)) {
    return 0;
  }
  return Math.max(0, Math.min(100, value));
};

export const useNoiseGate = (options: NoiseGateOptions = {}): UseNoiseGateResult => {
  const warningThreshold = options.warningThreshold ?? 18;
  const clearThreshold = options.clearThreshold ?? 14;
  const warningHoldMs = options.warningHoldMs ?? 1200;
  const clearHoldMs = options.clearHoldMs ?? 900;
  const smoothingFactor = options.smoothingFactor ?? 0.18;

  const [normalizedLevel, setNormalizedLevel] = useState(0);
  const [isNoisy, setIsNoisy] = useState(false);

  const smoothedLevelRef = useRef(0);
  const noisySinceRef = useRef<number | null>(null);
  const quietSinceRef = useRef<number | null>(null);
  const isNoisyRef = useRef(false);

  const ingestLevel = useCallback(
    (rawLevel: number, nowMs: number = performance.now()) => {
      const clampedLevel = clampLevel(rawLevel);
      const smoothedLevel = smoothedLevelRef.current * (1 - smoothingFactor) + clampedLevel * smoothingFactor;
      smoothedLevelRef.current = smoothedLevel;
      const nextNormalized = Math.round(smoothedLevel);

      setNormalizedLevel((current) => (current === nextNormalized ? current : nextNormalized));

      if (!isNoisyRef.current) {
        if (nextNormalized >= warningThreshold) {
          if (noisySinceRef.current === null) {
            noisySinceRef.current = nowMs;
          }
          if (nowMs - noisySinceRef.current >= warningHoldMs) {
            isNoisyRef.current = true;
            quietSinceRef.current = null;
            setIsNoisy(true);
          }
        } else {
          noisySinceRef.current = null;
        }
        return;
      }

      if (nextNormalized <= clearThreshold) {
        if (quietSinceRef.current === null) {
          quietSinceRef.current = nowMs;
        }
        if (nowMs - quietSinceRef.current >= clearHoldMs) {
          isNoisyRef.current = false;
          noisySinceRef.current = null;
          quietSinceRef.current = null;
          setIsNoisy(false);
        }
      } else {
        quietSinceRef.current = null;
      }
    },
    [clearHoldMs, clearThreshold, smoothingFactor, warningHoldMs, warningThreshold],
  );

  const reset = useCallback(() => {
    smoothedLevelRef.current = 0;
    noisySinceRef.current = null;
    quietSinceRef.current = null;
    isNoisyRef.current = false;
    setNormalizedLevel(0);
    setIsNoisy(false);
  }, []);

  return {
    normalizedLevel,
    isNoisy,
    ingestLevel,
    reset,
  };
};
