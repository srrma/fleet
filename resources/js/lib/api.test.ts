import { describe, expect, it } from 'vitest';
import { ApiError, errorMessage, errorText } from './api';

describe('errorMessage', () => {
    it('prefers the legacy error key', () => {
        expect(errorMessage({ error: 'boom' }, 500)).toBe('boom');
    });

    it('uses the first field error over the top-level message', () => {
        const body = { message: 'Validation failed', errors: { name: ['Name is required.', 'Too short'] } };
        expect(errorMessage(body, 422)).toBe('Name is required.');
    });

    it('falls back to message then status text', () => {
        expect(errorMessage({ message: 'Nope' }, 403)).toBe('Nope');
        expect(errorMessage(null, 404)).toBe('request failed (404)');
        expect(errorMessage('oops', 500)).toBe('request failed (500)');
        expect(errorMessage({ error: 42 }, 500)).toBe('request failed (500)');
    });
});

describe('errorText', () => {
    it('uses ApiError messages verbatim', () => {
        expect(errorText(new ApiError('Nope', 403), 'Fallback')).toBe('Nope');
    });

    it('punctuates generic fallbacks', () => {
        expect(errorText(new Error('network down'), 'Could not save')).toBe('Could not save.');
        expect(errorText('string error', 'Already done.')).toBe('Already done.');
        expect(errorText(undefined, 'Missing period')).toBe('Missing period.');
    });
});

describe('ApiError', () => {
    it('carries status and field errors', () => {
        const err = new ApiError('Validation failed', 422, { name: ['Name is required.'] });
        expect(err.status).toBe(422);
        expect(err.errors).toEqual({ name: ['Name is required.'] });
        expect(err).toBeInstanceOf(Error);
    });
});
