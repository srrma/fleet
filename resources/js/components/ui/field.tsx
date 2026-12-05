import * as React from 'react';
import { cn } from '@/lib/utils';

export function Field({
    label,
    hint,
    required,
    children,
    className,
}: {
    label: string;
    hint?: string;
    required?: boolean;
    children: React.ReactNode;
    className?: string;
}) {
    return (
        <label className={cn('grid gap-1.5', className)}>
            <span className="text-[12px] font-medium text-muted-foreground">
                {label}
                {required ? (
                    <>
                        <span aria-hidden="true" className="text-danger-fg">
                            {' '}
                            *
                        </span>
                        <span className="sr-only"> (required)</span>
                    </>
                ) : null}
            </span>
            {children}
            {hint ? <span className="text-[11px] leading-relaxed text-muted-foreground">{hint}</span> : null}
        </label>
    );
}
