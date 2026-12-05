import * as React from 'react';
import { cn } from '@/lib/utils';

export function Field({
    label,
    hint,
    children,
    className,
}: {
    label: string;
    hint?: string;
    children: React.ReactNode;
    className?: string;
}) {
    return (
        <label className={cn('grid gap-1.5', className)}>
            <span className="text-[12px] font-medium text-muted-foreground">{label}</span>
            {children}
            {hint ? <span className="text-[11px] leading-relaxed text-muted-foreground/70">{hint}</span> : null}
        </label>
    );
}
