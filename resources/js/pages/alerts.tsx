import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { QueryError } from '@/components/query-error';
import { queryKeys, useRefresh } from '@/lib/query';
import { Bell, BellRing, Check, Gauge, Loader2, MoreHorizontal, Pencil, Plus, Send, Trash2, X } from 'lucide-react';
import { toast } from 'sonner';
import { api, errorText } from '@/lib/api';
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
    Switch,
} from '@/components/ui';
import { ago } from '@/lib/format';

type Channel = { id: number; name: string; kind: string; config: string; enabled: number };
type Rule = {
    id: number;
    name: string;
    metric: string;
    op: string;
    threshold: number;
    channel_ids: string;
    cooldown_s: number;
    enabled: number;
};
type AlertEvent = {
    id: number;
    rule_id: number | null;
    subject: string;
    message: string;
    ts: number;
    ok: boolean;
    error: string | null;
};

function urlOf(config: string): string {
    try {
        return String((JSON.parse(config) as { url?: string }).url ?? '');
    } catch {
        return '';
    }
}

function hostOf(config: string): string {
    try {
        return new URL(urlOf(config)).host || 'configured';
    } catch {
        return 'configured';
    }
}

function chatIdOf(config: string): string {
    try {
        return String((JSON.parse(config) as { chat_id?: string }).chat_id ?? '');
    } catch {
        return '';
    }
}

