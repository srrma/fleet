import { useQuery } from '@tanstack/react-query';
import { QueryError } from '@/components/query-error';
import { queryKeys } from '@/lib/query';
import { ScrollText } from 'lucide-react';
import { api } from '@/lib/api';
import { PageHeader } from '@/components/layout';
import { Card, Empty } from '@/components/ui';
import { RelTime } from '@/components/rel-time';

type Entry = {
    id: number;
    ts: number;
    user: string;
    action: string;
    target: string;
    detail: string;
    ip: string | null;
};

export function ActivityPage() {
    const { data, isLoading, isError, error, refetch } = useQuery({
        queryKey: queryKeys.audit,
        queryFn: () => api.get<{ entries: Entry[] }>('/api/audit?limit=200'),
        refetchInterval: 20000,
    });
    const entries = data?.entries ?? [];

    if (isError) {
        return (
            <div>
                <PageHeader title="Activity" />
                <QueryError
                    message={error instanceof Error ? error.message : undefined}
                    onRetry={() => void refetch()}
                />
            </div>
        );
    }

    return (
        <div>
            <PageHeader title="Activity" />
            <Card className="overflow-hidden">
                {isLoading ? (
                    <div className="p-4">
                        <div className="skeleton h-40 rounded-lg" />
                    </div>
                ) : entries.length === 0 ? (
                    <Empty icon={<ScrollText />} title="No activity yet" />
                ) : (
                    <div className="min-w-[680px] overflow-x-auto" tabIndex={0} role="region" aria-label="Activity log">
                        <div className="grid grid-cols-[130px_110px_150px_minmax(160px,1fr)_minmax(160px,1.2fr)_110px] gap-3 border-b border-border bg-muted/25 px-4 py-1.5 text-[11px] font-medium text-muted-foreground">
                            <span>When</span>
                            <span>User</span>
                            <span>Action</span>
                            <span>Target</span>
                            <span>Detail</span>
                            <span>Source</span>
                        </div>
                        {entries.map((entry) => (
                            <div
                                key={entry.id}
                                className="grid grid-cols-[130px_110px_150px_minmax(160px,1fr)_minmax(160px,1.2fr)_110px] items-center gap-3 border-b border-border/60 px-4 py-2 last:border-0 hover:bg-muted/15"
                            >
                                <div className="text-[10.5px] text-muted-foreground">
                                    <RelTime ts={entry.ts} className="tabular" />
                                </div>
                                <span className="truncate text-[11.5px]" title={entry.user}>
                                    {entry.user}
                                </span>
                                <span
                                    className="truncate font-mono text-[10.5px] text-muted-foreground"
                                    title={entry.action}
                                >
                                    {entry.action}
                                </span>
                                <span className="truncate text-[11.5px]" title={entry.target || undefined}>
                                    {entry.target || '—'}
                                </span>
                                <span
                                    className="truncate text-[10.5px] text-muted-foreground"
                                    title={entry.detail || undefined}
                                >
                                    {entry.detail || '—'}
                                </span>
                                <span className="truncate font-mono text-[9.5px] text-muted-foreground">
                                    {entry.ip || '—'}
                                </span>
                            </div>
                        ))}
                    </div>
                )}
            </Card>
        </div>
    );
}
