import * as React from 'react';
import * as TabsPrimitive from '@radix-ui/react-tabs';

export const Tabs = TabsPrimitive.Root;

export function TabsList({ children }: { children: React.ReactNode }) {
    return (
        <TabsPrimitive.List className="inline-flex h-8 items-center gap-0.5 rounded-lg border border-border bg-muted/50 p-0.5">
            {children}
        </TabsPrimitive.List>
    );
}

export function TabsTrigger({ value, children }: { value: string; children: React.ReactNode }) {
    return (
        <TabsPrimitive.Trigger
            value={value}
            className="rounded-md px-2.5 py-1 text-[12px] font-medium text-muted-foreground transition-colors data-[state=active]:bg-card data-[state=active]:text-foreground data-[state=active]:shadow-sm"
        >
            {children}
        </TabsPrimitive.Trigger>
    );
}
