import Ably from 'ably';

let ablyClient: Ably.Realtime | null = null;

export const getAblyClient = (apiKey?: string): Ably.Realtime => {
  if (!ablyClient) {
    const key = apiKey || import.meta.env.VITE_ABLY_FRONTEND_ACCESS_API_KEY;
    if (!key) {
      throw new Error('Ably API key is required. Set VITE_ABLY_FRONTEND_ACCESS_API_KEY or pass apiKey parameter.');
    }
    ablyClient = new Ably.Realtime({ key });
  }
  return ablyClient;
};

export const disconnectAbly = (): void => {
  if (ablyClient) {
    ablyClient.close();
    ablyClient = null;
  }
};

