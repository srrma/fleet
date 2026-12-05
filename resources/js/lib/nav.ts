import {
    Activity,
    Bell,
    Boxes,
    LayoutDashboard,
    Radar,
    ScrollText,
    Server,
    Settings,
    Wrench,
    type LucideIcon,
} from 'lucide-react';

export type NavItem = {
    to: string;
    label: string;
    icon: LucideIcon;
    end?: boolean;
};

export const NAV_ITEMS: NavItem[] = [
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
