import { useCallback, useEffect, useRef, useState } from 'react';

export interface DropdownOption {
  label: string;
  value: string;
  metaLabel?: string;
  metaClassName?: string;
  active?: boolean;
  inactiveReason?: string;
  inactive_reason?: string;
  disabled?: boolean;
}

interface DropdownProps {
  value: string;
  options: DropdownOption[];
  onChange: (value: string) => void;
  placeholder?: string;
  className?: string;
  disabled?: boolean;
  closeOnSelect?: boolean;
}

export const Dropdown = ({
  value,
  options,
  onChange,
  placeholder = 'Select…',
  className = '',
  disabled = false,
  closeOnSelect = false,
}: DropdownProps) => {
  const [open, setOpen] = useState(false);
  const [placement, setPlacement] = useState<'down' | 'up'>('down');
  const [menuMaxHeight, setMenuMaxHeight] = useState(320);
  const ref = useRef<HTMLDivElement | null>(null);
  const menuRef = useRef<HTMLDivElement | null>(null);
  const current = options.find((option) => option.value === value);
  const isDisabled = disabled || options.length === 0;

  const updateMenuPlacement = useCallback(() => {
    if (!ref.current) return;

    const triggerRect = ref.current.getBoundingClientRect();
    const viewportPadding = 8;
    const availableBelow = window.innerHeight - triggerRect.bottom - viewportPadding;
    const availableAbove = triggerRect.top - viewportPadding;
    const fallbackMenuHeight = Math.min(options.length * 42 + 24, 320);
    const menuHeight = menuRef.current?.offsetHeight || fallbackMenuHeight;
    const shouldOpenUp = availableBelow < menuHeight && availableAbove > availableBelow;
    const availableSpace = shouldOpenUp ? availableAbove : availableBelow;

    setPlacement(shouldOpenUp ? 'up' : 'down');
    setMenuMaxHeight(Math.max(120, Math.floor(availableSpace)));
  }, [options.length]);

  useEffect(() => {
    if (!open) return;

    const onClick = (event: MouseEvent | PointerEvent | TouchEvent) => {
      if (ref.current && event.target instanceof Node && ref.current.contains(event.target)) return;
      setOpen(false);
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setOpen(false);
    };

    document.addEventListener('pointerdown', onClick, true);
    document.addEventListener('touchstart', onClick, true);
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('pointerdown', onClick, true);
      document.removeEventListener('touchstart', onClick, true);
      document.removeEventListener('keydown', onKeyDown);
    };
  }, [open]);

  useEffect(() => {
    if (isDisabled && open) setOpen(false);
  }, [isDisabled, open]);

  useEffect(() => {
    if (!open) return;

    const frame = requestAnimationFrame(updateMenuPlacement);
    const onViewportChange = () => updateMenuPlacement();

    window.addEventListener('resize', onViewportChange);
    window.addEventListener('scroll', onViewportChange, true);
    return () => {
      cancelAnimationFrame(frame);
      window.removeEventListener('resize', onViewportChange);
      window.removeEventListener('scroll', onViewportChange, true);
    };
  }, [open, updateMenuPlacement]);

  return (
    <div className={`dropdown ${className}`.trim()} ref={ref}>
      <button
        type="button"
        className="dropdown-trigger"
        disabled={isDisabled}
        onClick={() => {
          if (isDisabled) return;
          setOpen((currentOpen) => !currentOpen);
        }}
      >
        <span className="dropdown-trigger-label">{current ? current.label : placeholder}</span>
        <span className={`chevron ${open ? 'open' : ''}`}>▾</span>
      </button>
      {open ? (
        <div
          ref={menuRef}
          className={`dropdown-menu ${placement === 'up' ? 'open-up' : ''}`.trim()}
          style={{ maxHeight: `${menuMaxHeight}px`, overflowY: 'auto' }}
        >
          {options.map((option) => {
            const isOptionActive = option.active !== false && !option.disabled;
            const inactiveReason = option.inactiveReason || option.inactive_reason;

            return (
              <button
                key={option.value}
                type="button"
                className={`dropdown-item ${option.value === value ? 'active' : ''} ${isOptionActive ? '' : 'inactive'}`.trim()}
                aria-disabled={!isOptionActive}
                title={!isOptionActive && inactiveReason ? inactiveReason : undefined}
                onClick={(event) => {
                  event.preventDefault();
                  event.stopPropagation();
                  if (!isOptionActive) return;
                  onChange(option.value);
                  if (closeOnSelect) setOpen(false);
                }}
              >
                <span className="dropdown-item-content">
                  <span className="dropdown-item-label">{option.label}</span>
                  {isOptionActive ? (
                    option.metaLabel ? (
                      <span className={option.metaClassName ? `${option.metaClassName} dropdown-item-meta` : 'dropdown-item-meta'}>
                        {option.metaLabel}
                      </span>
                    ) : null
                  ) : inactiveReason ? (
                    <span className="dropdown-item-reason">{inactiveReason}</span>
                  ) : null}
                </span>
              </button>
            );
          })}
        </div>
      ) : null}
    </div>
  );
};
