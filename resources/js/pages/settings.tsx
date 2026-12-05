import { useEffect, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { QueryError } from '@/components/query-error';
import { queryKeys } from '@/lib/query';
import { KeyRound, Loader2, LogOut, Settings2, ShieldCheck } from 'lucide-react';
import { toast } from 'sonner';
import { api, errorText } from '@/lib/api';
import { PageHeader } from '@/components/layout';
import { Button, Card, CardHeader, Field, Input } from '@/components/ui';
import { useTheme } from '@/components/theme';

type SettingsData = {
    version: string;
    ssh_key: string;
    sample_ms: number;
    retention_days: number;
    sse_clients: number;
    host_count: number;
    check_count: number;
};

export function SettingsPage() {
    const queryClient = useQueryClient();
    const { theme, toggle } = useTheme();
    const [current, setCurrent] = useState('');
    const [next, setNext] = useState('');
    const [confirm, setConfirm] = useState('');
    const [busy, setBusy] = useState(false);
    const [retention, setRetention] = useState<string>('');
    const [savingRetention, setSavingRetention] = useState(false);

    const { data, isError, error, refetch } = useQuery({
        queryKey: queryKeys.settings,
        queryFn: () => api.get<SettingsData>('/api/settings'),
        refetchInterval: 30000,
    });

    const savedRetention = data?.retention_days;
    useEffect(() => {
        if (savedRetention !== undefined) setRetention(String(savedRetention));
    }, [savedRetention]);

    const changePassword = async (event: React.FormEvent) => {
        event.preventDefault();
        if (next !== confirm) {
            toast.error('New passwords do not match');
            return;
        }
        setBusy(true);
        try {
            await api.post('/api/auth/password', { current, next });
            toast.success('Password changed');
            setCurrent('');
            setNext('');
            setConfirm('');
        } catch (err) {
            toast.error(errorText(err, 'Could not change password'));
        } finally {
            setBusy(false);
        }
    };

    const saveRetention = async () => {
        setSavingRetention(true);
        try {
            await api.patch('/api/settings', { retention_days: Number(retention) });
            toast.success('Retention updated');
            void queryClient.invalidateQueries({ queryKey: queryKeys.settings });
        } catch (err) {
            toast.error(errorText(err, 'Could not save'));
        } finally {
            setSavingRetention(false);
        }
    };

    const logout = async () => {
        await api.post('/api/auth/logout');
        queryClient.clear();
    };

    if (isError) {
        return (
            <div>
                <PageHeader title="Settings" />
                <QueryError
                    message={error instanceof Error ? error.message : undefined}
                    onRetry={() => void refetch()}
                />
            </div>
        );
    }

    return (
        <div>
            <PageHeader title="Settings" />

            <div className="grid gap-4 lg:grid-cols-2">
                <Card>
                    <CardHeader title="Account" />
                    <form onSubmit={changePassword} className="grid gap-3.5 border-t border-border px-4 py-4">
                        <Field label="Current password" required>
                            <Input
                                type="password"
                                value={current}
                                onChange={(e) => setCurrent(e.target.value)}
                                autoComplete="current-password"
                                required
                            />
                        </Field>
                        <div className="grid grid-cols-2 gap-3">
                            <Field label="New password" required>
                                <Input
                                    type="password"
                                    value={next}
                                    onChange={(e) => setNext(e.target.value)}
                                    autoComplete="new-password"
                                    minLength={8}
                                    required
                                />
                            </Field>
                            <Field label="Confirm" required>
                                <Input
                                    type="password"
                                    value={confirm}
                                    onChange={(e) => setConfirm(e.target.value)}
                                    autoComplete="new-password"
                                    minLength={8}
                                    required
                                />
                            </Field>
                        </div>
                        <div className="flex items-center justify-between pt-1">
                            <span className="text-[10.5px] text-muted-foreground">
                                Changing the password signs other sessions out.
                            </span>
                            <Button type="submit" variant="primary" size="sm" disabled={busy}>
                                {busy ? (
                                    <Loader2 className="size-3.5 animate-spin" />
                                ) : (
                                    <KeyRound className="size-3.5" />
                                )}{' '}
                                Update
                            </Button>
                        </div>
                    </form>
                </Card>

                <Card>
                    <CardHeader title="Collection" />
                    <div className="space-y-3.5 border-t border-border px-4 py-4">
                        <Row label="Fleet version" value={data?.version ?? '—'} mono />
                        <Row label="SSH private key" value={data?.ssh_key ?? '—'} mono />
                        <Row label="Sample interval" value={data ? `${Math.round(data.sample_ms / 1000)}s` : '—'} />
                        <Row label="Hosts / monitors" value={data ? `${data.host_count} / ${data.check_count}` : '—'} />
                        <Row label="Live streams" value={data ? String(data.sse_clients) : '—'} />
                        <div className="flex items-end gap-2 border-t border-border pt-3">
                            <Field label="Retention (days)" className="flex-1">
                                <Input
                                    type="number"
                                    min={1}
                                    max={365}
                                    value={retention}
                                    onChange={(e) => setRetention(e.target.value)}
                                />
                            </Field>
                            <Button
                                size="sm"
                                onClick={saveRetention}
                                disabled={
                                    savingRetention ||
                                    !retention ||
                                    Number(retention) < 1 ||
                                    Number(retention) > 365 ||
                                    (data !== undefined && Number(retention) === data.retention_days)
                                }
                            >
                                {savingRetention ? (
                                    <Loader2 className="size-3.5 animate-spin" />
                                ) : (
                                    <Settings2 className="size-3.5" />
                                )}{' '}
                                Save
                            </Button>
                        </div>
                        <p className="text-[10.5px] leading-relaxed text-muted-foreground">
                            Samples older than this are pruned hourly. Incident history stays.
                        </p>
                    </div>
                </Card>

                <Card>
                    <CardHeader title="Appearance" />
                    <div className="flex items-center justify-between border-t border-border px-4 py-4">
                        <div>
                            <div className="text-[12px] font-medium">Theme</div>
                            <div className="text-[10.5px] text-muted-foreground">Currently {theme}.</div>
                        </div>
                        <Button size="sm" onClick={toggle}>
                            Switch to {theme === 'dark' ? 'light' : 'dark'}
                        </Button>
                    </div>
                </Card>

                <Card>
                    <CardHeader title="Session" />
                    <div className="flex items-center justify-between border-t border-border px-4 py-4">
                        <div className="flex items-start gap-2.5">
                            <ShieldCheck className="mt-0.5 size-4 text-accent" />
                            <div>
                                <div className="text-[12px] font-medium">Signed in</div>
                                <div className="text-[10.5px] text-muted-foreground">
                                    You stay signed in on this device. Sessions expire automatically.
                                </div>
                            </div>
                        </div>
                        <Button size="sm" variant="danger" onClick={logout}>
                            <LogOut className="size-3.5" /> Sign out
                        </Button>
                    </div>
                </Card>
            </div>
        </div>
    );
}

function Row({ label, value, mono }: { label: string; value: string; mono?: boolean }) {
    return (
        <div className="flex items-baseline justify-between gap-3 text-[11.5px]">
            <span className="text-muted-foreground">{label}</span>
            <span className={mono ? 'truncate font-mono text-[10.5px]' : 'truncate'} title={value}>
                {value}
            </span>
        </div>
    );
}
