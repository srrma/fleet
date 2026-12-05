import { useMemo } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { QueryError } from '@/components/query-error';
import { queryKeys } from '@/lib/query';
import {
    Activity,
    ArrowRight,
    Boxes,
    CheckCircle2,
    Plus,
    Radar,
    RefreshCw,
    ScrollText,
    Server,
    Wrench,
} from 'lucide-react';
import { api, type Check, type Host, type Overview as OverviewData } from '@/lib/api';
import { PageHeader } from '@/components/layout';
import { Button, Card, Empty, StatusDot, Badge } from '@/components/ui';
import { Meter, SectionHead, Stat } from '@/components/metrics';
import { Sparkline, UptimeBars } from '@/components/charts';
import { ago, uptime } from '@/lib/format';
import { cn } from '@/lib/utils';

function HostCard({ host }: { host: Host }) {
    const navigate = useNavigate();
    const sample = host.sample;
    const tone = host.status === 'up' ? 'up' : host.status === 'down' ? 'down' : 'idle';
    return (
        <button
            onClick={() => navigate(`/hosts/${host.id}`)}
            className="group w-full rounded-xl border border-border bg-card p-4 text-left transition-colors hover:border-muted-foreground/25 hover:bg-muted/25"
        >
            <div className="flex items-start justify-between gap-3">
                <div className="min-w-0">
                    <div className="flex items-center gap-2">
                        <StatusDot tone={tone} />
                        <span className="truncate text-[13px] font-medium tracking-[-0.01em]" title={host.name}>
                            {host.name}
                        </span>
                        {host.tags.slice(0, 2).map((tag) => (
                            <Badge key={tag} tone="outline" className="hidden sm:inline-flex">
                                {tag}
                            </Badge>
                        ))}
                    </div>
                    <div className="mt-0.5 truncate font-mono text-[10.5px] text-muted-foreground">
                        {host.username}@{host.address}
                        {host.port !== 22 ? `:${host.port}` : ''}
                    </div>
                </div>
                <ArrowRight className="size-3.5 shrink-0 text-muted-foreground/30 transition-transform group-hover:translate-x-0.5 group-hover:text-muted-foreground" />
            </div>

            <div className="mt-4 flex items-end justify-between gap-4">
                <div>
                    <div className="flex items-baseline gap-1">
                        <span className="tabular text-[26px] font-semibold leading-none tracking-[-0.04em]">
                            {sample ? `${Math.round(sample.cpu_pct)}%` : '—'}
                        </span>
                        <span className="text-[11px] text-muted-foreground">CPU</span>
                    </div>
                    <div className="mt-1 text-[10.5px] text-muted-foreground">
                        load {sample ? sample.load1.toFixed(2) : '—'} · up {uptime(host.uptime_s)}
                    </div>
                </div>
                <Sparkline
                    values={host.spark}
                    tone={host.status === 'down' ? 'danger' : 'accent'}
                    width={118}
                    height={38}
                    className={host.status === 'down' ? 'opacity-40' : ''}
                />
            </div>

            <div className="mt-4 grid grid-cols-2 gap-x-4 gap-y-2.5">
                <Meter label="Memory" value={sample?.mem_pct ?? 0} />
                <Meter label="Disk" value={sample?.disk_pct ?? 0} />
            </div>

            {host.last_error ? (
                <p
                    className="mt-3 truncate rounded-md bg-danger-soft px-2 py-1 text-[10px] text-danger-fg"
                    title={host.last_error ?? undefined}
                >
                    {host.last_error}
                </p>
            ) : null}
        </button>
    );
}

function CheckRow({ check }: { check: Check }) {
    const tone = check.last_ok === true ? 'up' : check.last_ok === false ? 'down' : 'idle';
    return (
        <div className="flex items-center gap-3 border-b border-border/60 px-4 py-2.5 last:border-0">
            <StatusDot tone={tone} />
            <div className="min-w-0 flex-1">
                <div className="truncate text-[12px] font-medium" title={check.name}>
                    {check.name}
                </div>
                <div className="truncate font-mono text-[10px] text-muted-foreground" title={check.target}>
                    {check.target}
                </div>
            </div>
            <div className="hidden w-24 sm:block">
                <UptimeBars samples={check.heartbeats ?? []} />
            </div>
            <div className="w-12 text-right tabular text-[10.5px] text-muted-foreground">
                {check.last_ok === false ? 'Down' : check.uptime === null ? '—' : `${check.uptime.toFixed(1)}%`}
            </div>
        </div>
    );
}

