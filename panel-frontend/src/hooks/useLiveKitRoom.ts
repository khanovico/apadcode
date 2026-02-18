import { useState, useEffect, useCallback, useRef } from 'react';
import { Room, ConnectionState, RoomEvent, RemoteParticipant, RemoteAudioTrack, RemoteTrack, Track, LocalAudioTrack, createLocalAudioTrack } from 'livekit-client';
import { livekitClient, type LiveKitConnectionConfig } from '../utils/livekit';
import { publishMessage } from '../utils/ably';

export type RoomConnectionStatus = 'disconnected' | 'connecting' | 'connected' | 'error';

export type AgentState = 'initializing' | 'idle' | 'listening' | 'thinking' | 'speaking' | 'left_room';

type AllowStartCodingEvent = { type: 'allow_candidate_start_coding'; payload: { allowed: boolean } };
type FinishInterviewEvent = { type: 'finish_interview'; payload: { requested: boolean } };
type AgentDataEvent = AgentStateEvent | AllowStartCodingEvent | FinishInterviewEvent;

interface AgentStateEventPayload {
  state: AgentState;
}

interface AgentStateEvent {
  type: 'agent_state';
  payload: AgentStateEventPayload;
}

export interface UseLiveKitRoomReturn {
  room: Room | null;
  status: RoomConnectionStatus;
  error: string | null;
  agentState: AgentState | null;
  runEnabled: boolean;
  connect: (config: LiveKitConnectionConfig, metadata?: RoomCreationMetadata) => Promise<void>;
  disconnect: () => Promise<void>;
}

export interface RoomCreationMetadata {
  roomId: string;
  problemId?: string;
  problemTitle?: string;
  language?: string;
  url: string;
}

