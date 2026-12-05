import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ago, bytes, clock, countLabel, msLabel, pct, statusLabel, uptime } from './format';

const NOW = new Date('2026-12-05T12:00:00Z');

beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(NOW);
});

afterEach(() => {
    vi.useRealTimers();
});

const tsAgo = (seconds: number) => Math.floor(NOW.getTime() / 1000) - seconds;

describe('bytes', () => {
    it('formats nullish and zero', () => {
        expect(bytes(null)).toBe('—');
        expect(bytes(undefined)).toBe('—');
        expect(bytes(0)).toBe('0 B');
    });

    it('scales units', () => {
        expect(bytes(512)).toBe('512 B');
        expect(bytes(1024)).toBe('1.0 KB');
        expect(bytes(100 * 1024)).toBe('100 KB');
        expect(bytes(2.5 * 1024 * 1024)).toBe('2.5 MB');
    });
});

describe('pct', () => {
    it('guards zero totals', () => {
        expect(pct(50, 0)).toBe(0);
        expect(pct(0, 0)).toBe(0);
    });

    it('rounds to one decimal', () => {
        expect(pct(1, 4)).toBe(25);
        expect(pct(1, 3)).toBe(33.3);
    });
});

describe('ago', () => {
    it('handles nullish', () => {
        expect(ago(null)).toBe('never');
        expect(ago(undefined)).toBe('never');
    });

    it('buckets boundaries', () => {
        expect(ago(tsAgo(0))).toBe('just now');
        expect(ago(tsAgo(9))).toBe('just now');
        expect(ago(tsAgo(10))).toBe('10s ago');
        expect(ago(tsAgo(59))).toBe('59s ago');
        expect(ago(tsAgo(60))).toBe('1m ago');
        expect(ago(tsAgo(3599))).toBe('59m ago');
        expect(ago(tsAgo(3600))).toBe('1h ago');
        expect(ago(tsAgo(86399))).toBe('23h ago');
        expect(ago(tsAgo(86400))).toBe('1d ago');
    });

    it('clamps future timestamps', () => {
        expect(ago(tsAgo(-60))).toBe('just now');
    });
});

describe('clock', () => {
    it('formats or dashes', () => {
        expect(clock(null)).toBe('—');
        expect(clock(tsAgo(0))).toContain('Dec 5');
    });
});

describe('uptime', () => {
    it('formats durations', () => {
        expect(uptime(null)).toBe('—');
        expect(uptime(0)).toBe('—');
        expect(uptime(90)).toBe('1m');
        expect(uptime(3661)).toBe('1h 1m');
        expect(uptime(2 * 86400 + 3600)).toBe('2d 1h');
    });
});

describe('statusLabel', () => {
    it('capitalizes known states', () => {
        expect(statusLabel('running')).toBe('Running');
        expect(statusLabel('up')).toBe('Up');
        expect(statusLabel('failed')).toBe('Failed');
        expect(statusLabel('partial')).toBe('Partial');
    });

    it('capitalizes unknown states', () => {
        expect(statusLabel('flapping')).toBe('Flapping');
    });
});

describe('countLabel', () => {
    it('pluralizes', () => {
        expect(countLabel(1, 'host')).toBe('1 host');
        expect(countLabel(0, 'host')).toBe('0 hosts');
        expect(countLabel(3, 'host')).toBe('3 hosts');
        expect(countLabel(1, 'entry', 'entries')).toBe('1 entry');
        expect(countLabel(2, 'entry', 'entries')).toBe('2 entries');
    });
});

describe('msLabel', () => {
    it('formats and guards', () => {
        expect(msLabel(null)).toBe('—');
        expect(msLabel(undefined)).toBe('—');
        expect(msLabel(42.4)).toBe('42 ms');
        expect(msLabel(0)).toBe('0 ms');
    });
});
