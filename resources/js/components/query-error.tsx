import { AlertCircle } from 'lucide-react';
import { Button } from '@/components/ui';

export function QueryError({ message, onRetry }: { message?: string; onRetry: () => void }) {
    return (
        <div
            role="alert"
            className="flex flex-col items-center justify-center rounded-xl border border-border bg-card px-6 py-10 text-center"
        >
            <AlertCircle className="mb-3 size-6 text-danger-fg" aria-hidden />
            <p className="text-[13px] font-medium">Couldn’t load this page</p>
            {message ? (
                <p className="mt-1 max-w-sm text-[12px] leading-relaxed text-muted-foreground">{message}</p>
            ) : null}
            <div className="mt-4">
                <Button size="sm" variant="outline" onClick={onRetry}>
                    Try again
                </Button>
            </div>
        </div>
    );
}
