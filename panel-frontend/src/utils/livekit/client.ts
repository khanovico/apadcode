import { Room, ConnectionState, ConnectionQuality } from 'livekit-client';

export interface LiveKitConnectionConfig {
  url: string;
  token: string;
  roomName: string;
}

export class LiveKitClient {
  private room: Room | null = null;
  private currentRoomName: string | null = null;

  async connect(config: LiveKitConnectionConfig): Promise<Room> {
    if (this.room && this.room.state === ConnectionState.Connected && this.currentRoomName === config.roomName) {
      return this.room;
    }

    if (this.room) {
      try {
        await this.disconnect();
      } catch (err) {
        console.warn('Error disconnecting previous room:', err);
      }
    }

    const room = new Room({
      adaptiveStream: true,
      dynacast: true,
      disconnectOnPageLeave: false,
    });

    try {
      await room.connect(config.url, config.token);
      this.room = room;
      this.currentRoomName = config.roomName;
      return room;
    } catch (error) {
      this.room = null;
      this.currentRoomName = null;
      throw new Error(`Failed to connect to LiveKit room: ${error instanceof Error ? error.message : 'Unknown error'}`);
    }
  }

  async disconnect(): Promise<void> {
    if (this.room) {
      try {
        await this.room.disconnect();
      } catch (err) {
        console.warn('Error during room disconnect:', err);
      } finally {
        this.room = null;
        this.currentRoomName = null;
      }
    }
  }

  getRoom(): Room | null {
    return this.room;
  }

  getConnectionState(): ConnectionState | null {
    return this.room?.state ?? null;
  }

  getConnectionQuality(): ConnectionQuality | null {
    return this.room?.localParticipant?.connectionQuality ?? null;
  }

  isConnected(): boolean {
    return this.room?.state === ConnectionState.Connected;
  }
}

export const livekitClient = new LiveKitClient();
