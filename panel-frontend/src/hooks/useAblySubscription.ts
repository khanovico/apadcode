import { useEffect, useRef } from 'react';
import { subscribeToChannel, type SubscriptionHandle, type SubscriptionOptions } from '../utils/ably';

export const useAblySubscription = (options: SubscriptionOptions) => {
  const subscriptionRef = useRef<SubscriptionHandle | null>(null);
  const { channelName, onMessage, onError } = options;

  useEffect(() => {
    subscriptionRef.current = subscribeToChannel({
      channelName,
      onMessage,
      onError,
    });

    return () => {
      if (subscriptionRef.current) {
        subscriptionRef.current.unsubscribe();
        subscriptionRef.current = null;
      }
    };
  }, [channelName, onMessage, onError]);

  return subscriptionRef.current;
};

