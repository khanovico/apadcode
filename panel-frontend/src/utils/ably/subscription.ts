import type { RealtimeChannel, Message, ChannelStateChange } from 'ably';
import { getAblyClient } from './client';

export interface SubscriptionOptions {
  channelName: string;
  onMessage?: (message: Message) => void;
  onError?: (error: Error) => void;
}

export interface SubscriptionHandle {
  channel: RealtimeChannel;
  unsubscribe: () => void;
}

export const subscribeToChannel = (
  options: SubscriptionOptions
): SubscriptionHandle => {
  const { channelName, onMessage, onError } = options;
  const client = getAblyClient();
  const channel = client.channels.get(channelName);

  if (onMessage) {
    channel.subscribe((message) => {
      onMessage(message);
    });
  }

  if (onError) {
    channel.on('failed', (stateChange: ChannelStateChange) => {
      const errorMessage = stateChange.reason?.message || 'Channel subscription failed';
      onError(new Error(errorMessage));
    });
  }

  return {
    channel,
    unsubscribe: () => {
      channel.unsubscribe();
    },
  };
};

export const publishMessage = async (
  channelName: string,
  eventName: string,
  data: unknown
): Promise<void> => {
  const client = getAblyClient();
  const channel = client.channels.get(channelName);
  await channel.publish(eventName, data);
};

