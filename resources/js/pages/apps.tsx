import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { QueryError } from '@/components/query-error';
import { useAddParam } from '@/lib/use-add-param';
import { queryKeys, useRefresh } from '@/lib/query';
import { statusLabel, countLabel } from '@/lib/format';
import {
    Boxes,
    Bot,
    Database,
    ExternalLink,
    Gamepad2,
    Globe2,
    Loader2,
    MoreHorizontal,
    Pencil,
    Play,
    Plus,
    Radio,
    RotateCw,
    Square,
    Trash2,
} from 'lucide-react';
import { toast } from 'sonner';
import { api, type App, type Service, errorText } from '@/lib/api';
import { PageHeader } from '@/components/layout';
import {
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
    Textarea,
} from '@/components/ui';
import { cn } from '@/lib/utils';

const icons: Record<string, React.ComponentType<{ className?: string }>> = {
    box: Boxes,
    game: Gamepad2,
    web: Globe2,
    db: Database,
    bot: Bot,
    radio: Radio,
};

function AppIcon({ name, className }: { name: string; className?: string }) {
    const Icon = icons[name] ?? Boxes;
    return <Icon className={className} />;
}

function safeHttpUrl(url: string): string | null {
    try {
        const parsed = new URL(url);
        return parsed.protocol === 'http:' || parsed.protocol === 'https:' ? url : null;
    } catch {
        return null;
    }
}

function appTone(state: App['state']): 'up' | 'down' | 'warn' | 'idle' {
    if (state === 'running') return 'up';
    if (state === 'failed') return 'down';
    if (state === 'partial') return 'warn';
    return 'idle';
}

type Draft = {
    name: string;
    description: string;
    icon: string;
    url: string;
    service_ids: number[];
};

