import { useCallback } from 'react';
import { useQueryClient } from '@tanstack/react-query';

export const queryKeys = {
    me: ['me'],
    overview: ['overview'],
    hosts: ['hosts'],
    host: (id: number) => ['host', String(id)],
    hostSamplesAll: (id: number) => ['host-samples', id],
    hostSamples: (id: number, range: string) => ['host-samples', id, range],
    logs: (hostId: number, unit: string, nonce: number) => ['logs', hostId, unit, nonce],
    services: ['services'],
    servicesPicker: ['services', 'picker'],
    apps: ['apps'],
    checks: ['checks'],
    incidents: (state?: string) => (state ? ['incidents', state] : ['incidents']),
    channels: ['channels'],
    rules: ['rules'],
    alertEvents: ['alert-events'],
    settings: ['settings'],
    audit: ['audit'],
} as const;

export function useRefresh(keys: readonly (readonly unknown[])[]) {
    const queryClient = useQueryClient();
    return useCallback(() => {
        for (const queryKey of keys) {
            void queryClient.invalidateQueries({ queryKey });
        }
    }, [queryClient, keys]);
}
