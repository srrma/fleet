import * as React from 'react';

export function Empty({
    icon,
    title,
    body,
    action,
}: {
    icon?: React.ReactNode;
    title: string;
    body?: string;
    action?: React.ReactNode;
}) {
    return (
        <div className="flex flex-col items-center justify-center px-6 py-9 text-center">
            {icon ? <div className="mb-3 text-muted-foreground/50 [&_svg]:size-6">{icon}</div> : null}
            <p className="text-[13px] font-medium">{title}</p>
            {body ? <p className="mt-1 max-w-sm text-[12px] leading-relaxed text-muted-foreground">{body}</p> : null}
            {action ? <div className="mt-4">{action}</div> : null}
        </div>
    );
}
