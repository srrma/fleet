import { useEffect, useMemo, useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Boxes, Radar, Search, Server, SunMoon } from 'lucide-react';
import { NAV_ITEMS } from '@/lib/nav';
import { Modal } from './ui';
import { cn } from '@/lib/utils';

type Command = {
    label: string;
    icon: React.ReactNode;
    run: () => void;
    group: string;
};

export function CommandPalette({
    open,
    onOpenChange,
    onToggleTheme,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    onToggleTheme: () => void;
}) {
    const navigate = useNavigate();
    const [query, setQuery] = useState('');
    const [index, setIndex] = useState(0);
    const inputRef = useRef<HTMLInputElement>(null);

    const commands = useMemo<Command[]>(() => {
        const go = (path: string) => () => {
            void navigate(path);
            onOpenChange(false);
        };
        const pages = NAV_ITEMS.map((item) => {
            const Icon = item.icon;
            return { group: 'Pages', label: item.label, icon: <Icon />, run: go(item.to) };
        });
        return [
            ...pages,
            { group: 'Actions', label: 'Add host', icon: <Server />, run: go('/hosts?add=1') },
            { group: 'Actions', label: 'Add monitor', icon: <Radar />, run: go('/monitors?add=1') },
            { group: 'Actions', label: 'Add app', icon: <Boxes />, run: go('/apps?add=1') },
            {
                group: 'Actions',
                label: 'Toggle theme',
                icon: <SunMoon />,
                run: () => {
                    onToggleTheme();
                    onOpenChange(false);
                },
            },
        ];
    }, [navigate, onOpenChange, onToggleTheme]);

    const filtered = useMemo(() => {
        const q = query.trim().toLowerCase();
        if (!q) return commands;
        return commands.filter((c) => `${c.label} ${c.group}`.toLowerCase().includes(q));
    }, [commands, query]);

    useEffect(() => {
        if (open) {
            setQuery('');
            setIndex(0);
            inputRef.current?.focus();
        }
    }, [open]);

    useEffect(() => {
        setIndex(0);
    }, [query]);

    const itemRefs = useRef(new Map<number, HTMLButtonElement>());
    useEffect(() => {
        itemRefs.current.get(index)?.scrollIntoView({ block: 'nearest' });
    }, [index, filtered.length]);

    const grouped = useMemo(() => {
        const map = new Map<string, { command: Command; position: number }[]>();
        filtered.forEach((command, position) => {
            const list = map.get(command.group) ?? [];
            list.push({ command, position });
            map.set(command.group, list);
        });
        return [...map.entries()];
    }, [filtered]);

    return (
        <Modal open={open} onOpenChange={onOpenChange} title="Search">
            <div className="-mt-1">
                <div className="mb-3 flex items-center gap-2 rounded-lg border border-border bg-input px-3">
                    <Search className="size-3.5 text-muted-foreground" />
                    <input
                        ref={inputRef}
                        value={query}
                        onChange={(e) => setQuery(e.target.value)}
                        onKeyDown={(e) => {
                            if (e.key === 'ArrowDown') {
                                e.preventDefault();
                                setIndex((i) => (filtered.length === 0 ? 0 : (i + 1) % filtered.length));
                            } else if (e.key === 'ArrowUp') {
                                e.preventDefault();
                                setIndex((i) =>
                                    filtered.length === 0 ? 0 : (i - 1 + filtered.length) % filtered.length,
                                );
                            } else if (e.key === 'Enter') {
                                e.preventDefault();
                                filtered[index]?.run();
                            } else if (e.key === 'Escape') {
                                onOpenChange(false);
                            }
                        }}
                        role="combobox"
                        aria-expanded
                        aria-controls="palette-list"
                        aria-activedescendant={filtered[index] ? `palette-item-${index}` : undefined}
                        aria-label="Search pages and actions"
                        placeholder="Search…"
                        className="h-10 w-full bg-transparent text-[13px] outline-none placeholder:text-muted-foreground"
                    />
                    <kbd className="rounded border border-border px-1 py-0.5 font-mono text-[10px] text-muted-foreground">
                        esc
                    </kbd>
                </div>
                <div
                    id="palette-list"
                    role="listbox"
                    aria-label="Commands"
                    className="max-h-[300px] space-y-3 overflow-y-auto pr-1"
                >
                    {grouped.length === 0 ? (
                        <p className="py-6 text-center text-[12px] text-muted-foreground">No matches for “{query}”.</p>
                    ) : (
                        grouped.map(([group, items]) => (
                            <div key={group}>
                                <div className="mb-1 px-1 text-[11px] font-medium text-muted-foreground">{group}</div>
                                <div className="space-y-0.5">
                                    {items.map(({ command, position }) => (
                                        <button
                                            key={command.label}
                                            id={`palette-item-${position}`}
                                            role="option"
                                            aria-selected={index === position}
                                            tabIndex={-1}
                                            ref={(el) => {
                                                if (el) itemRefs.current.set(position, el);
                                                else itemRefs.current.delete(position);
                                            }}
                                            onMouseEnter={() => setIndex(position)}
                                            onClick={command.run}
                                            className={cn(
                                                'flex w-full items-center gap-2.5 rounded-md px-2 py-2 text-left transition-colors',
                                                index === position ? 'bg-muted' : 'hover:bg-muted/60',
                                            )}
                                        >
                                            <span className="grid size-6 place-items-center rounded border border-border bg-card text-muted-foreground [&_svg]:size-3.5">
                                                {command.icon}
                                            </span>
                                            <span className="text-[12.5px] font-medium">{command.label}</span>
                                        </button>
                                    ))}
                                </div>
                            </div>
                        ))
                    )}
                </div>
            </div>
        </Modal>
    );
}