export function Overview() {
    const navigate = useNavigate();
    const { data, isLoading, isError, error, refetch, isFetching } = useQuery({
        queryKey: queryKeys.overview,
        queryFn: () => api.get<OverviewData>('/api/overview'),
        refetchInterval: 15000,
    });

    const stats = useMemo(() => {
        if (!data) return null;
        const up = data.hosts.filter((h) => h.status === 'up').length;
        const down = data.hosts.filter((h) => h.status === 'down').length;
        const servicesTotal = Object.values(data.services).reduce((sum, n) => sum + n, 0);
        return { up, down, servicesTotal };
    }, [data]);

    if (isError) {
        return (
            <div>
                <PageHeader title="Overview" />
                <QueryError
                    message={error instanceof Error ? error.message : undefined}
                    onRetry={() => void refetch()}
                />
            </div>
        );
    }

    if (isLoading || !data || !stats) {
        return (
            <div>
                <PageHeader title="Overview" />
                <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
                    {Array.from({ length: 4 }).map((_, i) => (
                        <div key={i} className="skeleton h-[92px] rounded-xl" />
                    ))}
                </div>
                <div className="mt-4 grid gap-3 sm:grid-cols-2">
                    {Array.from({ length: 4 }).map((_, i) => (
                        <div key={i} className="skeleton h-[178px] rounded-xl" />
                    ))}
                </div>
            </div>
        );
    }

    const openIncidents = data.incidents;
    const monitorsDown = data.checks.down;

    return (
        <div>
            <PageHeader
                title="Overview"

                actions={
                    <>
                        <Button variant="ghost" size="sm" onClick={() => refetch()} disabled={isFetching}>
                            <RefreshCw className={cn('size-3.5', isFetching && 'animate-spin')} />
                            Reload
                        </Button>
                        <Button variant="primary" size="sm" onClick={() => navigate('/hosts?add=1')}>
                            <Plus className="size-3.5" />
                            Add host
                        </Button>
                    </>
                }
            />

            <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
                <Stat
                    label="Hosts"
                    value={data.hosts.length}
                    sub={
                        <span className="flex items-center gap-1.5">
                            <StatusDot tone={stats.down > 0 ? 'down' : 'up'} />
                            {stats.down > 0 ? `${stats.down} unreachable` : 'all reachable'}
                        </span>
                    }
                    icon={<Server />}
                />
                <Stat
                    label="Services running"
                    value={data.services.running ?? 0}
                    sub={`${data.services.failed ?? 0} failed · ${data.services.stopped ?? 0} stopped`}
                    icon={<Wrench />}
                    tone={(data.services.failed ?? 0) > 0 ? 'danger' : 'default'}
                />
                <Stat
                    label="Monitors"
                    value={`${data.checks.up}/${data.checks.total}`}
                    sub={monitorsDown > 0 ? `${monitorsDown} failing now` : 'all monitors passing'}
                    icon={<Radar />}
                    tone={monitorsDown > 0 ? 'danger' : 'default'}
                />
                <Stat
                    label="Open incidents"
                    value={openIncidents.length}
                    sub={
                        openIncidents.length
                            ? `oldest ${ago(Math.min(...openIncidents.map((i) => i.started_at)))}`
                            : 'none open'
                    }
                    icon={<Activity />}
                    tone={openIncidents.length ? 'danger' : 'default'}
                />
            </div>

            <div className="mt-5 grid gap-5 xl:grid-cols-[minmax(0,1fr)_340px]">
                <div className="min-w-0">
                    <SectionHead
                        title="Hosts"

                        action={
                            <Link
                                to="/hosts"
                                className="text-[11px] text-muted-foreground transition-colors hover:text-foreground"
                            >
                                All hosts →
                            </Link>
                        }
                    />
                    {data.hosts.length === 0 ? (
                        <Card>
                            <Empty
                                icon={<Server />}
                                title="No hosts yet"
                                body="Add a machine to start collecting metrics and services."
                                action={
                                    <Button variant="primary" size="sm" onClick={() => navigate('/hosts?add=1')}>
                                        <Plus className="size-3.5" /> Add host
                                    </Button>
                                }
                            />
                        </Card>
                    ) : (
                        <div className="grid gap-3 sm:grid-cols-2">
                            {data.hosts.map((host) => (
                                <HostCard key={host.id} host={host} />
                            ))}
                        </div>
                    )}

                    <div className="mt-5">
                        <SectionHead
                            title="Monitors"
                            meta="Last 24 hours"
                            action={
                                <Link
                                    to="/monitors"
                                    className="text-[11px] text-muted-foreground transition-colors hover:text-foreground"
                                >
                                    Manage →
                                </Link>
                            }
                        />
                        <Card className="overflow-hidden">
                            {data.checks.list.length === 0 ? (
                                <Empty
                                    icon={<Radar />}
                                    title="No monitors yet"
                                    body="Watch an HTTP endpoint, TCP port or certificate."
                                    action={
                                        <Button variant="primary" size="sm" onClick={() => navigate('/monitors?add=1')}>
                                            <Plus className="size-3.5" /> Add monitor
                                        </Button>
                                    }
                                />
                            ) : (
                                data.checks.list.slice(0, 6).map((check) => <CheckRow key={check.id} check={check} />)
                            )}
                        </Card>
                    </div>
                </div>

                <div className="space-y-5">
                    <div>
                        <SectionHead
                            title="Open incidents"
                            action={
                                <Link
                                    to="/incidents"
                                    className="text-[11px] text-muted-foreground transition-colors hover:text-foreground"
                                >
                                    All →
                                </Link>
                            }
                        />
                        <Card className="overflow-hidden">
                            {openIncidents.length === 0 ? (
                                <Empty
                                    icon={<CheckCircle2 />}
                                    title="No open incidents"
                                    body="Nothing needs attention."
                                />
                            ) : (
                                openIncidents.slice(0, 4).map((incident) => (
                                    <Link
                                        key={incident.id}
                                        to="/incidents"
                                        className="block border-b border-border/60 px-4 py-3 transition-colors last:border-0 hover:bg-muted/30"
                                    >
                                        <div className="flex items-center gap-2">
                                            <Badge tone={incident.kind === 'check' ? 'warn' : 'down'}>
                                                {incident.kind === 'check' ? 'monitor' : 'service'}
                                            </Badge>
                                            <span className="text-[10.5px] text-muted-foreground">
                                                {ago(incident.started_at)}
                                            </span>
                                        </div>
                                        <div className="mt-1.5 line-clamp-2 text-[12px] leading-snug">
                                            {incident.cause}
                                        </div>
                                    </Link>
                                ))
                            )}
                        </Card>
                    </div>

                    <div>
                        <SectionHead
                            title="Apps"
                            action={
                                <Link
                                    to="/apps"
                                    className="text-[11px] text-muted-foreground transition-colors hover:text-foreground"
                                >
                                    Manage →
                                </Link>
                            }
                        />
                        <Card className="overflow-hidden">
                            {data.apps.length === 0 ? (
                                <Empty
                                    icon={<Boxes />}
                                    title="No apps yet"
                                    body="Group services into an app to start and stop them together."
                                />
                            ) : (
                                data.apps.slice(0, 5).map((app) => (
                                    <div
                                        key={app.id}
                                        className="flex items-center gap-2.5 border-b border-border/60 px-4 py-2.5 last:border-0"
                                    >
                                        <Boxes className="size-3.5 text-muted-foreground" />
                                        <span className="min-w-0 flex-1 truncate text-[12px]" title={app.name}>
                                            {app.name}
                                        </span>
                                        <ArrowRight className="size-3 text-muted-foreground/30" />
                                    </div>
                                ))
                            )}
                        </Card>
                    </div>

                    <div>
                        <SectionHead
                            title="Activity"
                            action={
                                <Link
                                    to="/activity"
                                    className="text-[11px] text-muted-foreground transition-colors hover:text-foreground"
                                >
                                    All →
                                </Link>
                            }
                        />
                        <Card className="overflow-hidden">
                            {data.activity.length === 0 ? (
                                <Empty
                                    icon={<ScrollText />}
                                    title="No activity yet"
                                    body="Actions you take will show up here."
                                />
                            ) : (
                                data.activity.slice(0, 6).map((entry) => (
                                    <div key={entry.id} className="border-b border-border/60 px-4 py-2 last:border-0">
                                        <div className="flex items-center justify-between gap-2 text-[11px]">
                                            <span className="font-medium">{entry.action}</span>
                                            <span className="text-[10px] text-muted-foreground">{ago(entry.ts)}</span>
                                        </div>
                                        <div className="truncate text-[10.5px] text-muted-foreground">
                                            {entry.user} · {entry.target || '—'}
                                        </div>
                                    </div>
                                ))
                            )}
                        </Card>
                    </div>
                </div>
            </div>
        </div>
    );
}
