import { ago } from '@/lib/format';

export function RelTime({ ts, className }: { ts: number | null | undefined; className?: string }) {
    if (!ts) return <span className={className}>never</span>;
    const date = new Date(ts * 1000);
    return (
        <time
            dateTime={date.toISOString()}
            title={date.toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })}
            className={className}
        >
            {ago(ts)}
        </time>
    );
}
