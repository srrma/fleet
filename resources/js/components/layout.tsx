import { useEffect, useRef, useState } from 'react';
import { NavLink, useLocation, useNavigate } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
    Activity,
    Bell,
    Boxes,
    ChevronsUpDown,
    Command,
    LayoutDashboard,
    LogOut,
    Menu,
    Moon,
    Radar,
    ScrollText,
    Search,
    Server,
    Settings,
    Sun,
    Wrench,
    X,
} from 'lucide-react';
import { api, type Incident, type Overview } from '@/lib/api';
import { countLabel } from '@/lib/format';
import { cn } from '@/lib/utils';
import { useTheme } from './theme';
import { useLive } from '@/lib/live';
import { Button, DropdownMenu, MenuContent, MenuItem, MenuSeparator, StatusDot, TooltipProvider, Tip } from './ui';
import { CommandPalette } from './command';

const nav = [
    { to: '/', label: 'Overview', icon: LayoutDashboard, end: true },
    { to: '/hosts', label: 'Hosts', icon: Server },
    { to: '/services', label: 'Services', icon: Wrench },
    { to: '/apps', label: 'Apps', icon: Boxes },
    { to: '/monitors', label: 'Monitors', icon: Radar },
    { to: '/incidents', label: 'Incidents', icon: Activity },
    { to: '/alerts', label: 'Alerts', icon: Bell },
    { to: '/activity', label: 'Activity', icon: ScrollText },
    { to: '/settings', label: 'Settings', icon: Settings },
];

export function PageHeader({
    title,
    description,
    actions,
}: {
    title: string;
    description?: string;
    actions?: React.ReactNode;
}) {
    return (
        <div className="mb-5 flex flex-wrap items-start justify-between gap-3">
            <div>
                <h1 className="text-[20px] font-semibold tracking-[-0.02em]">{title}</h1>
                {description ? (
                    <p className="mt-1 text-[12.5px] leading-relaxed text-muted-foreground">{description}</p>
                ) : null}
            </div>
            {actions ? <div className="flex items-center gap-2">{actions}</div> : null}
        </div>
    );
}

