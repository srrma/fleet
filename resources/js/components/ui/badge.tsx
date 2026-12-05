import * as React from 'react';
import { cva } from 'class-variance-authority';
import { cn } from '@/lib/utils';

const badgeVariants = cva(
    'inline-flex items-center gap-1.5 rounded-md border px-1.5 py-0.5 text-[11px] font-medium leading-5',
    {
        variants: {
            tone: {
                up: 'border-accent/25 bg-accent-soft text-accent-fg',
                down: 'border-danger/25 bg-danger-soft text-danger-fg',
                warn: 'border-warn/25 bg-warn-soft text-warn-fg',
                idle: 'border-border bg-muted text-muted-foreground',
                outline: 'border-border bg-transparent text-muted-foreground',
                accent: 'border-accent/30 bg-accent/10 text-accent-fg',
            },
        },
        defaultVariants: { tone: 'idle' },
    },
);

export function Badge({
    tone,
    className,
    ...props
}: React.HTMLAttributes<HTMLSpanElement> & { tone?: 'up' | 'down' | 'warn' | 'idle' | 'outline' | 'accent' }) {
    return <span className={cn(badgeVariants({ tone }), className)} {...props} />;
}

export function StatusDot({
    tone = 'idle',
    pulse = false,
    className,
}: {
    tone?: 'up' | 'down' | 'warn' | 'idle';
    pulse?: boolean;
    className?: string;
}) {
    const color =
        tone === 'up'
            ? 'bg-accent'
            : tone === 'down'
              ? 'bg-danger'
              : tone === 'warn'
                ? 'bg-warn'
                : 'bg-muted-foreground/50';
    return (
        <span
            className={cn('relative inline-flex size-1.5 shrink-0 rounded-full', color, pulse && 'live-dot', className)}
        />
    );
}

export function StatusBadge({ tone, children }: { tone: 'up' | 'down' | 'warn' | 'idle'; children: React.ReactNode }) {
    return (
        <Badge tone={tone}>
            <StatusDot tone={tone} />
            {children}
        </Badge>
    );
}
