import type { ButtonHTMLAttributes } from 'react';

export type ButtonVariant = 'primary' | 'success' | 'neutral' | 'danger' | 'ghost';
export type ButtonSize = 'xs' | 'sm' | 'md' | 'lg';

interface ButtonProps extends Omit<ButtonHTMLAttributes<HTMLButtonElement>, 'size'> {
  variant?: ButtonVariant;
  size?: ButtonSize;
  iconOnly?: boolean;
}

const sizeClassByKey: Record<ButtonSize, string> = {
  xs: 'h-7 px-2.5 text-[11px] font-medium',
  sm: 'h-8 px-3 text-xs font-medium',
  md: 'h-9 px-4 text-sm font-medium',
  lg: 'h-10 px-4 text-sm font-semibold',
};

const iconSizeClassByKey: Record<ButtonSize, string> = {
  xs: 'h-7 w-7 p-0',
  sm: 'h-8 w-8 p-0',
  md: 'h-9 w-9 p-0',
  lg: 'h-10 w-10 p-0',
};

const variantClassByKey: Record<ButtonVariant, string> = {
  primary:
    'border-blue-500 bg-blue-600 text-white hover:bg-blue-500 disabled:border-gray-700 disabled:bg-gray-700 disabled:text-gray-400',
  success:
    'border-emerald-500 bg-emerald-600 text-white hover:bg-emerald-500 disabled:border-gray-700 disabled:bg-gray-700 disabled:text-gray-400',
  neutral:
    'border-gray-600 bg-gray-800 text-gray-100 hover:bg-gray-700 disabled:border-gray-700 disabled:bg-gray-800 disabled:text-gray-500',
  danger:
    'border-red-500 bg-red-600 text-white hover:bg-red-500 disabled:border-gray-700 disabled:bg-gray-700 disabled:text-gray-400',
  ghost:
    'border-gray-700 bg-transparent text-gray-200 hover:bg-gray-800 disabled:border-gray-700 disabled:text-gray-500',
};

export const Button = ({
  variant = 'neutral',
  size = 'md',
  iconOnly = false,
  className = '',
  type = 'button',
  ...props
}: ButtonProps) => {
  const baseClass =
    'inline-flex items-center justify-center border transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:cursor-not-allowed';
  const sizeClass = iconOnly ? iconSizeClassByKey[size] : sizeClassByKey[size];
  const classes = `${baseClass} ${sizeClass} ${variantClassByKey[variant]} ${className}`.trim();

  return (
    <button
      type={type}
      className={classes}
      {...props}
    />
  );
};
