import * as React from 'react';
import * as DropdownMenuPrimitive from '@radix-ui/react-dropdown-menu';
import { cn } from '@/lib/utils';

export const DropdownMenu = DropdownMenuPrimitive.Root;
export const DropdownMenuTrigger = DropdownMenuPrimitive.Trigger;

export function MenuContent({ children, align = 'end' }: { children: React.ReactNode; align?: 'start' | 'end' }) {
    return (
        <DropdownMenuPrimitive.Portal>
            <DropdownMenuPrimitive.Content
                align={align}
                sideOffset={6}
                className="z-50 min-w-[180px] overflow-hidden rounded-lg border border-border bg-popover p-1 shadow-xl shadow-black/25"
            >
                {children}
            </DropdownMenuPrimitive.Content>
        </DropdownMenuPrimitive.Portal>
    );
}

export function MenuItem({
    children,
    onSelect,
    danger,
    disabled,
}: {
    children: React.ReactNode;
    onSelect?: () => void;
    danger?: boolean;
    disabled?: boolean;
}) {
    return (
        <DropdownMenuPrimitive.Item
            disabled={disabled}
            onSelect={onSelect}
            className={cn(
                'flex cursor-default select-none items-center gap-2 rounded-md px-2 py-1.5 text-[12.5px] outline-none transition-colors data-[highlighted]:bg-muted data-[disabled]:opacity-40 [&_svg]:size-3.5',
                danger && 'text-danger data-[highlighted]:bg-danger-soft',
            )}
        >
            {children}
        </DropdownMenuPrimitive.Item>
    );
}

export function MenuSeparator() {
    return <DropdownMenuPrimitive.Separator className="my-1 h-px bg-border" />;
}
