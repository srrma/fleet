import { useEffect, useRef } from 'react';
import { useQueryClient } from '@tanstack/react-query';

type LiveHandler = (type: string, data: unknown) => void;

const EVENT_TYPES = ['host', 'service', 'check', 'incident', 'alert'] as const;

export function useLive(onEvent?: LiveHandler): void {
    const queryClient = useQueryClient();
    const handler = useRef(onEvent);
    handler.current = onEvent;

    useEffect(() => {
        let source: EventSource | null = null;
        let closed = false;
        let retry: number | undefined;

        const connect = () => {
            source = new EventSource('/api/events');

            const onEvent = (event: MessageEvent) => {
                try {
                    const payload = JSON.parse(event.data as string) as { hostId?: number };
                    if (event.type === 'host') {
                        void queryClient.invalidateQueries({ queryKey: ['hosts'] });
                        void queryClient.invalidateQueries({ queryKey: ['overview'] });
                        void queryClient.invalidateQueries({ queryKey: ['host', String(payload.hostId ?? '')] });
                    } else if (event.type === 'service') {
                        void queryClient.invalidateQueries({ queryKey: ['services'] });
                        void queryClient.invalidateQueries({ queryKey: ['apps'] });
                        void queryClient.invalidateQueries({ queryKey: ['overview'] });
                    } else if (event.type === 'check') {
                        void queryClient.invalidateQueries({ queryKey: ['checks'] });
                        void queryClient.invalidateQueries({ queryKey: ['overview'] });
                    } else if (event.type === 'incident') {
                        void queryClient.invalidateQueries({ queryKey: ['incidents'] });
                        void queryClient.invalidateQueries({ queryKey: ['overview'] });
                    } else if (event.type === 'alert') {
                        void queryClient.invalidateQueries({ queryKey: ['alert-events'] });
                    }
                    handler.current?.(event.type, payload);
                } catch {
                    /* ignore malformed frame */
                }
            };

            for (const type of EVENT_TYPES) {
                source.addEventListener(type, onEvent);
            }
            source.addEventListener('error', () => {
                source?.close();
                if (!closed) retry = window.setTimeout(connect, 4000);
            });
        };

        connect();
        return () => {
            closed = true;
            if (retry) window.clearTimeout(retry);
            source?.close();
        };
    }, [queryClient]);
}
