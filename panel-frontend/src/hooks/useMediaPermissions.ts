import { useState, useEffect, useCallback } from 'react';

export type PermissionStatus = 'granted' | 'denied' | 'prompt' | 'checking';

export interface MediaPermissions {
  microphone: PermissionStatus;
  speaker: PermissionStatus;
}

export const useMediaPermissions = () => {
  const [permissions, setPermissions] = useState<MediaPermissions>({
    microphone: 'checking',
    speaker: 'checking',
  });

  const checkMicrophonePermission = useCallback(async (): Promise<PermissionStatus> => {
    try {
      if (!navigator.permissions) {
        return 'prompt';
      }

      const result = await navigator.permissions.query({ name: 'microphone' as PermissionName });
      return result.state as PermissionStatus;
    } catch (err) {
      return 'prompt';
    }
  }, []);

  const checkSpeakerPermission = useCallback(async (): Promise<PermissionStatus> => {
    try {
      if (typeof AudioContext !== 'undefined' || typeof (window as any).webkitAudioContext !== 'undefined') {
        return 'granted';
      }
      return 'granted';
    } catch (err) {
      return 'granted';
    }
  }, []);

  const requestMicrophonePermission = useCallback(async (): Promise<PermissionStatus> => {
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      stream.getTracks().forEach(track => track.stop());
      return 'granted';
    } catch (err) {
      if (err instanceof Error && err.name === 'NotAllowedError') {
        return 'denied';
      }
      return 'denied';
    }
  }, []);

  const checkPermissions = useCallback(async () => {
    const [micStatus, speakerStatus] = await Promise.all([
      checkMicrophonePermission(),
      checkSpeakerPermission(),
    ]);

    setPermissions({
      microphone: micStatus,
      speaker: speakerStatus,
    });
  }, [checkMicrophonePermission, checkSpeakerPermission]);

  const requestPermissions = useCallback(async (): Promise<MediaPermissions> => {
    const micStatus = await requestMicrophonePermission();
    const speakerStatus = await checkSpeakerPermission();

    const nextPermissions: MediaPermissions = {
      microphone: micStatus,
      speaker: speakerStatus,
    };

    setPermissions(nextPermissions);
    return nextPermissions;
  }, [requestMicrophonePermission, checkSpeakerPermission]);

  useEffect(() => {
    checkPermissions();

    let cleanupFn: (() => void) | null = null;

    const setupPermissionListeners = async () => {
      try {
        if (navigator.permissions) {
          const micPermission = await navigator.permissions.query({ name: 'microphone' as PermissionName });

          const handleMicChange = () => {
            checkPermissions();
          };

          micPermission.addEventListener('change', handleMicChange);

          cleanupFn = () => {
            micPermission.removeEventListener('change', handleMicChange);
          };
        }
      } catch (err) {
        // Permission API not supported or failed
      }
    };

    setupPermissionListeners();

    return () => {
      if (cleanupFn) {
        cleanupFn();
      }
    };
  }, [checkPermissions]);

  const allGranted = permissions.microphone === 'granted' && permissions.speaker === 'granted';

  return {
    permissions,
    allGranted,
    checkPermissions,
    requestPermissions,
  };
};
