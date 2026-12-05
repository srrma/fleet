import { useEffect, useRef, useState } from 'react';
import { queryKeys } from '@/lib/query';
import { useQueryClient } from '@tanstack/react-query';

type LiveHandler = (type: string, data: unknown) => void;

const EVENT_TYPES = ['host', 'service', 'check', 'incident', 'alert'] as const;

export function useLive(onEvent?: LiveHandler): boolean {
    const queryClient = useQueryClient();
    const handler = useRef(onEvent);
    handler.current = onEvent;
    const [connected, setConnected] = useState(false);

    useEffect(() => {
        let source: EventSource | null = null;
        let closed = false;
        let retry: number | undefined;

        const connect = () => {
            source = new EventSource('/api/events');
            source.onopen = () => setConnected(true);

            const onEvent = (event: MessageEvent) => {
                try {
                    const payload = JSON.parse(event.data as string) as { hostId?: number };
                    if (event.type === 'host') {
                        void queryClient.invalidateQueries({ queryKey: queryKeys.hosts });
                        void queryClient.invalidateQueries({ queryKey: queryKeys.overview });
                        void queryClient.invalidateQueries({ queryKey: queryKeys.host(payload.hostId ?? 0) });
                    } else if (event.type === 'service') {
                        void queryClient.invalidateQueries({ queryKey: queryKeys.services });
                        void queryClient.invalidateQueries({ queryKey: queryKeys.apps });
                        void queryClient.invalidateQueries({ queryKey: queryKeys.overview });
                    } else if (event.type === 'check') {
                        void queryClient.invalidateQueries({ queryKey: queryKeys.checks });
                        void queryClient.invalidateQueries({ queryKey: queryKeys.overview });
                    } else if (event.type === 'incident') {
                        void queryClient.invalidateQueries({ queryKey: queryKeys.incidents() });
                        void queryClient.invalidateQueries({ queryKey: queryKeys.overview });
                    } else if (event.type === 'alert') {
                        void queryClient.invalidateQueries({ queryKey: queryKeys.alertEvents });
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
                if (closed) return;
                setConnected(false);
                source?.close();
                retry = window.setTimeout(connect, 4000);
            });
        };

        connect();
        return () => {
            closed = true;
            if (retry) window.clearTimeout(retry);
            source?.close();
        };
    }, [queryClient]);

    return connected;
}