export function AppsPage() {
    const [formOpen, setFormOpen] = useState(false);
    const [editing, setEditing] = useState<App | null>(null);
    const [deleting, setDeleting] = useState<App | null>(null);
    const [busyId, setBusyId] = useState<number | null>(null);
    const [removing, setRemoving] = useState(false);
    const [stoppingApp, setStoppingApp] = useState<App | null>(null);

    const { data, isLoading, isError, error, refetch } = useQuery({
        queryKey: queryKeys.apps,
        queryFn: () => api.get<{ apps: App[] }>('/api/apps'),
        refetchInterval: 15000,
    });

    useAddParam(() => {
        setEditing(null);
        setFormOpen(true);
    });

    const refresh = useRefresh([queryKeys.apps, queryKeys.services, queryKeys.overview]);

    const act = async (app: App, action: 'start' | 'stop' | 'restart') => {
        setBusyId(app.id);
        const toastId = toast.loading(
            `${action === 'start' ? 'Starting' : action === 'stop' ? 'Stopping' : 'Restarting'} ${app.name}…`,
        );
        try {
            const result = await api.post<{ ok: boolean; results: { service: string; ok: boolean; output: string }[] }>(
                `/api/apps/${app.id}/action`,
                { action },
            );
            const failed = result.results.filter((r) => !r.ok);
            if (result.ok)
                toast.success(`${app.name} ${action === 'stop' ? 'stopped' : 'is ' + action + 'ed'}`, { id: toastId });
            else toast.error(`${failed.length} of ${result.results.length} services failed`, { id: toastId });
            setTimeout(refresh, 900);
        } catch (err) {
            toast.error(errorText(err, 'Action failed'), { id: toastId });
        } finally {
            setBusyId(null);
        }
    };

    const remove = async () => {
        if (!deleting) return;
        setRemoving(true);
        try {
            await api.del(`/api/apps/${deleting.id}`);
            toast.success(`Deleted ${deleting.name}`);
            setDeleting(null);
            refresh();
        } catch (err) {
            toast.error(errorText(err, 'Could not delete app.'));
        } finally {
            setRemoving(false);
        }
    };

    if (isError) {
        return (
            <div>
                <PageHeader title="Apps" />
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
                title="Apps"

                actions={
                    <Button
                        variant="primary"
                        size="sm"
                        onClick={() => {
                            setEditing(null);
                            setFormOpen(true);
                        }}
                    >
                        <Plus className="size-3.5" /> Add app
                    </Button>
                }
            />

            {isLoading ? (
                <div className="grid gap-3 md:grid-cols-2">
                    {Array.from({ length: 2 }).map((_, i) => (
                        <div key={i} className="skeleton h-[180px] rounded-xl" />
                    ))}
                </div>
            ) : (data?.apps.length ?? 0) === 0 ? (
                <Card>
                    <Empty
                        icon={<Boxes />}
                        title="No apps yet"
                        body="Group services so you can start, stop and restart them together."
                        action={
                            <Button variant="primary" size="sm" onClick={() => setFormOpen(true)}>
                                <Plus className="size-3.5" /> Add app
                            </Button>
                        }
                    />
                </Card>
            ) : (
                <div className="grid gap-4 lg:grid-cols-2">
                    {data!.apps.map((app) => (
                        <Card key={app.id} className="flex flex-col">
                            <div className="flex items-start gap-3 px-4 py-3.5">
                                {safeHttpUrl(app.url) ? (
                                    <a
                                        href={safeHttpUrl(app.url) ?? undefined}
                                        target="_blank"
                                        rel="noreferrer"
                                        aria-label={`Open ${app.name}`}
                                        className="grid size-9 shrink-0 place-items-center rounded-lg border border-border bg-muted/40 text-muted-foreground transition-colors hover:border-muted-foreground/30 hover:text-foreground"
                                    >
                                        <AppIcon name={app.icon} className="size-4" />
                                    </a>
                                ) : (
                                    <span className="grid size-9 shrink-0 place-items-center rounded-lg border border-border bg-muted/40 text-muted-foreground">
                                        <AppIcon name={app.icon} className="size-4" />
                                    </span>
                                )}
                                <div className="min-w-0 flex-1">
                                    <div className="flex items-center gap-2">
                                        <h2
                                            className="truncate text-[13px] font-semibold tracking-[-0.01em]"
                                            title={app.name}
                                        >
                                            {app.name}
                                        </h2>
                                        <StatusBadge tone={appTone(app.state)}>{statusLabel(app.state)}</StatusBadge>
                                    </div>
                                    <p className="mt-0.5 line-clamp-2 text-[11px] leading-relaxed text-muted-foreground">
                                        {app.description || `${countLabel(app.services.length, 'service')}`}
                                    </p>
                                </div>
                                <DropdownMenu>
                                    <DropdownMenuTrigger asChild>
                                        <Button variant="ghost" size="icon" aria-label={`Actions for ${app.name}`}>
                                            <MoreHorizontal className="size-4" />
                                        </Button>
                                    </DropdownMenuTrigger>
                                    <MenuContent>
                                        <MenuItem
                                            onSelect={() => {
                                                setEditing(app);
                                                setFormOpen(true);
                                            }}
                                        >
                                            <Pencil /> Edit app
                                        </MenuItem>
                                        <MenuItem onSelect={() => act(app, 'restart')}>
                                            <RotateCw /> Restart all
                                        </MenuItem>
                                        <MenuSeparator />
                                        <MenuItem danger onSelect={() => setDeleting(app)}>
                                            <Trash2 /> Delete app
                                        </MenuItem>
                                    </MenuContent>
                                </DropdownMenu>
                            </div>

                            <div className="flex-1 border-y border-border bg-muted/10">
                                {app.services.length === 0 ? (
                                    <p className="px-4 py-4 text-[11px] text-muted-foreground">No services attached.</p>
                                ) : (
                                    app.services.map((service) => (
                                        <div
                                            key={service.id}
                                            className="flex items-center gap-2.5 border-b border-border/50 px-4 py-1.5 last:border-0"
                                        >
                                            <span
                                                className={cn(
                                                    'size-1.5 rounded-full',
                                                    service.state === 'running'
                                                        ? 'bg-accent'
                                                        : service.state === 'failed'
                                                          ? 'bg-danger'
                                                          : 'bg-muted-foreground/40',
                                                )}
                                            />
                                            <span
                                                className="min-w-0 flex-1 truncate text-[11.5px]"
                                                title={service.label}
                                            >
                                                {service.label}
                                            </span>
                                            <span className="truncate text-[10px] text-muted-foreground">
                                                {service.host_name}
                                            </span>
                                            <span className="w-[52px] text-right text-[10px] text-muted-foreground">
                                                {statusLabel(service.state)}
                                            </span>
                                        </div>
                                    ))
                                )}
                            </div>

                            <div className="flex flex-wrap items-center gap-1.5 px-3 py-2.5">
                                <Button
                                    size="sm"
                                    variant="primary"
                                    onClick={() => act(app, 'start')}
                                    disabled={busyId === app.id}
                                >
                                    {busyId === app.id ? (
                                        <Loader2 className="size-3.5 animate-spin" />
                                    ) : (
                                        <Play className="size-3.5" />
                                    )}{' '}
                                    Start
                                </Button>
                                <Button size="sm" onClick={() => setStoppingApp(app)} disabled={busyId === app.id}>
                                    <Square className="size-3.5" /> Stop
                                </Button>
                                <Button
                                    size="sm"
                                    variant="ghost"
                                    onClick={() => act(app, 'restart')}
                                    disabled={busyId === app.id}
                                >
                                    <RotateCw className="size-3.5" /> Restart
                                </Button>
                                {safeHttpUrl(app.url) && (
                                    <Button
                                        size="sm"
                                        variant="ghost"
                                        onClick={() => {
                                            const u = safeHttpUrl(app.url);
                                            if (u) window.open(u, '_blank', 'noopener');
                                        }}
                                    >
                                        <ExternalLink className="size-3.5" /> Open
                                    </Button>
                                )}
                                <span className="ml-auto hidden text-[10px] text-muted-foreground sm:inline">
                                    {countLabel(app.services.length, 'service')}
                                </span>
                            </div>
                        </Card>
                    ))}
                </div>
            )}

            {formOpen ? (
                <AppFormModal
                    app={editing}
                    onClose={() => setFormOpen(false)}
                    onSaved={() => {
                        setFormOpen(false);
                        refresh();
                    }}
                />
            ) : null}

            <Modal
                open={!!stoppingApp}
                onOpenChange={(open) => !open && setStoppingApp(null)}
                title={`Stop ${stoppingApp?.name ?? 'app'}?`}
                description="Every service in this app will be stopped."
                footer={
                    <>
                        <Button onClick={() => setStoppingApp(null)}>Cancel</Button>
                        <Button
                            variant="danger"
                            disabled={busyId === stoppingApp?.id}
                            onClick={async () => {
                                if (!stoppingApp) return;
                                await act(stoppingApp, 'stop');
                                setStoppingApp(null);
                            }}
                        >
                            {busyId === stoppingApp?.id ? (
                                <Loader2 className="size-3.5 animate-spin" />
                            ) : (
                                <Square className="size-3.5" />
                            )}{' '}
                            Stop all
                        </Button>
                    </>
                }
            >
                <p className="text-[12px] text-muted-foreground">Services start again from the app card any time.</p>
            </Modal>

            <Modal
                open={!!deleting}
                onOpenChange={(open) => !open && setDeleting(null)}
                title={`Delete ${deleting?.name ?? 'app'}?`}
                description="Services keep running."
                footer={
                    <>
                        <Button onClick={() => setDeleting(null)}>Cancel</Button>
                        <Button variant="danger" onClick={remove} disabled={removing}>
                            {removing ? <Loader2 className="size-3.5 animate-spin" /> : <Trash2 className="size-3.5" />}{' '}
                            Delete app
                        </Button>
                    </>
                }
            >
                <p className="text-[12px] text-muted-foreground">
                    You can recreate the app later with the same services.
                </p>
            </Modal>
        </div>
    );
}

function AppFormModal({ app, onClose, onSaved }: { app: App | null; onClose: () => void; onSaved: () => void }) {
    const { data } = useQuery({
        queryKey: queryKeys.servicesPicker,
        queryFn: () => api.get<{ services: Service[] }>('/api/services'),
    });

    const [draft, setDraft] = useState<Draft>({
        name: app?.name ?? '',
        description: app?.description ?? '',
        icon: app?.icon ?? 'box',
        url: app?.url ?? '',
        service_ids: app?.services.map((s) => s.id) ?? [],
    });
    const [search, setSearch] = useState('');
    const [error, setError] = useState<string | null>(null);
    const [busy, setBusy] = useState(false);

    const services = useMemo(() => {
        const q = search.trim().toLowerCase();
        return (data?.services ?? []).filter(
            (s) => !s.hidden && (!q || `${s.label} ${s.name} ${s.host_name}`.toLowerCase().includes(q)),
        );
    }, [data, search]);

    const grouped = useMemo(() => {
        const map = new Map<string, Service[]>();
        for (const service of services)
            map.set(service.host_name ?? '', [...(map.get(service.host_name ?? '') ?? []), service]);
        return [...map.entries()];
    }, [services]);

    const toggle = (id: number) =>
        setDraft((d) => ({
            ...d,
            service_ids: d.service_ids.includes(id) ? d.service_ids.filter((x) => x !== id) : [...d.service_ids, id],
        }));

    const submit = async (event: React.FormEvent) => {
        event.preventDefault();
        setError(null);
        setBusy(true);
        try {
            if (app) await api.patch(`/api/apps/${app.id}`, draft);
            else await api.post('/api/apps', draft);
            toast.success(app ? 'App updated' : 'App created');
            onSaved();
        } catch (err) {
            setError(errorText(err, 'Could not save app'));
        } finally {
            setBusy(false);
        }
    };

    const [initialDraft] = useState(() => draft);
    const [confirmDiscard, setConfirmDiscard] = useState(false);
    const isDirty = () => JSON.stringify(draft) !== JSON.stringify(initialDraft);
    const requestClose = () => {
        if (busy) return;
        if (isDirty()) setConfirmDiscard(true);
        else {
            setConfirmDiscard(false);
            onClose();
        }
    };

    const discardModal = (
        <Modal
            open={confirmDiscard}
            onOpenChange={(open) => !open && setConfirmDiscard(false)}
            title="Discard changes?"
            description="Your edits will be lost."
            footer={
                <>
                    <Button onClick={() => setConfirmDiscard(false)}>Keep editing</Button>
                    <Button
                        variant="danger"
                        onClick={() => {
                            setConfirmDiscard(false);
                            onClose();
                        }}
                    >
                        Discard
                    </Button>
                </>
            }
        >
            <p className="text-[12px] text-muted-foreground">You have unsaved changes in this form.</p>
        </Modal>
    );

    return (
        <>
            <Modal
                open
                onOpenChange={(open) => {
                    if (!open) requestClose();
                }}
                title={app ? `Edit ${app.name}` : 'Add app'}
                description="Group services to start and stop them together."
                wide
                footer={
                    <>
                        <Button onClick={requestClose}>Cancel</Button>
                        <Button variant="primary" form="app-form" type="submit" disabled={busy}>
                            {busy ? <Loader2 className="size-4 animate-spin" /> : null}
                            {app ? 'Save changes' : 'Add app'}
                        </Button>
                    </>
                }
            >
                <form id="app-form" onSubmit={submit} className="grid gap-3.5">
                    <div className="grid grid-cols-[1fr_130px] gap-3">
                        <Field label="Name" required>
                            <Input
                                value={draft.name}
                                onChange={(e) => setDraft({ ...draft, name: e.target.value })}
                                placeholder="Game stack"
                                required
                            />
                        </Field>
                        <Field label="Icon">
                            <Select value={draft.icon} onValueChange={(v) => setDraft({ ...draft, icon: v })}>
                                <SelectTrigger aria-label="Icon">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    {Object.keys(icons).map((key) => (
                                        <SelectItem key={key} value={key}>
                                            {key}
                                        </SelectItem>
                                    ))}
                                </SelectContent>
                            </Select>
                        </Field>
                    </div>
                    <Field label="Description">
                        <Textarea
                            value={draft.description}
                            onChange={(e) => setDraft({ ...draft, description: e.target.value })}
                            placeholder="What this app is for."
                        />
                    </Field>
                    <Field label="Open URL">
                        <Input
                            value={draft.url}
                            onChange={(e) => setDraft({ ...draft, url: e.target.value })}
                            placeholder="https://files.usrarama.eu.org/"
                            type="url"
                        />
                    </Field>

                    <div>
                        <div className="mb-1.5 flex items-center justify-between">
                            <span className="text-[12px] font-medium text-muted-foreground">Services</span>
                            <span className="text-[10.5px] text-muted-foreground">
                                {draft.service_ids.length} selected
                            </span>
                        </div>
                        <Input
                            value={search}
                            onChange={(e) => setSearch(e.target.value)}
                            aria-label="Filter services by unit or host"
                            placeholder="Filter by unit or host…"
                            className="mb-2 h-8"
                        />
                        <div className="max-h-[260px] overflow-y-auto rounded-lg border border-border">
                            {grouped.length === 0 ? (
                                <p className="px-3 py-4 text-[11.5px] text-muted-foreground">No matching services.</p>
                            ) : (
                                grouped.map(([hostName, rows]) => (
                                    <div key={hostName}>
                                        <div className="sticky top-0 z-10 border-b border-border bg-muted/80 px-3 py-1 text-[11px] font-medium text-muted-foreground backdrop-blur">
                                            {hostName}
                                        </div>
                                        {rows.map((service) => (
                                            <label
                                                key={service.id}
                                                className="flex cursor-pointer items-center gap-2.5 border-b border-border/40 px-3 py-1.5 last:border-0 hover:bg-muted/30"
                                            >
                                                <input
                                                    type="checkbox"
                                                    checked={draft.service_ids.includes(service.id)}
                                                    onChange={() => toggle(service.id)}
                                                    className="size-3.5 accent-[var(--accent)]"
                                                />
                                                <span
                                                    className="min-w-0 flex-1 truncate text-[11.5px]"
                                                    title={service.label}
                                                >
                                                    {service.label}
                                                </span>
                                                <span className="truncate font-mono text-[9.5px] text-muted-foreground">
                                                    {service.name}
                                                </span>
                                            </label>
                                        ))}
                                    </div>
                                ))
                            )}
                        </div>
                    </div>

                    {error ? (
                        <p
                            role="alert"
                            className="rounded-lg border border-danger/20 bg-danger-soft px-3 py-2 text-[11.5px] text-danger-fg"
                        >
                            {error}
                        </p>
                    ) : null}
                </form>
            </Modal>
            {discardModal}
        </>
    );
}
