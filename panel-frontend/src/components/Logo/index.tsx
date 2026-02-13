interface LogoProps {
  className?: string;
  size?: 'sm' | 'md' | 'lg';
}

const sizeClassByKey: Record<NonNullable<LogoProps['size']>, string> = {
  sm: 'text-[15px]',
  md: 'text-lg',
  lg: 'text-2xl',
};

export const Logo = ({ className = '', size = 'md' }: LogoProps) => {
  return (
    <span
      className={`inline-flex items-center leading-none font-semibold tracking-tight select-none ${sizeClassByKey[size]} ${className}`.trim()}
      aria-label="APADCode"
    >
      <span className="text-gray-100">APAD</span>
      <span className="ml-[0.5px] bg-gradient-to-r from-sky-300 via-cyan-300 to-blue-300 bg-clip-text text-transparent">
        Code
      </span>
    </span>
  );
};
