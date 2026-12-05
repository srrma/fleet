import { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { QueryError } from '@/components/query-error';
import { RelTime } from '@/components/rel-time';
import { CheckCircle2, Loader2, Radar, RefreshCw, Wrench } from 'lucide-react';
import { toast } from 'sonner';
import { api, ApiError, type Incident } from '@/lib/api';
import { PageHeader } from '@/components/layout';
import { Badge, Button, Card, Empty, StatusBadge } from '@/components/ui';
import { statusLabel } from '@/lib/format';
import { cn } from '@/lib/utils';

const tabs = [
    { id: 'open', label: 'Open' },
    { id: 'resolved', label: 'Resolved' },
    { id: 'all', label: 'All' },
];

export function IncidentsPage() {
    const queryClient = useQueryClient();
    const [state, setState] = useState('open');
    const [resolvingId, setResolvingId] = useState<number | null>(null);

    const { data, isLoading, isError, error, refetch, isFetching } = useQuery({
        queryKey: ['incidents', state],
        queryFn: () => api.get<{ incidents: Incident[] }>(`/api/incidents?state=${state}&limit=200`),
        refetchInterval: 20000,
    });

    const resolve = async (incident: Incident) => {
        setResolvingId(incident.id);
        try {
            await api.post(`/api/incidents/${incident.id}/resolve`);
            toast.success('Incident resolved');
            void queryClient.invalidateQueries({ queryKey: ['incidents'] });
            void queryClient.invalidateQueries({ queryKey: ['overview'] });
        } catch (err) {
            toast.error(err instanceof ApiError ? err.message : 'Could not resolve');
        } finally {
            setResolvingId(null);
        }
    };

    const incidents = data?.incidents ?? [];

    if (isError) {
        return (
            <div>
                <PageHeader title="Incidents" />
                <QueryError
                    message={error instanceof Error ? error.message : undefined}
                    onRetry={() => void refetch()}
                />
            </div>
        );
    }

    return (
        <div>
            <PageHeader
                title="Incidents"
                actions={
                    <>
                        <Button
                            size="sm"
                            variant="ghost"
                            onClick={() => refetch()}
                            disabled={isFetching}
                            aria-label="Refresh incidents"
                        >
                            <RefreshCw className={cn('size-3.5', isFetching && 'animate-spin')} />
                        </Button>
                        <div
                            className="inline-flex h-8 items-center gap-0.5 rounded-lg border border-border bg-muted/50 p-0.5"
                            role="group"
                            aria-label="Filter incidents"
                        >
                            {tabs.map((t) => (
                                <button
                                    key={t.id}
                                    type="button"
                                    aria-pressed={state === t.id}
                                    onClick={() => setState(t.id)}
                                    className={cn(
                                        'rounded-md px-2.5 py-1 text-[12px] font-medium transition-colors',
                                        state === t.id
                                            ? 'bg-card text-foreground shadow-sm'
                                            : 'text-muted-foreground hover:text-foreground',
                                    )}
                                >
                                    {t.label}
                                </button>
                            ))}
                        </div>
                    </>
                }
            />

            {isLoading ? (
                <Card className="p-4">
                    <div className="skeleton h-40 rounded-lg" />
                </Card>
            ) : incidents.length === 0 ? (
                <Card>
                    <Empty
                        icon={<CheckCircle2 />}
                        title={state === 'open' ? 'No open incidents' : 'Nothing here'}
                        body={state === 'open' ? 'Nothing needs attention.' : 'Failures and recoveries appear here.'}
                    />
                </Card>
            ) : (
                <Card className="overflow-hidden">
                    {incidents.map((incident) => {
                        const service = incident.kind === 'service';
                        const Icon = service ? Wrench : Radar;
                        return (
                            <div
                                key={incident.id}
                                className="flex items-start gap-3 border-b border-border/60 px-4 py-3 last:border-0 hover:bg-muted/15"
                            >
                                <span
                                    className={cn(
                                        'mt-0.5 grid size-7 shrink-0 place-items-center rounded-lg border',
                                        incident.state === 'open'
                                            ? 'border-danger/20 bg-danger-soft text-danger'
                                            : 'border-border bg-muted/40 text-muted-foreground',
                                    )}
                                >
                                    <Icon className="size-3.5" />
                                </span>
                                <div className="min-w-0 flex-1">
                                    <div className="flex flex-wrap items-center gap-2">
                                        <Badge tone={service ? 'down' : 'warn'}>
                                            {service ? 'service' : 'monitor'}
                                        </Badge>
                                        <span className="text-[12px] font-medium">
                                            {incident.check_name ?? incident.service_name ?? 'Unknown'}
                                        </span>
                                        {incident.host_name ? (
                                            <span className="text-[10.5px] text-muted-foreground">
                                                on {incident.host_name}
                                            </span>
                                        ) : null}
                                        <StatusBadge tone={incident.state === 'open' ? 'down' : 'up'}>
                                            {statusLabel(incident.state)}
                                        </StatusBadge>
                                    </div>
                                    <p className="mt-1 text-[11.5px] leading-relaxed text-muted-foreground">
                                        {incident.cause}
                                    </p>
                                    <div className="mt-1 flex items-center gap-2 text-[10px] text-muted-foreground">
                                        <span>
                                            started <RelTime ts={incident.started_at} />
                                        </span>
                                        {incident.resolved_at ? (
                                            <span>
                                                · resolved <RelTime ts={incident.resolved_at} />
                                            </span>
                                        ) : null}
                                    </div>
                                </div>
                                {incident.state === 'open' ? (
                                    <Button
                                        size="sm"
                                        variant="outline"
                                        onClick={() => resolve(incident)}
                                        disabled={resolvingId === incident.id}
                                    >
                                        {resolvingId === incident.id ? (
                                            <Loader2 className="size-3.5 animate-spin" />
                                        ) : (
                                            <CheckCircle2 className="size-3.5" />
                                        )}{' '}
                                        Resolve
                                    </Button>
                                ) : null}
                            </div>
                        );
                    })}
                </Card>
            )}
        </div>
    );
}
