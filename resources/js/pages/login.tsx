import { useState } from 'react';
import { Loader2 } from 'lucide-react';
import { api, ApiError } from '@/lib/api';
import { Button, Field, Input } from '@/components/ui';

export function Login({ setupRequired, onDone }: { setupRequired: boolean; onDone: () => void }) {
    const [username, setUsername] = useState(setupRequired ? 'operator' : '');
    const [password, setPassword] = useState('');
    const [confirm, setConfirm] = useState('');
    const [error, setError] = useState<string | null>(null);
    const [busy, setBusy] = useState(false);

    const submit = async (event: React.FormEvent) => {
        event.preventDefault();
        setError(null);
        if (setupRequired && password !== confirm) {
            setError('Passwords do not match.');
            return;
        }
        setBusy(true);
        try {
            await api.post(setupRequired ? '/api/auth/setup' : '/api/auth/login', { username, password });
            onDone();
        } catch (err) {
            setError(err instanceof ApiError ? err.message : 'Could not sign in.');
        } finally {
            setBusy(false);
        }
    };

    return (
        <div className="grid min-h-dvh place-items-center bg-background px-5 py-10">
            <div className="w-full max-w-[340px]">
                <div className="mb-6 flex items-center gap-2.5">
                    <div className="grid size-7 place-items-center rounded-lg border border-border bg-card">
                        <span className="size-2 rounded-sm bg-accent" />
                    </div>
                    <span className="text-[13px] font-semibold tracking-[-0.01em]">Fleet</span>
                </div>

                <div className="rounded-xl border border-border bg-card p-5">
                    <h1 className="text-[17px] font-semibold tracking-[-0.02em]">
                        {setupRequired ? 'Create account' : 'Sign in'}
                    </h1>
                    {setupRequired ? (
                        <p className="mt-1 text-[12px] text-muted-foreground">
                            This first account owns the whole fleet.
                        </p>
                    ) : null}

                    <form onSubmit={submit} className="mt-4 space-y-3.5">
                        <Field label="Username">
                            <Input
                                value={username}
                                onChange={(e) => setUsername(e.target.value)}
                                autoComplete="username"
                                autoFocus
                                required
                            />
                        </Field>
                        <Field label="Password">
                            <Input
                                type="password"
                                value={password}
                                onChange={(e) => setPassword(e.target.value)}
                                autoComplete={setupRequired ? 'new-password' : 'current-password'}
                                required
                                minLength={8}
                            />
                        </Field>
                        {setupRequired ? (
                            <Field label="Confirm password">
                                <Input
                                    type="password"
                                    value={confirm}
                                    onChange={(e) => setConfirm(e.target.value)}
                                    autoComplete="new-password"
                                    required
                                    minLength={8}
                                />
                            </Field>
                        ) : null}

                        {error ? (
                            <p
                                role="alert"
                                className="rounded-lg border border-danger/20 bg-danger-soft px-3 py-2 text-[11.5px] text-danger-fg"
                            >
                                {error}
                            </p>
                        ) : null}

                        <Button type="submit" variant="primary" className="w-full" disabled={busy}>
                            {busy ? <Loader2 className="size-4 animate-spin" /> : null}
                            {setupRequired ? 'Create account' : 'Sign in'}
                        </Button>
                    </form>
                </div>

                <p className="mt-4 text-center text-[11px] text-muted-foreground">Fleet 0.1</p>
            </div>
        </div>
    );
}