export function AlertsPage() {
    const [channelOpen, setChannelOpen] = useState(false);
    const [editingChannel, setEditingChannel] = useState<Channel | null>(null);
    const [ruleOpen, setRuleOpen] = useState(false);
    const [deletingChannel, setDeletingChannel] = useState<Channel | null>(null);
    const [deletingRule, setDeletingRule] = useState<Rule | null>(null);
    const [removing, setRemoving] = useState(false);
    const [testing, setTesting] = useState<number | null>(null);

    const {
        data: channelsData,
        isLoading: channelsLoading,
        isError: channelsError,
        error: channelsQueryError,
        refetch: refetchChannels,
    } = useQuery({
        queryKey: queryKeys.channels,
        queryFn: () => api.get<{ channels: Channel[] }>('/api/alerts/channels'),
        refetchInterval: 30000,
    });
    const {
        data: rulesData,
        isLoading: rulesLoading,
        isError: rulesError,
        error: rulesQueryError,
        refetch: refetchRules,
    } = useQuery({
        queryKey: queryKeys.rules,
        queryFn: () => api.get<{ rules: Rule[] }>('/api/alerts/rules'),
        refetchInterval: 30000,
    });
    const {
        data: eventsData,
        isLoading: eventsLoading,
        isError: eventsError,
        error: eventsQueryError,
        refetch: refetchEvents,
    } = useQuery({
        queryKey: queryKeys.alertEvents,
        queryFn: () => api.get<{ events: AlertEvent[] }>('/api/alerts/events?limit=25'),
        refetchInterval: 30000,
    });

    const refresh = useRefresh([queryKeys.channels, queryKeys.rules, queryKeys.alertEvents]);

    const test = async (channel: Channel) => {
        setTesting(channel.id);
        const id = toast.loading(`Sending test to ${channel.name}…`);
        try {
            const result = await api.post<{ ok: boolean; error?: string }>(`/api/alerts/channels/${channel.id}/test`);
            if (result.ok) toast.success('Test delivered', { id });
            else toast.error(result.error ?? 'Delivery failed', { id });
            refresh();
        } catch (err) {
            toast.error(errorText(err, 'Delivery failed'), { id });
        } finally {
            setTesting(null);
        }
    };

    const removeChannel = async () => {
        if (!deletingChannel) return;
        setRemoving(true);
        try {
            await api.del(`/api/alerts/channels/${deletingChannel.id}`);
            toast.success('Channel deleted');
            setDeletingChannel(null);
            refresh();
        } catch (err) {
            toast.error(errorText(err, 'Could not delete.'));
        } finally {
            setRemoving(false);
        }
    };

    const toggleRule = async (rule: Rule, enabled: boolean) => {
        try {
            await api.patch(`/api/alerts/rules/${rule.id}`, { enabled });
            refresh();
        } catch (err) {
            toast.error(errorText(err, 'Update failed'));
        }
    };

    const deleteRule = async () => {
        if (!deletingRule) return;
        setRemoving(true);
        try {
            await api.del(`/api/alerts/rules/${deletingRule.id}`);
            toast.success('Rule deleted');
            setDeletingRule(null);
            refresh();
        } catch (err) {
            toast.error(errorText(err, 'Could not delete.'));
        } finally {
            setRemoving(false);
        }
    };

    const channels = channelsData?.channels ?? [];
    const rules = rulesData?.rules ?? [];
    const events = eventsData?.events ?? [];

    const queryError = channelsError
        ? channelsQueryError
        : rulesError
          ? rulesQueryError
          : eventsError
            ? eventsQueryError
            : null;
    const anyLoading = channelsLoading || rulesLoading || eventsLoading;
    const retryAll = () => {
        void refetchChannels();
        void refetchRules();
        void refetchEvents();
    };

    if (queryError) {
        return (
            <div>
                <PageHeader title="Alerts" />
                <QueryError message={queryError instanceof Error ? queryError.message : undefined} onRetry={retryAll} />
            </div>
        );
    }

    if (anyLoading) {
        return (
            <div>
                <PageHeader title="Alerts" />
                <div className="space-y-3">
                    <div className="skeleton h-28 rounded-xl" />
                    <div className="skeleton h-28 rounded-xl" />
                    <div className="skeleton h-40 rounded-xl" />
                </div>
            </div>
        );
    }

    return (
        <div>
            <PageHeader
                title="Alerts"

                actions={
                    <Button
                        variant="primary"
                        size="sm"
                        onClick={() => {
                            setEditingChannel(null);
                            setChannelOpen(true);
                        }}
                    >
                        <Plus className="size-3.5" /> Add channel
                    </Button>
                }
            />

            <div className="mb-2.5 flex items-end justify-between">
                <div>
                    <h2 className="text-[13px] font-semibold">Channels</h2>
                </div>
            </div>

            {channels.length === 0 ? (
                <Card>
                    <Empty
                        icon={<Bell />}
                        title="No alert channels"
                        body="Incidents stay in Fleet until a channel is added."
                        action={
                            <Button variant="primary" size="sm" onClick={() => setChannelOpen(true)}>
                                <Plus className="size-3.5" /> Add channel
                            </Button>
                        }
                    />
                </Card>
            ) : (
                <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                    {channels.map((channel) => (
                        <Card key={channel.id} className="p-3.5">
                            <div className="flex items-start gap-2">
                                <span className="grid size-7 place-items-center rounded-lg border border-border bg-muted/40 text-muted-foreground">
                                    <BellRing className="size-3.5" />
                                </span>
                                <div className="min-w-0 flex-1">
                                    <div className="flex items-center gap-1.5">
                                        <span className="truncate text-[12px] font-medium" title={channel.name}>
                                            {channel.name}
                                        </span>
                                        <Badge tone="outline">{channel.kind}</Badge>
                                    </div>
                                    <div className="mt-0.5 truncate font-mono text-[9.5px] text-muted-foreground">
                                        {hostOf(channel.config)}
                                    </div>
                                </div>
                                <DropdownMenu>
                                    <DropdownMenuTrigger asChild>
                                        <Button variant="ghost" size="icon" aria-label={`Actions for ${channel.name}`}>
                                            <MoreHorizontal className="size-4" />
                                        </Button>
                                    </DropdownMenuTrigger>
                                    <MenuContent>
                                        <MenuItem onSelect={() => test(channel)}>
                                            <Send /> Send test
                                        </MenuItem>
                                        <MenuItem
                                            onSelect={() => {
                                                setEditingChannel(channel);
                                                setChannelOpen(true);
                                            }}
                                        >
                                            <Pencil /> Edit
                                        </MenuItem>
                                        <MenuSeparator />
                                        <MenuItem danger onSelect={() => setDeletingChannel(channel)}>
                                            <Trash2 /> Delete
                                        </MenuItem>
                                    </MenuContent>
                                </DropdownMenu>
                            </div>
                            <div className="mt-3 flex items-center justify-between">
                                <Badge tone={channel.enabled ? 'up' : 'idle'}>
                                    {channel.enabled ? 'Enabled' : 'Disabled'}
                                </Badge>
                                <Button
                                    size="sm"
                                    variant="ghost"
                                    onClick={() => test(channel)}
                                    disabled={testing === channel.id}
                                >
                                    {testing === channel.id ? (
                                        <Loader2 className="size-3.5 animate-spin" />
                                    ) : (
                                        <Send className="size-3.5" />
                                    )}
                                    Test
                                </Button>
                            </div>
                        </Card>
                    ))}
                </div>
            )}

            <div className="mb-2.5 mt-6 flex items-end justify-between">
                <div>
                    <h2 className="text-[13px] font-semibold">Threshold rules</h2>
                </div>
                <Button size="sm" onClick={() => setRuleOpen(true)}>
                    <Plus className="size-3.5" /> Add rule
                </Button>
            </div>

            <Card className="overflow-hidden">
                {rules.length === 0 ? (
                    <Empty icon={<Gauge />} title="No threshold rules" body="Set a limit for CPU, memory or disk." />
                ) : (
                    <div className="min-w-[620px] overflow-x-auto">
                        <div className="grid grid-cols-[minmax(180px,1.4fr)_90px_140px_100px_60px_36px] gap-3 border-b border-border bg-muted/25 px-4 py-1.5 text-[11px] font-medium text-muted-foreground">
                            <span>Rule</span>
                            <span>Metric</span>
                            <span>Condition</span>
                            <span>Cooldown</span>
                            <span>On</span>
                            <span />
                        </div>
                        {rules.map((rule) => (
                            <div
                                key={rule.id}
                                className="grid grid-cols-[minmax(180px,1.4fr)_90px_140px_100px_60px_36px] items-center gap-3 border-b border-border/60 px-4 py-2 last:border-0"
                            >
                                <span className="truncate text-[12px]" title={rule.name}>
                                    {rule.name}
                                </span>
                                <span className="font-mono text-[10.5px] text-muted-foreground">{rule.metric}</span>
                                <span className="tabular text-[11.5px]">
                                    {rule.op} {rule.threshold}%
                                </span>
                                <span className="text-[10.5px] text-muted-foreground">
                                    {Math.round(rule.cooldown_s / 60)} min
                                </span>
                                <Switch
                                    checked={!!rule.enabled}
                                    onCheckedChange={(v) => toggleRule(rule, v)}
                                    aria-label={`Enable ${rule.name}`}
                                />
                                <DropdownMenu>
                                    <DropdownMenuTrigger asChild>
                                        <Button variant="ghost" size="icon" aria-label={`Actions for ${rule.name}`}>
                                            <MoreHorizontal className="size-4" />
                                        </Button>
                                    </DropdownMenuTrigger>
                                    <MenuContent>
                                        <MenuItem danger onSelect={() => setDeletingRule(rule)}>
                                            <Trash2 /> Delete rule
                                        </MenuItem>
                                    </MenuContent>
                                </DropdownMenu>
                            </div>
                        ))}
                    </div>
                )}
            </Card>

            <div className="mb-2.5 mt-6 flex items-end justify-between">
                <div>
                    <h2 className="text-[12px] font-semibold">Delivery log</h2>
                </div>
            </div>
            <Card className="overflow-hidden">
                {events.length === 0 ? (
                    <Empty
                        icon={<Send />}
                        title="Nothing sent yet"
                        body="Test deliveries and incident alerts appear here."
                    />
                ) : (
                    events.map((event) => (
                        <div
                            key={event.id}
                            className="flex items-center gap-3 border-b border-border/60 px-4 py-2 text-[11px] last:border-0"
                        >
                            <span className={event.ok ? 'text-accent' : 'text-danger'}>
                                {event.ok ? <Check className="size-3.5" /> : <X className="size-3.5" />}
                            </span>
                            <span className="min-w-0 flex-1 truncate" title={event.message}>
                                {event.message}
                            </span>
                            <span className="hidden text-[10px] text-muted-foreground sm:inline">{event.subject}</span>
                            <span className="text-[10px] text-muted-foreground">{ago(event.ts)}</span>
                        </div>
                    ))
                )}
            </Card>

            {channelOpen ? (
                <ChannelModal
                    channel={editingChannel}
                    onClose={() => setChannelOpen(false)}
                    onSaved={() => {
                        setChannelOpen(false);
                        refresh();
                    }}
                />
            ) : null}

            {ruleOpen ? (
                <RuleModal
                    onClose={() => setRuleOpen(false)}
                    onSaved={() => {
                        setRuleOpen(false);
                        refresh();
                    }}
                />
            ) : null}

            <Modal
                open={!!deletingChannel}
                onOpenChange={(open) => !open && setDeletingChannel(null)}
                title={`Delete ${deletingChannel?.name ?? 'channel'}?`}
                description="Incidents stop being delivered here."
                footer={
                    <>
                        <Button onClick={() => setDeletingChannel(null)}>Cancel</Button>
                        <Button variant="danger" onClick={removeChannel} disabled={removing}>
                            {removing ? <Loader2 className="size-3.5 animate-spin" /> : <Trash2 className="size-3.5" />}{' '}
                            Delete
                        </Button>
                    </>
                }
            >
                <p className="text-[12px] text-muted-foreground">The delivery log keeps its history.</p>
            </Modal>

            <Modal
                open={!!deletingRule}
                onOpenChange={(open) => !open && setDeletingRule(null)}
                title={`Delete ${deletingRule?.name ?? 'rule'}?`}
                description="This rule stops firing immediately."
                footer={
                    <>
                        <Button onClick={() => setDeletingRule(null)}>Cancel</Button>
                        <Button variant="danger" onClick={deleteRule} disabled={removing}>
                            {removing ? <Loader2 className="size-3.5 animate-spin" /> : <Trash2 className="size-3.5" />}{' '}
                            Delete rule
                        </Button>
                    </>
                }
            >
                <p className="text-[12px] text-muted-foreground">
                    Host alerts from this rule stop until you recreate it.
                </p>
            </Modal>
        </div>
    );
}

