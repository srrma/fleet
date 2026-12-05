import { useMemo, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { QueryError } from '@/components/query-error';
import { SegmentedControl } from '@/components/segmented-control';
import { EyeOff, Loader2, MoreHorizontal, Pencil, Pin, Play, RotateCw, Search, Square, Wrench } from 'lucide-react';
import { toast } from 'sonner';
import { api, ApiError, type Service } from '@/lib/api';
import { PageHeader } from '@/components/layout';
import {
    Badge,
    Button,
    Card,
    DropdownMenu,
    DropdownMenuTrigger,
    Empty,
    Field,
    Input,
    MenuContent,
    MenuItem,
    MenuSeparator,
    Modal,
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue,
    StatusBadge,
    Switch,
    Textarea,
} from '@/components/ui';
import { stateTone, statusLabel, countLabel } from '@/lib/format';

const filters = [
    { id: 'all', label: 'All' },
    { id: 'running', label: 'Running' },
    { id: 'stopped', label: 'Stopped' },
    { id: 'failed', label: 'Failed' },
];

export function ServicesPage() {
    const queryClient = useQueryClient();
    const [filter, setFilter] = useState('all');
    const [host, setHost] = useState('all');
    const [search, setSearch] = useState('');
    const [showHidden, setShowHidden] = useState(false);
    const [editing, setEditing] = useState<Service | null>(null);
    const [busyId, setBusyId] = useState<number | null>(null);

    const { data, isLoading, isError, error, refetch } = useQuery({
        queryKey: ['services'],
        queryFn: () => api.get<{ services: Service[] }>('/api/services'),
        refetchInterval: 15000,
    });

    const hosts = useMemo(
        () => [...new Set((data?.services ?? []).map((s) => s.host_name ?? ''))].filter(Boolean).sort(),
        [data],
    );

    const services = useMemo(() => {
        const q = search.trim().toLowerCase();

        return (data?.services ?? []).filter((s) => {
            if (!showHidden && s.hidden) return false;
            if (host !== 'all' && s.host_name !== host) return false;
            if (filter === 'running' && s.state !== 'running') return false;
            if (filter === 'stopped' && s.state !== 'stopped') return false;
            if (filter === 'failed' && s.state !== 'failed') return false;
            if (q && !`${s.label} ${s.name} ${s.host_name} ${s.notes}`.toLowerCase().includes(q)) return false;
            return true;
        });
    }, [data, filter, host, search, showHidden]);

    const grouped = useMemo(() => {
        const map = new Map<string, Service[]>();
        for (const service of services) {
            const key = service.host_name ?? 'unknown';
            map.set(key, [...(map.get(key) ?? []), service]);
        }
        return [...map.entries()];
    }, [services]);

    const refresh = () => {
        void queryClient.invalidateQueries({ queryKey: ['services'] });
        void queryClient.invalidateQueries({ queryKey: ['overview'] });
    };

    const act = async (service: Service, action: 'start' | 'stop' | 'restart') => {
        setBusyId(service.id);
        try {
            const result = await api.post<{ ok: boolean; output: string }>(`/api/services/${service.id}/action`, {
                action,
            });
            if (result.ok) toast.success(`${action} ${service.label}`);
            else toast.error(result.output || `${action} failed`);
            setTimeout(refresh, 700);
        } catch (err) {
            toast.error(err instanceof ApiError ? err.message : 'Action failed');
        } finally {
            setBusyId(null);
        }
    };

    const patch = async (service: Service, body: Record<string, unknown>) => {
        try {
            await api.patch(`/api/services/${service.id}`, body);
            refresh();
            toast.success('Service updated');
        } catch (err) {
            toast.error(err instanceof ApiError ? err.message : 'Update failed');
        }
    };

    const serviceMenu = (service: Service) => (
        <DropdownMenu>
            <DropdownMenuTrigger asChild>
                <Button variant="ghost" size="icon" aria-label={`Actions for ${service.label}`}>
                    {busyId === service.id ? (
                        <Loader2 className="size-4 animate-spin" />
                    ) : (
                        <MoreHorizontal className="size-4" />
                    )}
                </Button>
            </DropdownMenuTrigger>
            <MenuContent>
                <MenuItem onSelect={() => act(service, 'start')}>
                    <Play /> Start
                </MenuItem>
                <MenuItem onSelect={() => act(service, 'restart')}>
                    <RotateCw /> Restart
                </MenuItem>
                <MenuItem onSelect={() => act(service, 'stop')}>
                    <Square /> Stop
                </MenuItem>
                <MenuSeparator />
                <MenuItem onSelect={() => setEditing(service)}>
                    <Pencil /> Rename & notes
                </MenuItem>
                <MenuItem onSelect={() => patch(service, { pinned: !service.pinned })}>
                    <Pin /> {service.pinned ? 'Unpin' : 'Pin to top'}
                </MenuItem>
                <MenuItem onSelect={() => patch(service, { hidden: !service.hidden })}>
                    <EyeOff /> {service.hidden ? 'Show in lists' : 'Hide from lists'}
                </MenuItem>
            </MenuContent>
        </DropdownMenu>
    );

    const clearFilters = () => {
        setSearch('');
        setFilter('all');
        setHost('all');
        setShowHidden(false);
    };

    if (isError) {
        return (
            <div>
                <PageHeader title="Services" />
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
                title="Services"

                actions={
                    <label className="flex cursor-pointer items-center gap-2 text-[11px] text-muted-foreground">
                        Show hidden
                        <Switch
                            aria-label="Show hidden services"
                            checked={showHidden}
                            onCheckedChange={setShowHidden}
                        />
                    </label>
                }
            />

            <div className="mb-3 flex flex-wrap items-center gap-2">
                <SegmentedControl label="Filter by state" options={filters} value={filter} onChange={setFilter} />
                <Select value={host} onValueChange={setHost}>
                    <SelectTrigger className="h-9 w-[150px]" aria-label="Filter by host">
                        <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                        <SelectItem value="all">All hosts</SelectItem>
                        {hosts.map((h) => (
                            <SelectItem key={h} value={h}>
                                {h}
                            </SelectItem>
                        ))}
                    </SelectContent>
                </Select>
                <div className="relative w-full max-w-[240px]">
                    <Search className="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
                    <Input
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                        aria-label="Filter services"
                        placeholder="Filter services…"
                        className="h-8 pl-8"
                    />
                </div>
                <span className="ml-auto text-[11px] text-muted-foreground">
                    {countLabel(services.length, 'service')}
                </span>
            </div>

            {isLoading ? (
                <Card className="p-4">
                    <div className="skeleton h-40 rounded-lg" />
                </Card>
            ) : services.length === 0 ? (
                <Card>
                    <Empty
                        icon={<Wrench />}
                        title="No services match"
                        body="Try another filter, or collect the host again."
                        action={
                            <Button size="sm" variant="outline" onClick={clearFilters}>
                                Clear filters
                            </Button>
                        }
                    />
                </Card>
            ) : (
                <div className="space-y-4">
                    {grouped.map(([hostName, rows]) => (
                        <div key={hostName}>
                            <div className="mb-1.5 flex items-center gap-2 px-1">
                                <span className="text-[11px] font-medium">{hostName}</span>
                                <span className="text-[10px] text-muted-foreground">{rows.length}</span>
                                <span className="h-px flex-1 bg-border" />
                            </div>
                            <Card className="overflow-hidden">
                                <div className="lg:hidden">
                                    {rows.map((service) => {
                                        return (
                                            <div
                                                key={service.id}
                                                className="flex items-center gap-2 border-b border-border/60 px-4 py-2.5 last:border-0"
                                            >
                                                <div className="min-w-0 flex-1">
                                                    <div className="flex items-center gap-1.5">
                                                        <span className="truncate text-[13px] font-medium">
                                                            {service.label}
                                                        </span>
                                                        {service.pinned ? (
                                                            <Pin className="size-2.5 text-accent" />
                                                        ) : null}
                                                        {service.hidden ? (
                                                            <EyeOff className="size-2.5 text-muted-foreground" />
                                                        ) : null}
                                                    </div>
                                                    <div className="mt-0.5 flex items-center gap-1.5 text-[10px] text-muted-foreground">
                                                        <span className="truncate font-mono" title={service.name}>
                                                            {service.name}
                                                        </span>
                                                        <span className="text-muted-foreground">·</span>
                                                        <span className="shrink-0">{service.manager}</span>
                                                        {service.enabled === null ? null : (
                                                            <>
                                                                <span className="text-muted-foreground">·</span>
                                                                <span className="shrink-0">
                                                                    {service.enabled ? 'enabled' : 'disabled'}
                                                                </span>
                                                            </>
                                                        )}
                                                    </div>
                                                </div>
                                                <StatusBadge tone={stateTone(service.state)}>
                                                    {statusLabel(service.state)}
                                                </StatusBadge>
                                                {serviceMenu(service)}
                                            </div>
                                        );
                                    })}
                                </div>

                                <div className="hidden lg:block lg:min-w-[700px] lg:overflow-x-auto">
                                    <div className="grid grid-cols-[minmax(200px,1.5fr)_100px_110px_70px_36px] items-center gap-3 border-b border-border bg-muted/25 px-4 py-1.5 text-[11px] font-medium text-muted-foreground">
                                        <span>Service</span>
                                        <span>Manager</span>
                                        <span>State</span>
                                        <span>Enabled</span>
                                        <span />
                                    </div>
                                    {rows.map((service) => (
                                        <div
                                            key={service.id}
                                            className="grid grid-cols-[minmax(200px,1.5fr)_100px_110px_70px_36px] items-center gap-3 border-b border-border/60 px-4 py-2 transition-colors last:border-0 hover:bg-muted/20"
                                        >
                                            <div className="min-w-0">
                                                <div className="flex items-center gap-1.5">
                                                    <span
                                                        className="truncate text-[12px] font-medium"
                                                        title={service.label}
                                                    >
                                                        {service.label}
                                                    </span>
                                                    {service.pinned ? <Pin className="size-2.5 text-accent" /> : null}
                                                    {service.hidden ? (
                                                        <EyeOff className="size-2.5 text-muted-foreground" />
                                                    ) : null}
                                                </div>
                                                <div className="truncate font-mono text-[10px] text-muted-foreground">
                                                    {service.name}
                                                </div>
                                            </div>
                                            <Badge tone="outline">{service.manager}</Badge>
                                            <StatusBadge tone={stateTone(service.state)}>
                                                {statusLabel(service.state)}
                                            </StatusBadge>
                                            <span className="text-[10.5px] text-muted-foreground">
                                                {service.enabled === null ? '—' : service.enabled ? 'yes' : 'no'}
                                            </span>
                                            {serviceMenu(service)}
                                        </div>
                                    ))}
                                </div>
                            </Card>
                        </div>
                    ))}
                </div>
            )}

            {editing ? (
                <ServiceEditModal
                    service={editing}
                    onClose={() => setEditing(null)}
                    onSaved={() => {
                        setEditing(null);
                        refresh();
                    }}
                />
            ) : null}
        </div>
    );
}

function ServiceEditModal({
    service,
    onClose,
    onSaved,
}: {
    service: Service;
    onClose: () => void;
    onSaved: () => void;
}) {
    const [label, setLabel] = useState(service.display_name ?? '');
    const [grp, setGrp] = useState(service.grp);
    const [notes, setNotes] = useState(service.notes);
    const [pinned, setPinned] = useState(service.pinned);
    const [hidden, setHidden] = useState(service.hidden);
    const [busy, setBusy] = useState(false);

    const save = async (event: React.FormEvent) => {
        event.preventDefault();
        setBusy(true);
        try {
            await api.patch(`/api/services/${service.id}`, {
                display_name: label.trim() || null,
                grp,
                notes,
                pinned,
                hidden,
            });
            toast.success('Service updated');
            onSaved();
        } catch (err) {
            toast.error(err instanceof ApiError ? err.message : 'Update failed');
        } finally {
            setBusy(false);
        }
    };

    return (
        <Modal
            open
            onOpenChange={(open) => !open && onClose()}
            title={service.label}
            description={`${service.manager} · ${service.host_name}`}
            footer={
                <>
                    <Button onClick={onClose}>Cancel</Button>
                    <Button variant="primary" form="service-edit" type="submit" disabled={busy}>
                        {busy ? <Loader2 className="size-4 animate-spin" /> : null} Save
                    </Button>
                </>
            }
        >
            <form id="service-edit" onSubmit={save} className="grid gap-3.5">
                <Field label="Display name">
                    <Input value={label} onChange={(e) => setLabel(e.target.value)} placeholder={service.name} />
                </Field>
                <Field label="Group">
                    <Input value={grp} onChange={(e) => setGrp(e.target.value)} placeholder="services" />
                </Field>
                <Field label="Notes">
                    <Textarea value={notes} onChange={(e) => setNotes(e.target.value)} />
                </Field>
                <div className="flex items-center justify-between rounded-lg border border-border px-3 py-2">
                    <div>
                        <div className="text-[12px] font-medium">Pin to top</div>
                    </div>
                    <Switch aria-label="Pin to top" checked={pinned} onCheckedChange={setPinned} />
                </div>
                <div className="flex items-center justify-between rounded-lg border border-border px-3 py-2">
                    <div>
                        <div className="text-[12px] font-medium">Hide from lists</div>
                    </div>
                    <Switch aria-label="Hide from lists" checked={hidden} onCheckedChange={setHidden} />
                </div>
            </form>
        </Modal>
    );
}
