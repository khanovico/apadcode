import type { RefObject } from 'react';
import { Dropdown, type DropdownOption } from '../../components';
import type { MediaPermissions, PermissionStatus as MediaPermissionState } from '../../hooks/useMediaPermissions';
import { DeviceAccessCard } from './device-access-card';
import type { MediaDeviceOption } from './use-prejoin-media';

interface HomeAccessPanelProps {
  videoRef: RefObject<HTMLVideoElement>;
  hasCameraPreview: boolean;
  cameraStatus: MediaPermissionState;
  cameraError: string | null;
  onRequestCamera: () => Promise<void>;
  permissions: MediaPermissions;
  onRequestPermissions: () => Promise<void>;
  cameras: MediaDeviceOption[];
  microphones: MediaDeviceOption[];
  speakers: MediaDeviceOption[];
  microphoneLevel: number;
  selectedCameraId: string;
  selectedMicrophoneId: string;
  selectedSpeakerId: string;
  onCameraChange: (cameraId: string) => Promise<void>;
  onMicrophoneChange: (microphoneId: string) => void;
  onSpeakerChange: (speakerId: string) => void;
}

const getCameraStatusLabel = (status: MediaPermissionState): string => {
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

export const HomeAccessPanel = ({
  videoRef,
  hasCameraPreview,
  cameraStatus,
  cameraError,
  onRequestCamera,
  permissions,
  onRequestPermissions,
  cameras,
  microphones,
  speakers,
  microphoneLevel,
  selectedCameraId,
  selectedMicrophoneId,
  selectedSpeakerId,
  onCameraChange,
  onMicrophoneChange,
  onSpeakerChange,
}: HomeAccessPanelProps) => {
  const cameraSourceDisabled = cameraStatus !== 'granted' || cameras.length === 0;
  const cameraOptions: DropdownOption[] = cameras.map((camera) => ({ label: camera.label, value: camera.id }));

  return (
    <section className="h-full min-h-0 rounded-2xl border border-gray-800 bg-gray-900/80 p-4 shadow-xl sm:p-5">
      <div className="flex h-full min-h-0 flex-col gap-4">
        <div className="flex min-h-0 flex-1 flex-col gap-2">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h2 className="text-sm font-semibold uppercase tracking-[0.18em] text-gray-300">Pre-join setup</h2>
            <div className="flex items-center gap-2">
              <Dropdown
                value={selectedCameraId}
                options={cameraOptions}
                onChange={(cameraId) => void onCameraChange(cameraId)}
                disabled={cameraSourceDisabled}
                placeholder="No camera found"
                closeOnSelect
                className="compact-dropdown w-56 min-w-[13rem]"
              />
              <button
                type="button"
                onClick={() => void onRequestCamera()}
                className="shrink-0 whitespace-nowrap rounded-md border border-gray-600 px-3 py-1.5 text-xs font-medium text-gray-100 transition-colors hover:border-gray-500 hover:bg-gray-800"
              >
                Enable camera
              </button>
            </div>
          </div>

          <div className="relative min-h-[180px] flex-1 overflow-hidden rounded-xl border border-gray-800 bg-black">
            <video ref={videoRef} muted playsInline autoPlay className={`h-full w-full object-cover ${hasCameraPreview ? 'block' : 'hidden'}`} />
            {!hasCameraPreview && (
              <div className="absolute inset-0 flex flex-col items-center justify-center gap-2 px-4 text-center">
                <div className="flex h-14 w-14 items-center justify-center rounded-full bg-gray-800 text-gray-300">
                  <svg className="h-7 w-7" viewBox="0 0 24 24" fill="none" stroke="currentColor">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.8} d="M15 10l4.553-2.276A1 1 0 0121 8.618v6.764a1 1 0 01-1.447.894L15 14m-9 4h8a2 2 0 002-2V8a2 2 0 00-2-2H6a2 2 0 00-2 2v8a2 2 0 002 2z" />
                  </svg>
                </div>
                <p className="text-sm font-medium text-gray-200">Camera preview is off</p>
                <p className="text-xs text-gray-400">Turn on camera to verify framing before joining.</p>
              </div>
            )}
          </div>

          <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-gray-400">
            <span>
              Camera: <span className="font-medium text-gray-200">{getCameraStatusLabel(cameraStatus)}</span>
            </span>
            {cameraError ? <span className="text-red-400">{cameraError}</span> : null}
          </p>
        </div>

        <div className="grid gap-3 sm:grid-cols-2">
          <DeviceAccessCard
            title="Microphone"
            type="microphone"
            status={permissions.microphone}
            options={microphones}
            microphoneLevel={microphoneLevel}
            selectedId={selectedMicrophoneId}
            onChange={onMicrophoneChange}
            emptyLabel="No microphone found"
            onRequestAccess={onRequestPermissions}
          />
          <DeviceAccessCard
            title="Speaker"
            type="speaker"
            status={permissions.speaker}
            options={speakers}
            selectedId={selectedSpeakerId}
            onChange={onSpeakerChange}
            emptyLabel="No speaker found"
            onRequestAccess={onRequestPermissions}
          />
        </div>
      </div>
    </section>
  );
};