function ChannelModal({
    channel,
    onClose,
    onSaved,
}: {
    channel: Channel | null;
    onClose: () => void;
    onSaved: () => void;
}) {
    const [name, setName] = useState(channel?.name ?? '');
    const [kind, setKind] = useState(channel?.kind ?? 'discord');
    const [url, setUrl] = useState(channel ? urlOf(channel.config) : '');
    const [chatId, setChatId] = useState(channel ? chatIdOf(channel.config) : '');
    const [enabled, setEnabled] = useState(channel ? !!channel.enabled : true);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState<string | null>(null);

    const hints: Record<string, string> = {
        discord: 'Discord webhook URL (Server settings → Integrations).',
        ntfy: 'Topic URL, e.g. https://ntfy.sh/fleet-alerts.',
        slack: 'Slack incoming webhook URL.',
        telegram: 'Bot API URL, e.g. https://api.telegram.org/bot<token>/sendMessage (create a bot via @BotFather).',
        webhook: 'HTTPS endpoint that accepts a JSON POST.',
    };

    const submit = async (event: React.FormEvent) => {
        event.preventDefault();
        setBusy(true);
        setError(null);
        try {
            const payload = { name, kind, config: kind === 'telegram' ? { url, chat_id: chatId } : { url }, enabled };
            if (channel) await api.patch(`/api/alerts/channels/${channel.id}`, payload);
            else await api.post('/api/alerts/channels', payload);
            toast.success(channel ? 'Channel updated' : 'Channel added');
            onSaved();
        } catch (err) {
            setError(errorText(err, 'Could not save channel'));
        } finally {
            setBusy(false);
        }
    };

    const [initialSnapshot] = useState(() => JSON.stringify([name, kind, url, chatId, enabled]));
    const [confirmDiscard, setConfirmDiscard] = useState(false);
    const isDirty = () => JSON.stringify([name, kind, url, chatId, enabled]) !== initialSnapshot;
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
                title={channel ? 'Edit channel' : 'Add alert channel'}
                description="Where incidents and threshold alerts are delivered."
                footer={
                    <>
                        <Button onClick={requestClose}>Cancel</Button>
                        <Button variant="primary" form="channel-form" type="submit" disabled={busy}>
                            {busy ? <Loader2 className="size-4 animate-spin" /> : null}{' '}
                            {channel ? 'Save changes' : 'Add channel'}
                        </Button>
                    </>
                }
            >
                <form id="channel-form" onSubmit={submit} className="grid gap-3.5">
                    <div className="grid grid-cols-[1fr_130px] gap-3">
                        <Field label="Name" required>
                            <Input
                                value={name}
                                onChange={(e) => setName(e.target.value)}
                                placeholder="Ops Discord"
                                required
                            />
                        </Field>
                        <Field label="Kind">
                            <Select value={kind} onValueChange={setKind}>
                                <SelectTrigger aria-label="Channel type">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    {['discord', 'ntfy', 'slack', 'telegram', 'webhook'].map((k) => (
                                        <SelectItem key={k} value={k}>
                                            {k}
                                        </SelectItem>
                                    ))}
                                </SelectContent>
                            </Select>
                        </Field>
                    </div>
                    <Field label={kind === 'ntfy' ? 'Topic URL' : 'Webhook URL'} hint={hints[kind]} required>
                        <Input
                            value={url}
                            onChange={(e) => setUrl(e.target.value)}
                            placeholder="https://…"
                            required
                            type="password"
                            autoComplete="off"
                        />
                    </Field>
                    {kind === 'telegram' ? (
                        <Field label="Chat ID" hint="Your numeric Telegram chat ID (ask @userinfobot).">
                            <Input
                                value={chatId}
                                onChange={(e) => setChatId(e.target.value)}
                                placeholder="123456789"
                                required
                            />
                        </Field>
                    ) : null}
                    <div className="flex items-center justify-between rounded-lg border border-border px-3 py-2">
                        <div>
                            <div className="text-[12px] font-medium">Enabled</div>
                            <div className="text-[10.5px] text-muted-foreground">
                                Disabled channels keep their config.
                            </div>
                        </div>
                        <Switch aria-label="Enabled" checked={enabled} onCheckedChange={setEnabled} />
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

function RuleModal({ onClose, onSaved }: { onClose: () => void; onSaved: () => void }) {
    const [name, setName] = useState('');
    const [metric, setMetric] = useState('cpu_pct');
    const [op, setOp] = useState('>');
    const [threshold, setThreshold] = useState('90');
    const [cooldown, setCooldown] = useState('5');
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState<string | null>(null);

    const submit = async (event: React.FormEvent) => {
        event.preventDefault();
        setBusy(true);
        setError(null);
        try {
            await api.post('/api/alerts/rules', {
                name,
                metric,
                op,
                threshold: Number(threshold),
                cooldown_s: Number(cooldown) * 60,
                channel_ids: '',
                enabled: true,
            });
            toast.success('Rule added');
            onSaved();
        } catch (err) {
            setError(errorText(err, 'Could not save rule'));
        } finally {
            setBusy(false);
        }
    };

    const [initialSnapshot] = useState(() => JSON.stringify([name, metric, op, threshold, cooldown]));
    const [confirmDiscard, setConfirmDiscard] = useState(false);
    const isDirty = () => JSON.stringify([name, metric, op, threshold, cooldown]) !== initialSnapshot;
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
                title="Add threshold rule"
                description="Fire when a host metric crosses the limit."
                footer={
                    <>
                        <Button onClick={requestClose}>Cancel</Button>
                        <Button variant="primary" form="rule-form" type="submit" disabled={busy}>
                            {busy ? <Loader2 className="size-4 animate-spin" /> : null} Add rule
                        </Button>
                    </>
                }
            >
                <form id="rule-form" onSubmit={submit} className="grid gap-3.5">
                    <Field label="Name" required>
                        <Input
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            placeholder="CPU pressure"
                            required
                        />
                    </Field>
                    <div className="grid grid-cols-[1fr_70px_90px] gap-2">
                        <Field label="Metric" required>
                            <Select value={metric} onValueChange={setMetric}>
                                <SelectTrigger aria-label="Metric">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    <SelectItem value="cpu_pct">CPU %</SelectItem>
                                    <SelectItem value="mem_pct">Memory %</SelectItem>
                                    <SelectItem value="disk_pct">Disk %</SelectItem>
                                </SelectContent>
                            </Select>
                        </Field>
                        <Field label="Comparison">
                            <Select value={op} onValueChange={setOp}>
                                <SelectTrigger aria-label="Comparison">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    {['>', '<', '=='].map((o) => (
                                        <SelectItem key={o} value={o}>
                                            {o}
                                        </SelectItem>
                                    ))}
                                </SelectContent>
                            </Select>
                        </Field>
                        <Field label="Value" required>
                            <Input
                                type="number"
                                min={0}
                                max={100}
                                value={threshold}
                                onChange={(e) => setThreshold(e.target.value)}
                            />
                        </Field>
                    </div>
                    <Field label="Cooldown (minutes)" hint="Minimum gap between notifications for the same host.">
                        <Input
                            type="number"
                            min={1}
                            max={1440}
                            value={cooldown}
                            onChange={(e) => setCooldown(e.target.value)}
                        />
                    </Field>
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
