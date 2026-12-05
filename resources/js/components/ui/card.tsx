import * as React from 'react';
import { cn } from '@/lib/utils';

export function Card({ className, ...props }: React.HTMLAttributes<HTMLDivElement>) {
    return <div className={cn('rounded-xl border border-border bg-card', className)} {...props} />;
}

export function CardHeader({
    title,
    meta,
    actions,
    className,
}: {
    title: React.ReactNode;
    meta?: React.ReactNode;
    actions?: React.ReactNode;
    className?: string;
}) {
    return (
        <div className={cn('flex items-start justify-between gap-4 px-4 py-3.5', className)}>
            <div className="min-w-0">
                <div className="text-[13px] font-medium tracking-[-0.01em]">{title}</div>
                {meta ? <div className="mt-0.5 truncate text-[11.5px] text-muted-foreground">{meta}</div> : null}
            </div>
            {actions ? <div className="flex shrink-0 items-center gap-1.5">{actions}</div> : null}
        </div>
    );
}
