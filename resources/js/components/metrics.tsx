import { cn } from '@/lib/utils';

export function Meter({
    label,
    value,
    detail,
    className,
}: {
    label: string;
    value: number;
    detail?: string;
    className?: string;
}) {
    const tone = value >= 90 ? 'bg-danger' : value >= 75 ? 'bg-warn' : 'bg-accent';
    return (
        <div className={className}>
            <div className="mb-1 flex items-baseline justify-between gap-2">
                <span className="text-[11px] text-muted-foreground">{label}</span>
                <span className="tabular text-[11px] font-medium">{detail ?? `${Math.round(value)}%`}</span>
            </div>
            <div className="h-[3px] overflow-hidden rounded-full bg-muted">
                <div
                    className={cn('h-full rounded-full transition-[width] duration-500', tone)}
                    style={{ width: `${Math.max(0, Math.min(100, value))}%` }}
                />
            </div>
        </div>
    );
}

export function Stat({
    label,
    value,
    sub,
    icon,
    tone = 'default',
}: {
    label: string;
    value: React.ReactNode;
    sub?: React.ReactNode;
    icon?: React.ReactNode;
    tone?: 'default' | 'danger' | 'accent';
}) {
    return (
        <div className="rounded-xl border border-border bg-card px-4 py-3.5">
            <div className="flex items-center justify-between gap-2">
                <span className="text-[12px] font-medium text-muted-foreground">{label}</span>
                {icon ? (
                    <span
                        className={cn(
                            'text-muted-foreground/50 [&_svg]:size-4',
                            tone === 'danger' && 'text-danger/70',
                            tone === 'accent' && 'text-accent/70',
                        )}
                    >
                        {icon}
                    </span>
                ) : null}
            </div>
            <div
                className={cn(
                    'mt-2 text-[26px] font-semibold leading-none tracking-[-0.03em] tabular',
                    tone === 'danger' && 'text-danger',
                )}
            >
                {value}
            </div>
            {sub ? <div className="mt-2 text-[11.5px] text-muted-foreground">{sub}</div> : null}
        </div>
    );
}

export function SectionHead({ title, meta, action }: { title: string; meta?: string; action?: React.ReactNode }) {
    return (
        <div className="mb-2.5 flex items-end justify-between gap-3">
            <div>
                <h2 className="text-[13px] font-semibold tracking-[-0.01em]">{title}</h2>
                {meta ? <p className="mt-0.5 text-[11px] text-muted-foreground">{meta}</p> : null}
            </div>
            {action}
        </div>
    );
}
