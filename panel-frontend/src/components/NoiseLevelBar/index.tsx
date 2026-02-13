interface NoiseLevelBarProps {
  level: number;
  className?: string;
  trackClassName?: string;
  fillClassName?: string;
  percentageClassName?: string;
  showPercentage?: boolean;
}

const clampPercent = (value: number): number => {
  if (!Number.isFinite(value)) {
    return 0;
  }
  return Math.max(0, Math.min(100, Math.round(value)));
};

const getDefaultFillClass = (normalizedLevel: number): string => {
  if (normalizedLevel >= 70) {
    return 'bg-red-400';
  }
  if (normalizedLevel >= 40) {
    return 'bg-amber-400';
  }
  return 'bg-emerald-400';
};

export const NoiseLevelBar = ({
  level,
  className = '',
  trackClassName = '',
  fillClassName = '',
  percentageClassName = '',
  showPercentage = true,
}: NoiseLevelBarProps) => {
  const normalizedLevel = clampPercent(level);

  return (
    <div className={`flex h-full min-h-0 flex-col items-center justify-end gap-1 ${className}`.trim()}>
      <div
        className={`relative min-h-[34px] w-1 overflow-hidden border border-gray-700 bg-gray-900 ${trackClassName}`.trim()}
        aria-hidden
      >
        <div
          className={`absolute inset-x-0 bottom-0 transition-[height] duration-75 ${fillClassName || getDefaultFillClass(normalizedLevel)}`.trim()}
          style={{ height: `${normalizedLevel}%` }}
        />
      </div>
      {showPercentage ? (
        <span className={`text-[8px] leading-none font-medium text-gray-300 ${percentageClassName}`.trim()}>
          {normalizedLevel}%
        </span>
      ) : null}
    </div>
  );
};
