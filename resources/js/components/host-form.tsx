import { useEffect, useRef, useState } from 'react';
import { Loader2 } from 'lucide-react';
import { api, type Host, errorText } from '@/lib/api';
import { Button, Field, Input, Modal, Textarea } from './ui';

type Draft = {
    name: string;
    address: string;
    port: string;
    username: string;
    key_path: string;
    tags: string;
    notes: string;
};

const blank: Draft = { name: '', address: '', port: '22', username: 'root', key_path: '', tags: '', notes: '' };

function makeDraft(host?: Host | null): Draft {
    return host
        ? {
              name: host.name,
              address: host.address,
              port: String(host.port),
              username: host.username,
              key_path: '',
              tags: host.tags.join(', '),
              notes: host.notes,
          }
        : blank;
}

export function HostFormModal({
    open,
    onOpenChange,
    host,
    onSaved,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    host?: Host | null;
    onSaved: () => void;
}) {
    const [draft, setDraft] = useState<Draft>(blank);
    const [error, setError] = useState<string | null>(null);
    const [busy, setBusy] = useState(false);

    const wasOpen = useRef(false);
    const loadedFor = useRef<number | undefined>(undefined);

    useEffect(() => {
        if (!open) {
            wasOpen.current = false;
            return;
        }
        // Only (re)load the draft when the form opens or a different host is
        // edited — background refetches must not wipe in-progress typing...
        if (wasOpen.current && loadedFor.current === host?.id) return;
        wasOpen.current = true;
        loadedFor.current = host?.id;
        setError(null);
        setDraft(makeDraft(host));
    }, [open, host]);

    const set = (key: keyof Draft) => (event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) =>
        setDraft((d) => ({ ...d, [key]: event.target.value }));

    const submit = async (event: React.FormEvent) => {
        event.preventDefault();
        setBusy(true);
        setError(null);
        try {
            const payload = {
                name: draft.name,
                address: draft.address,
                port: Number(draft.port),
                username: draft.username,
                key_path: draft.key_path.trim() || null,
                tags: draft.tags,
                notes: draft.notes,
            };
            if (host) await api.patch(`/api/hosts/${host.id}`, payload);
            else await api.post('/api/hosts', payload);
            onOpenChange(false);
            onSaved();
        } catch (err) {
            setError(errorText(err, 'Could not save host.'));
        } finally {
            setBusy(false);
        }
    };

    const [confirmDiscard, setConfirmDiscard] = useState(false);
    const isDirty = () => JSON.stringify(draft) !== JSON.stringify(makeDraft(host));
    const requestClose = () => {
        if (busy) return;
        if (isDirty()) setConfirmDiscard(true);
        else onOpenChange(false);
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
                            onOpenChange(false);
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
                open={open}
                onOpenChange={(next) => {
                    if (!next) requestClose();
                }}
                title={host ? `Edit ${host.name}` : 'Add host'}
                description="SSH connection and collection details for this host."

                footer={
                    <>
                        <Button onClick={requestClose}>Cancel</Button>
                        <Button variant="primary" form="host-form" type="submit" disabled={busy}>
                            {busy ? <Loader2 className="size-4 animate-spin" /> : null}
                            {host ? 'Save changes' : 'Add host'}
                        </Button>
                    </>
                }
            >
                <form id="host-form" onSubmit={submit} className="grid gap-3.5">
                    <div className="grid grid-cols-2 gap-3">
                        <Field label="Name" required>
                            <Input
                                value={draft.name}
                                onChange={set('name')}
                                placeholder="menoreh"
                                required
                                pattern="[A-Za-z0-9-]+"
                            />
                        </Field>
                        <Field label="SSH user" required>
                            <Input value={draft.username} onChange={set('username')} placeholder="root" required />
                        </Field>
                    </div>
                    <Field label="Address" hint="Tailscale IP, hostname, or public address." required>
                        <Input value={draft.address} onChange={set('address')} placeholder="100.x.y.z" required />
                    </Field>
                    <div className="grid grid-cols-2 gap-3">
                        <Field label="Port" required>
                            <Input
                                value={draft.port}
                                onChange={set('port')}
                                type="number"
                                min={1}
                                max={65535}
                                required
                            />
                        </Field>
                        <Field
                            label="Private key"
                            hint={host ? 'Blank keeps the global key.' : 'Blank uses the fleet SSH key.'}
                        >
                            <Input value={draft.key_path} onChange={set('key_path')} placeholder="~/.ssh/id_ed25519" />
                        </Field>
                    </div>
                    <Field label="Tags">
                        <Input value={draft.tags} onChange={set('tags')} placeholder="vps, production" />
                    </Field>
                    <Field label="Notes">
                        <Textarea value={draft.notes} onChange={set('notes')} />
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
