import { Dropdown, NoiseLevelBar, type DropdownOption } from '../../components';
import type { PermissionStatus as MediaPermissionState } from '../../hooks/useMediaPermissions';
import type { MediaDeviceOption } from './use-prejoin-media';

interface DeviceAccessCardProps {
  title: string;
  type: 'microphone' | 'speaker';
  status: MediaPermissionState;
  options: MediaDeviceOption[];
  microphoneLevel?: number;
  selectedId: string;
  emptyLabel: string;
  onChange: (id: string) => void;
  onRequestAccess: () => Promise<void>;
}

const getStatusLabel = (status: MediaPermissionState): string => {
  switch (status) {
    case 'granted':
      return 'Allowed';
    case 'denied':
      return 'Blocked';
    case 'checking':
      return 'Checking...';
    default:
      return 'Needs permission';
  }
};

const getStatusTone = (status: MediaPermissionState): string => {
  switch (status) {
    case 'granted':
      return 'text-emerald-300';
    case 'denied':
      return 'text-red-300';
    case 'checking':
      return 'text-amber-300';
    default:
      return 'text-amber-300';
  }
};

const MicIcon = () => (
  <svg className="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor">
    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.8} d="M12 2a3 3 0 013 3v6a3 3 0 01-6 0V5a3 3 0 013-3zm-7 9a7 7 0 0014 0m-7 7v4m-4 0h8" />
  </svg>
);

const SpeakerIcon = () => (
  <svg className="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor">
    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.8} d="M11 5L6 9H3v6h3l5 4V5zm5.5 3.5a5 5 0 010 7m2-9.5a9 9 0 010 12" />
  </svg>
);

export const DeviceAccessCard = ({
  title,
  type,
  status,
  options,
  microphoneLevel = 0,
  selectedId,
  emptyLabel,
  onChange,
  onRequestAccess,
}: DeviceAccessCardProps) => {
  const canRequestAccess = status === 'prompt' || status === 'denied';
  const dropdownDisabled = status !== 'granted' || options.length === 0;
  const dropdownOptions: DropdownOption[] = options.map((option) => ({ label: option.label, value: option.id }));

  if (type === 'microphone') {
    return (
      <article className="rounded-xl border border-gray-800 bg-gray-950/80 p-3">
        <div className="grid grid-cols-[minmax(0,1fr)_32px] gap-2">
          <div className="min-w-0">
            <div className="mb-2 flex items-center justify-between gap-2">
              <div className="flex items-center gap-2">
                <span className="inline-flex h-5 w-5 items-center justify-center text-gray-300">
                  <MicIcon />
                </span>
                <h3 className="text-sm font-semibold text-gray-100">{title}</h3>
              </div>
              <div className="flex items-center gap-1.5">
                <span className={`text-xs font-medium ${getStatusTone(status)}`}>{getStatusLabel(status)}</span>
                {canRequestAccess ? (
                  <button
                    type="button"
                    onClick={() => void onRequestAccess()}
                    className="px-2 py-1 text-xs font-medium text-blue-400 transition-colors whitespace-nowrap cursor-pointer hover:text-blue-300"
                  >
                    Allow
                  </button>
                ) : null}
              </div>
            </div>

            <div className="flex items-center gap-2">
              <span className="w-14 text-[11px] uppercase tracking-wide text-gray-400">Source</span>
              <Dropdown
                value={selectedId}
                options={dropdownOptions}
                onChange={onChange}
                disabled={dropdownDisabled}
                placeholder={emptyLabel}
                closeOnSelect
                className="compact-dropdown flex-1"
              />
            </div>
          </div>

          <div className="flex h-full min-h-0 border-l border-gray-800 pl-2">
            <NoiseLevelBar
              level={microphoneLevel}
              className="h-full w-full"
              trackClassName="w-2.5 flex-1"
              percentageClassName="text-[8px]"
            />
          </div>
        </div>
      </article>
    );
  }

  return (
    <article className="rounded-xl border border-gray-800 bg-gray-950/80 p-3">
      <div className="mb-2 flex items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <span className="inline-flex h-5 w-5 items-center justify-center text-gray-300">
            <SpeakerIcon />
          </span>
          <h3 className="text-sm font-semibold text-gray-100">{title}</h3>
        </div>
        <div className="flex items-center gap-1.5">
          <span className={`text-xs font-medium ${getStatusTone(status)}`}>{getStatusLabel(status)}</span>
          {canRequestAccess ? (
            <button
              type="button"
              onClick={() => void onRequestAccess()}
              className="px-2 py-1 text-xs font-medium text-blue-400 transition-colors whitespace-nowrap cursor-pointer hover:text-blue-300"
            >
              Allow
            </button>
          ) : null}
        </div>
      </div>

      <div className="flex items-center gap-2">
        <span className="w-14 text-[11px] uppercase tracking-wide text-gray-400">Source</span>
        <Dropdown
          value={selectedId}
          options={dropdownOptions}
          onChange={onChange}
          disabled={dropdownDisabled}
          placeholder={emptyLabel}
          closeOnSelect
          className="compact-dropdown flex-1"
        />
      </div>
    </article>
  );
};
