import { useId } from 'react';
import { Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import { cn } from '@/lib/utils';

export function Sparkline({
    values,
    width = 120,
    height = 34,
    tone = 'accent',
    className,
}: {
    values: number[];
    width?: number;
    height?: number;
    tone?: 'accent' | 'danger' | 'warn' | 'muted';
    className?: string;
}) {
    const uid = useId().replace(/:/g, '');
    if (values.length < 2) {
        return <div style={{ width, height }} className={className} aria-hidden />;
    }
    const max = Math.max(...values, 1);
    const min = Math.min(...values, 0);
    const span = max - min || 1;
    const step = width / (values.length - 1);
    const points = values.map((v, i) => {
        const x = i * step;
        const y = height - 3 - ((v - min) / span) * (height - 6);
        return [x, y] as const;
    });
    const line = points.map(([x, y], i) => `${i === 0 ? 'M' : 'L'}${x.toFixed(1)},${y.toFixed(1)}`).join(' ');
    const area = `${line} L${width},${height} L0,${height} Z`;
    const id = `sp-${uid}`;
    const color =
        tone === 'danger'
            ? 'var(--danger)'
            : tone === 'warn'
              ? 'var(--warn)'
              : tone === 'muted'
                ? 'var(--muted-foreground)'
                : 'var(--accent)';
    return (
        <svg
            viewBox={`0 0 ${width} ${height}`}
            className={cn('overflow-visible', className)}
            width={width}
            height={height}
            aria-hidden
        >
            <defs>
                <linearGradient id={id} x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" stopColor={color} stopOpacity={0.22} />
                    <stop offset="100%" stopColor={color} stopOpacity={0} />
                </linearGradient>
            </defs>
            <path d={area} fill={`url(#${id})`} />
            <path d={line} fill="none" stroke={color} strokeWidth={1.4} strokeLinecap="round" strokeLinejoin="round" />
        </svg>
    );
}

export function MetricArea({
    data,
    series,
    height = 200,
    unit = '%',
    domain = [0, 100],
}: {
    data: Array<Record<string, string | number>>;
    series: { key: string; label: string; color: string }[];
    height?: number;
    unit?: string;
    domain?: [number, number];
}) {
    const uid = useId().replace(/:/g, '');
    const last = data[data.length - 1];
    const summary = last
        ? series.map((s) => `${s.label} ${last[s.key]}${unit}`).join(', ') + `, ${data.length} samples`
        : 'No data';
    return (
        <div style={{ height }} className="w-full" role="img" aria-label={summary}>
            <ResponsiveContainer width="100%" height="100%">
                <AreaChart data={data} margin={{ top: 6, right: 8, left: 0, bottom: 0 }}>
                    <defs>
                        {series.map((s) => (
                            <linearGradient key={s.key} id={`${uid}-${s.key}`} x1="0" y1="0" x2="0" y2="1">
                                <stop offset="0%" stopColor={s.color} stopOpacity={0.22} />
                                <stop offset="100%" stopColor={s.color} stopOpacity={0} />
                            </linearGradient>
                        ))}
                    </defs>
                    <CartesianGrid stroke="var(--border)" strokeDasharray="2 4" vertical={false} />
                    <XAxis
                        dataKey="label"
                        tick={{ fill: 'var(--muted-foreground)', fontSize: 10 }}
                        axisLine={false}
                        tickLine={false}
                        minTickGap={40}
                    />
                    <YAxis
                        domain={domain}
                        tick={{ fill: 'var(--muted-foreground)', fontSize: 10 }}
                        axisLine={false}
                        tickLine={false}
                        width={44}
                        tickFormatter={(v: number) => `${Math.round(v)}${unit}`}
                    />
                    <Tooltip
                        contentStyle={{
                            background: 'var(--popover)',
                            border: '1px solid var(--border)',
                            borderRadius: 10,
                            fontSize: 11,
                            color: 'var(--foreground)',
                            boxShadow: '0 12px 30px rgba(0,0,0,.35)',
                        }}
                        labelStyle={{ color: 'var(--muted-foreground)', marginBottom: 4 }}
                    />
                    {series.map((s) => (
                        <Area
                            key={s.key}
                            type="monotone"
                            dataKey={s.key}
                            name={s.label}
                            stroke={s.color}
                            strokeWidth={1.6}
                            fill={`url(#${uid}-${s.key})`}
                            dot={false}
                            isAnimationActive={false}
                        />
                    ))}
                </AreaChart>
            </ResponsiveContainer>
        </div>
    );
}

export function Ring({
    value,
    size = 46,
    label,
    tone = 'accent',
}: {
    value: number;
    size?: number;
    label?: string;
    tone?: 'accent' | 'warn' | 'danger';
}) {
    const color = tone === 'danger' ? 'var(--danger)' : tone === 'warn' ? 'var(--warn)' : 'var(--accent)';
    const clamped = Math.max(0, Math.min(100, value));
    return (
        <div
            className="relative grid shrink-0 place-items-center rounded-full"
            style={{
                width: size,
                height: size,
                background: `conic-gradient(${color} ${clamped * 3.6}deg, var(--muted) 0deg)`,
            }}
        >
            <div className="grid place-items-center rounded-full bg-card" style={{ width: size - 7, height: size - 7 }}>
                <span className="tabular text-[10.5px] font-semibold leading-none">
                    {label ?? `${Math.round(clamped)}`}
                </span>
            </div>
        </div>
    );
}

export function UptimeBars({ samples }: { samples: { ok: number; ts: number }[] }) {
    const recent = samples.slice(-30);
    if (!recent.length) {
        return <div className="h-6 rounded bg-muted" />;
    }
    return (
        <div
            className="grid h-6 items-end gap-[1px]"
            style={{ gridTemplateColumns: `repeat(${recent.length}, minmax(0, 1fr))` }}
            aria-hidden
        >
            {recent.map((s) => (
                <div key={s.ts} className={cn('h-full rounded-[1.5px]', s.ok ? 'bg-accent/55' : 'bg-danger/80')} />
            ))}
        </div>
    );
}