export const useLiveKitRoom = (): UseLiveKitRoomReturn => {
  const [room, setRoom] = useState<Room | null>(null);
  const [status, setStatus] = useState<RoomConnectionStatus>('disconnected');
  const [error, setError] = useState<string | null>(null);
  const [agentState, setAgentState] = useState<AgentState | null>(null);
  const [runEnabled, setRunEnabled] = useState(false);
  const isConnectingRef = useRef(false);
  const eventHandlersRef = useRef<{ room: Room; handlers: Array<() => void> } | null>(null);
  const audioElementsRef = useRef<Map<string, HTMLAudioElement>>(new Map());
  const localAudioTrackRef = useRef<LocalAudioTrack | null>(null);
  const audioContextRef = useRef<AudioContext | null>(null);

  const attachAudioTrack = useCallback((track: RemoteAudioTrack, participant: RemoteParticipant) => {
    const elementId = `audio-${participant.identity}`;
    let audioElement = audioElementsRef.current.get(elementId);
    
    if (!audioElement) {
      audioElement = document.createElement('audio');
      audioElement.id = elementId;
      audioElement.autoplay = true;
      audioElement.setAttribute('playsinline', 'true');
      document.body.appendChild(audioElement);
      audioElementsRef.current.set(elementId, audioElement);
    }

    track.attach(audioElement);
    
    audioElement.play().catch((err) => {
      console.warn('Failed to autoplay audio, user interaction may be required:', err);
    });
  }, []);

  const handleParticipantConnected = useCallback((participant: RemoteParticipant) => {
    const handleTrackSubscribed = (track: RemoteTrack) => {
      if (track.kind === Track.Kind.Audio) {
        attachAudioTrack(track as RemoteAudioTrack, participant);
      }
    };

    const handleTrackUnsubscribed = (track: RemoteTrack) => {
      if (track.kind === Track.Kind.Audio) {
        track.detach();
      }
    };

    participant.audioTrackPublications.forEach((publication) => {
      if (publication.track) {
        handleTrackSubscribed(publication.track);
      }
    });

    participant.on('trackSubscribed', handleTrackSubscribed);
    participant.on('trackUnsubscribed', handleTrackUnsubscribed);
  }, [attachAudioTrack]);

  const handleParticipantDisconnected = useCallback((participant: RemoteParticipant) => {
    const elementId = `audio-${participant.identity}`;
    const audioElement = audioElementsRef.current.get(elementId);
    if (audioElement) {
      audioElement.remove();
      audioElementsRef.current.delete(elementId);
    }
    if (participant.identity.startsWith('agent') || participant.isAgent) {
      setAgentState('left_room');
      setRunEnabled(false);
    }
  }, []);

  const connect = useCallback(async (config: LiveKitConnectionConfig, metadata?: RoomCreationMetadata) => {
    if (isConnectingRef.current) {
      return;
    }

    try {
      isConnectingRef.current = true;
      setStatus('connecting');
      setError(null);
      setRunEnabled(false);
      setAgentState(null);
      
      try {
        if (!audioContextRef.current) {
          audioContextRef.current = new (window.AudioContext || (window as any).webkitAudioContext)();
          await audioContextRef.current.resume();
        }
      } catch (err) {
        console.warn('Failed to initialize audio context:', err);
      }

      try {
        if (!localAudioTrackRef.current) {
          const audioTrack = await createLocalAudioTrack({
            echoCancellation: true,
            noiseSuppression: true,
            autoGainControl: true,
          });
          localAudioTrackRef.current = audioTrack;
        }
      } catch (err) {
        isConnectingRef.current = false;
        const errorMessage = err instanceof Error ? err.message : 'Failed to access microphone';
        setError(`Microphone permission required: ${errorMessage}`);
        setStatus('error');
        return;
      }
      
      const connectedRoom = await livekitClient.connect(config);
      
      if (eventHandlersRef.current) {
        const { handlers } = eventHandlersRef.current;
        handlers.forEach(handler => handler());
        eventHandlersRef.current = null;
      }

      const publishMicrophoneTrack = async (room: Room) => {
        try {
          if (localAudioTrackRef.current) {
            await room.localParticipant.publishTrack(localAudioTrackRef.current);
          }
        } catch (err) {
          console.error('Failed to publish microphone track:', err);
          setError('Failed to enable microphone in room');
        }
      };

      const updateStatus = () => {
        const state = connectedRoom.state;
        if (state === ConnectionState.Connected) {
          setStatus('connected');
          
          publishMicrophoneTrack(connectedRoom).catch((err) => {
            console.error('Microphone track publishing error:', err);
          });
          
          connectedRoom.remoteParticipants.forEach((participant) => {
            handleParticipantConnected(participant);
          });

          connectedRoom.on(RoomEvent.ParticipantConnected, handleParticipantConnected);
          connectedRoom.on(RoomEvent.ParticipantDisconnected, handleParticipantDisconnected);
          
          if (metadata) {
            publishMessage('room-creation', 'room.created', {
              room_id: metadata.roomId,
              problem_id: metadata.problemId,
              problem_title: metadata.problemTitle,
              language: metadata.language,
              url: metadata.url,
              timestamp: new Date().toISOString(),
            }).catch((err) => {
              console.error('Failed to publish room creation event:', err);
            });
          }
        } else if (state === ConnectionState.Disconnected) {
          setStatus('disconnected');
        } else if (state === ConnectionState.Connecting) {
          setStatus('connecting');
        } else {
          setStatus('error');
        }
      };

      const handleDataReceived = (payload: Uint8Array) => {
        try {
          const decoded = new TextDecoder().decode(payload);
          const data = JSON.parse(decoded) as AgentDataEvent;
          if (data.type === 'agent_state') {
            const nextState = data.payload?.state;
            if (!nextState) {
              return;
            }
            setAgentState(nextState);
            return;
          }
          if (data.type === 'allow_candidate_start_coding' && data.payload?.allowed) {
            setRunEnabled(true);
            return;
          }
          if (data.type === 'finish_interview' && data.payload?.requested) {
            setAgentState('left_room');
            setRunEnabled(false);
            return;
          }
        } catch {
          // ignore malformed data
        }
      };

      const handleDisconnected = () => {
        setStatus('disconnected');
        setRoom(null);
        eventHandlersRef.current = null;
        setAgentState((prev) => (prev === 'left_room' ? prev : null));
        setRunEnabled(false);
        audioElementsRef.current.forEach((element) => element.remove());
        audioElementsRef.current.clear();
        if (localAudioTrackRef.current) {
          localAudioTrackRef.current.stop();
          localAudioTrackRef.current = null;
        }
        if (audioContextRef.current && audioContextRef.current.state !== 'closed') {
          audioContextRef.current.close().catch(console.error);
          audioContextRef.current = null;
        }
      };

      connectedRoom.on(RoomEvent.ConnectionStateChanged, updateStatus);
      connectedRoom.on(RoomEvent.Disconnected, handleDisconnected);
      connectedRoom.on(RoomEvent.DataReceived, handleDataReceived);

      const cleanupHandlers = [
        () => connectedRoom.off(RoomEvent.ConnectionStateChanged, updateStatus),
        () => connectedRoom.off(RoomEvent.Disconnected, handleDisconnected),
        () => connectedRoom.off(RoomEvent.ParticipantConnected, handleParticipantConnected),
        () => connectedRoom.off(RoomEvent.ParticipantDisconnected, handleParticipantDisconnected),
        () => connectedRoom.off(RoomEvent.DataReceived, handleDataReceived),
      ];

      eventHandlersRef.current = {
        room: connectedRoom,
        handlers: cleanupHandlers,
      };

      setRoom(connectedRoom);
      updateStatus();
      isConnectingRef.current = false;
    } catch (err) {
      isConnectingRef.current = false;
      const errorMessage = err instanceof Error ? err.message : 'Failed to connect to room';
      setError(errorMessage);
      setStatus('error');
      setRoom(null);
    }
  }, [handleParticipantConnected, handleParticipantDisconnected]);

  const disconnect = useCallback(async () => {
    try {
      if (eventHandlersRef.current) {
        const { handlers } = eventHandlersRef.current;
        handlers.forEach(handler => handler());
        eventHandlersRef.current = null;
      }
      audioElementsRef.current.forEach((element) => element.remove());
      audioElementsRef.current.clear();
      if (localAudioTrackRef.current) {
        localAudioTrackRef.current.stop();
        localAudioTrackRef.current = null;
      }
      if (audioContextRef.current && audioContextRef.current.state !== 'closed') {
        audioContextRef.current.close().catch(console.error);
        audioContextRef.current = null;
      }
      await livekitClient.disconnect();
      setRoom(null);
      setStatus('disconnected');
      setError(null);
      setRunEnabled(false);
      isConnectingRef.current = false;
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Failed to disconnect from room';
      setError(errorMessage);
    }
  }, []);

  useEffect(() => {
    return () => {
      if (eventHandlersRef.current) {
        const { handlers } = eventHandlersRef.current;
        handlers.forEach(handler => handler());
      }
      audioElementsRef.current.forEach((element) => element.remove());
      audioElementsRef.current.clear();
      if (localAudioTrackRef.current) {
        localAudioTrackRef.current.stop();
        localAudioTrackRef.current = null;
      }
      if (audioContextRef.current && audioContextRef.current.state !== 'closed') {
        audioContextRef.current.close().catch(console.error);
        audioContextRef.current = null;
      }
      livekitClient.disconnect().catch(console.error);
    };
  }, []);

  return {
    room,
    status,
    error,
    agentState,
    runEnabled,
    connect,
    disconnect,
  };
};
