import { describe, expect, it } from 'vitest';
import { queryKeys } from './query';

describe('queryKeys', () => {
    it('keeps wire shapes for static keys', () => {
        expect(queryKeys.me).toEqual(['me']);
        expect(queryKeys.overview).toEqual(['overview']);
        expect(queryKeys.alertEvents).toEqual(['alert-events']);
    });

    it('stringifies host ids like the original literals', () => {
        expect(queryKeys.host(7)).toEqual(['host', '7']);
        expect(queryKeys.host(0)).toEqual(['host', '0']);
    });

    it('keeps numeric sample ids and ranges', () => {
        expect(queryKeys.hostSamplesAll(3)).toEqual(['host-samples', 3]);
        expect(queryKeys.hostSamples(3, '24h')).toEqual(['host-samples', 3, '24h']);
        expect(queryKeys.logs(1, 'caddy.service', 2)).toEqual(['logs', 1, 'caddy.service', 2]);
    });

    it('builds incident keys with and without state', () => {
        expect(queryKeys.incidents()).toEqual(['incidents']);
        expect(queryKeys.incidents('open')).toEqual(['incidents', 'open']);
    });
});