export function Shell({
    user,
    onLogout,
    children,
}: {
    user: { username: string };
    onLogout: () => void;
    children: React.ReactNode;
}) {
    const { theme, toggle } = useTheme();
    const [paletteOpen, setPaletteOpen] = useState(false);
    const [mobileOpen, setMobileOpen] = useState(false);
    const mobileRef = useRef<HTMLDivElement>(null);
    const mobileTriggerRef = useRef<HTMLButtonElement>(null);
    const location = useLocation();
    const navigate = useNavigate();

    useLive();

    const { data: incidents } = useQuery({
        queryKey: ['incidents', 'open'],
        queryFn: () => api.get<{ incidents: Incident[] }>('/api/incidents?state=open&limit=50'),
        refetchInterval: 30000,
    });

    const { data: overview } = useQuery({
        queryKey: ['overview'],
        queryFn: () => api.get<Overview>('/api/overview'),
        refetchInterval: 30000,
    });

    useEffect(() => {
        setMobileOpen(false);
    }, [location.pathname]);

    const closeMobile = () => {
        setMobileOpen(false);
        requestAnimationFrame(() => mobileTriggerRef.current?.focus());
    };

    useEffect(() => {
        if (!mobileOpen) return;
        const root = mobileRef.current;
        const overflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        const selector =
            'a[href],button:not([disabled]),input:not([disabled]),select:not([disabled]),[tabindex]:not([tabindex="-1"])';
        const focusables = () =>
            Array.from(root?.querySelectorAll<HTMLElement>(selector) ?? []).filter((el) => el.offsetParent !== null);
        const timer = window.setTimeout(() => focusables()[0]?.focus(), 20);
        const onKey = (event: KeyboardEvent) => {
            if (event.key === 'Escape') {
                event.preventDefault();
                closeMobile();
                return;
            }
            if (event.key !== 'Tab' || !root) return;
            const items = focusables();
            if (!items.length) return;
            const first = items[0];
            const last = items[items.length - 1];
            if (event.shiftKey && (document.activeElement === first || !root.contains(document.activeElement))) {
                event.preventDefault();
                last.focus();
            } else if (!event.shiftKey && (document.activeElement === last || !root.contains(document.activeElement))) {
                event.preventDefault();
                first.focus();
            }
        };
        document.addEventListener('keydown', onKey);
        return () => {
            document.removeEventListener('keydown', onKey);
            window.clearTimeout(timer);
            document.body.style.overflow = overflow;
        };
    }, [mobileOpen]);

    useEffect(() => {
        const active = nav.find((item) =>
            item.end
                ? location.pathname === item.to
                : location.pathname === item.to || location.pathname.startsWith(`${item.to}/`),
        );
        document.title = active && active.to !== '/' ? `${active.label} · Fleet` : 'Fleet';
    }, [location.pathname]);

    useEffect(() => {
        const onKey = (event: KeyboardEvent) => {
            if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
                event.preventDefault();
                setPaletteOpen((open) => !open);
            }
        };
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    }, []);

    const openIncidents = incidents?.incidents.length ?? 0;
    const hosts = overview?.hosts.length ?? 0;
    const hostsDown = overview?.hosts.filter((h) => h.status === 'down').length ?? 0;

    const sidebar = (
        <div className="flex h-full flex-col">
            <div className="flex h-14 items-center gap-2.5 px-4">
                <div className="grid size-7 place-items-center rounded-lg border border-border bg-card">
                    <span className="size-2 rounded-sm bg-accent" />
                </div>
                <div className="text-[13px] font-semibold tracking-[-0.01em]">Fleet</div>
                <button
                    onClick={closeMobile}
                    className="ml-auto rounded-md p-1 text-muted-foreground md:hidden"
                    aria-label="Close navigation"
                >
                    <X className="size-4" />
                </button>
            </div>

            <div className="px-2.5 pb-3">
                <button
                    onClick={() => setPaletteOpen(true)}
                    className="flex h-8 w-full items-center gap-2 rounded-lg border border-border bg-card px-2.5 text-[12px] text-muted-foreground transition-colors hover:bg-muted"
                >
                    <Search className="size-3.5" />
                    <span className="flex-1 text-left">Search</span>
                    <kbd className="flex items-center gap-0.5 rounded border border-border bg-muted px-1 py-0.5 font-mono text-[10px]">
                        <Command className="size-2.5" />K
                    </kbd>
                </button>
            </div>

            <nav className="flex-1 space-y-0.5 overflow-y-auto px-2.5 pb-4">
                {nav.map((item) => {
                    const Icon = item.icon;
                    const isActive = item.end
                        ? location.pathname === item.to
                        : location.pathname === item.to || location.pathname.startsWith(`${item.to}/`);
                    return (
                        <div key={item.to}>
                            {item.to === '/settings' ? <div className="my-2 h-px bg-border" /> : null}
                            <NavLink
                                to={item.to}
                                end={item.end}
                                className={cn(
                                    'group flex h-8 items-center gap-2.5 rounded-lg px-2 text-[12.5px] transition-colors',
                                    isActive
                                        ? 'bg-muted text-foreground'
                                        : 'text-muted-foreground hover:bg-muted/60 hover:text-foreground',
                                )}
                            >
                                <Icon
                                    className={cn('size-3.5', isActive ? 'text-foreground' : 'text-muted-foreground')}
                                />
                                <span className="flex-1">{item.label}</span>
                                {item.to === '/incidents' && openIncidents > 0 ? (
                                    <span className="rounded bg-danger-soft px-1.5 text-[10px] font-medium text-danger">
                                        {openIncidents}
                                    </span>
                                ) : null}
                            </NavLink>
                        </div>
                    );
                })}
            </nav>

            <div className="border-t border-border p-2.5">
                <div className="mb-2 flex items-center gap-2 rounded-lg bg-muted/40 px-2 py-1.5 text-[11px] text-muted-foreground">
                    <StatusDot tone={hostsDown > 0 ? 'down' : 'up'} pulse={hostsDown === 0} />
                    {hostsDown > 0
                        ? `${hostsDown} of ${countLabel(hosts, 'host')} down`
                        : hosts
                          ? `${countLabel(hosts, 'host')} up`
                          : 'No hosts'}
                </div>
                <DropdownMenu>
                    <button className="flex w-full items-center gap-2 rounded-lg px-1.5 py-1.5 transition-colors hover:bg-muted">
                        <span className="grid size-6 place-items-center rounded-md bg-accent-soft text-[11px] font-semibold text-accent">
                            {user.username.slice(0, 1).toUpperCase()}
                        </span>
                        <span className="min-w-0 flex-1 truncate text-left text-[12px] font-medium">
                            {user.username}
                        </span>
                        <ChevronsUpDown className="size-3.5 text-muted-foreground" />
                    </button>
                    <MenuContent align="start">
                        <MenuItem onSelect={() => navigate('/settings')}>
                            <Settings /> Settings
                        </MenuItem>
                        <MenuItem onSelect={toggle}>
                            {theme === 'dark' ? <Sun /> : <Moon />} {theme === 'dark' ? 'Light' : 'Dark'} mode
                        </MenuItem>
                        <MenuSeparator />
                        <MenuItem danger onSelect={onLogout}>
                            <LogOut /> Sign out
                        </MenuItem>
                    </MenuContent>
                </DropdownMenu>
            </div>
        </div>
    );

    return (
        <TooltipProvider>
            <div className="min-h-dvh bg-background">
                <a
                    href="#main"
                    className="sr-only rounded-lg bg-card px-3 py-2 text-[12px] text-foreground focus:not-sr-only focus:fixed focus:left-3 focus:top-3 focus:z-50 focus:ring-2 focus:ring-ring"
                >
                    Skip to content
                </a>
                <aside className="fixed inset-y-0 left-0 z-30 hidden w-[232px] border-r border-border bg-background md:block">
                    {sidebar}
                </aside>

                <div className="md:pl-[232px]">
                    <header className="sticky top-0 z-20 flex h-12 items-center px-4 md:px-7">
                        <button
                            ref={mobileTriggerRef}
                            onClick={() => setMobileOpen(true)}
                            className="rounded-md p-1.5 text-muted-foreground md:hidden"
                            aria-label="Open navigation"
                            aria-expanded={mobileOpen}
                            aria-controls="mobile-nav"
                        >
                            <Menu className="size-4" />
                        </button>
                        <div className="ml-auto flex items-center gap-1.5">
                            <span className="mr-1 hidden items-center gap-1.5 text-[11px] text-muted-foreground sm:flex">
                                <StatusDot tone="up" pulse />
                                Live
                            </span>
                            <Tip label={theme === 'dark' ? 'Light mode' : 'Dark mode'}>
                                <Button variant="ghost" size="icon" onClick={toggle} aria-label="Toggle theme">
                                    {theme === 'dark' ? <Sun className="size-4" /> : <Moon className="size-4" />}
                                </Button>
                            </Tip>
                            <Tip label="Search">
                                <Button
                                    variant="ghost"
                                    size="icon"
                                    onClick={() => setPaletteOpen(true)}
                                    aria-label="Search"
                                >
                                    <Command className="size-4" />
                                </Button>
                            </Tip>
                        </div>
                    </header>

                    <main
                        id="main"
                        tabIndex={-1}
                        className="mx-auto w-full max-w-[1280px] px-4 pb-8 focus:outline-none md:px-7 md:pt-2"
                    >
                        {children}
                    </main>
                </div>

                {mobileOpen ? (
                    <div
                        id="mobile-nav"
                        ref={mobileRef}
                        role="dialog"
                        aria-modal="true"
                        aria-label="Navigation"
                        className="fixed inset-0 z-40 md:hidden"
                    >
                        <div className="absolute inset-0 bg-black/55 backdrop-blur-[2px]" onClick={closeMobile} />
                        <aside className="absolute inset-y-0 left-0 w-[260px] border-r border-border bg-background shadow-2xl">
                            {sidebar}
                        </aside>
                    </div>
                ) : null}

                <CommandPalette open={paletteOpen} onOpenChange={setPaletteOpen} onToggleTheme={toggle} />
            </div>
        </TooltipProvider>
    );
}
