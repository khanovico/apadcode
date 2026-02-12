import { useCallback, useEffect, useRef, useState } from 'react';
import type { PermissionStatus as MediaPermissionState } from '../../hooks/useMediaPermissions';

export interface MediaDeviceOption {
  id: string;
  label: string;
}

const supportsMediaDevices = () => {
  return typeof navigator !== 'undefined' && !!navigator.mediaDevices;
};

const toDeviceOptions = (
  devices: MediaDeviceInfo[],
  kind: MediaDeviceKind,
  fallbackLabel: string,
): MediaDeviceOption[] => {
  const typedDevices = devices.filter((device) => device.kind === kind);
  return typedDevices.map((device, index) => ({
    id: device.deviceId,
    label: device.label || `${fallbackLabel} ${index + 1}`,
  }));
};

const pickSelectedOptionId = (current: string, options: MediaDeviceOption[]): string => {
  if (!options.length) {
    return '';
  }
  const currentExists = options.some((option) => option.id === current);
  return currentExists ? current : options[0].id;
};

const toCameraErrorMessage = (error: unknown): string => {
  if (!(error instanceof Error)) {
    return 'Unable to access camera';
  }
  if (error.name === 'NotAllowedError') {
    return 'Camera access was blocked. Allow camera permission and retry.';
  }
  if (error.name === 'NotFoundError') {
    return 'No camera device detected.';
  }
  return error.message || 'Unable to access camera';
};

export const usePrejoinMedia = () => {
  const videoRef = useRef<HTMLVideoElement>(null);
  const streamRef = useRef<MediaStream | null>(null);

  const [cameraStatus, setCameraStatus] = useState<MediaPermissionState>('checking');
  const [cameraError, setCameraError] = useState<string | null>(null);
  const [previewStream, setPreviewStream] = useState<MediaStream | null>(null);

  const [microphones, setMicrophones] = useState<MediaDeviceOption[]>([]);
  const [speakers, setSpeakers] = useState<MediaDeviceOption[]>([]);
  const [cameras, setCameras] = useState<MediaDeviceOption[]>([]);

  const [selectedMicrophoneId, setSelectedMicrophoneId] = useState('');
  const [selectedSpeakerId, setSelectedSpeakerId] = useState('');
  const [selectedCameraId, setSelectedCameraId] = useState('');

  const replacePreviewStream = useCallback((nextStream: MediaStream | null) => {
    if (streamRef.current && streamRef.current !== nextStream) {
      streamRef.current.getTracks().forEach((track) => track.stop());
    }
    streamRef.current = nextStream;
    setPreviewStream(nextStream);
  }, []);

  const refreshDevices = useCallback(async () => {
    if (!supportsMediaDevices()) {
      setMicrophones([]);
      setSpeakers([]);
      setCameras([]);
      return;
    }

    try {
      const devices = await navigator.mediaDevices.enumerateDevices();
      const nextMicrophones = toDeviceOptions(devices, 'audioinput', 'Microphone');
      const nextSpeakers = toDeviceOptions(devices, 'audiooutput', 'Speaker');
      const nextCameras = toDeviceOptions(devices, 'videoinput', 'Camera');

      setMicrophones(nextMicrophones);
      setSpeakers(nextSpeakers);
      setCameras(nextCameras);
      setSelectedMicrophoneId((current) => pickSelectedOptionId(current, nextMicrophones));
      setSelectedSpeakerId((current) => pickSelectedOptionId(current, nextSpeakers));
      setSelectedCameraId((current) => pickSelectedOptionId(current, nextCameras));
    } catch (error) {
      setCameraError('Unable to read media devices in this browser.');
    }
  }, []);

  const requestCameraAccess = useCallback(async (cameraId?: string) => {
    if (!supportsMediaDevices()) {
      setCameraStatus('denied');
      setCameraError('Media device APIs are not available in this browser.');
      return;
    }

    try {
      const targetCameraId = cameraId || selectedCameraId;
      const constraints: MediaStreamConstraints = {
        audio: false,
        video: targetCameraId ? { deviceId: { exact: targetCameraId } } : true,
      };

      const nextStream = await navigator.mediaDevices.getUserMedia(constraints);
      replacePreviewStream(nextStream);
      setCameraStatus('granted');
      setCameraError(null);

      const activeCameraId = nextStream.getVideoTracks()[0]?.getSettings().deviceId;
      if (activeCameraId) {
        setSelectedCameraId(activeCameraId);
      }

      await refreshDevices();
    } catch (error) {
      setCameraStatus(error instanceof Error && error.name === 'NotAllowedError' ? 'denied' : 'prompt');
      setCameraError(toCameraErrorMessage(error));
    }
  }, [refreshDevices, replacePreviewStream, selectedCameraId]);

  const selectCamera = useCallback(async (cameraId: string) => {
    setSelectedCameraId(cameraId);
    if (cameraStatus === 'granted') {
      await requestCameraAccess(cameraId);
    }
  }, [cameraStatus, requestCameraAccess]);

  useEffect(() => {
    if (!supportsMediaDevices()) {
      setCameraStatus('denied');
      setCameraError('Media device APIs are not available in this browser.');
      return;
    }

    const checkCameraPermission = async () => {
      if (!navigator.permissions) {
        setCameraStatus('prompt');
        return;
      }
      try {
        const permission = await navigator.permissions.query({ name: 'camera' as PermissionName });
        setCameraStatus(permission.state as MediaPermissionState);
      } catch (error) {
        setCameraStatus('prompt');
      }
    };

    void checkCameraPermission();
    void refreshDevices();

    const onDeviceChange = () => {
      void refreshDevices();
    };

    navigator.mediaDevices.addEventListener('devicechange', onDeviceChange);
    return () => {
      navigator.mediaDevices.removeEventListener('devicechange', onDeviceChange);
      if (streamRef.current) {
        streamRef.current.getTracks().forEach((track) => track.stop());
      }
      streamRef.current = null;
    };
  }, [refreshDevices]);

  useEffect(() => {
    const videoElement = videoRef.current;
    if (!videoElement) {
      return;
    }
    videoElement.srcObject = previewStream;
    if (previewStream) {
      void videoElement.play().catch(() => undefined);
    }
  }, [previewStream]);

  const hasCameraPreview = Boolean(previewStream);

  return {
    videoRef,
    cameraStatus,
    cameraError,
    hasCameraPreview,
    microphones,
    speakers,
    cameras,
    selectedMicrophoneId,
    selectedSpeakerId,
    selectedCameraId,
    setSelectedMicrophoneId,
    setSelectedSpeakerId,
    selectCamera,
    requestCameraAccess,
    refreshDevices,
  };
};
