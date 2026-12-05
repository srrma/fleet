import * as React from 'react';
import { cva, type VariantProps } from 'class-variance-authority';
import { cn } from '@/lib/utils';

const buttonVariants = cva(
    'inline-flex items-center justify-center gap-1.5 whitespace-nowrap rounded-lg text-[13px] font-medium transition-colors disabled:pointer-events-none disabled:opacity-45 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring [&_svg]:size-4 [&_svg]:shrink-0',
    {
        variants: {
            variant: {
                default: 'bg-foreground text-background hover:bg-foreground/85',
                primary: 'bg-accent text-[#04120c] hover:brightness-105',
                outline: 'border border-border bg-card text-foreground hover:bg-muted',
                ghost: 'text-muted-foreground hover:bg-muted hover:text-foreground',
                subtle: 'bg-muted text-foreground hover:bg-muted/70',
                danger: 'bg-danger-soft text-danger-fg hover:bg-danger/20 border border-danger/20',
            },
            size: {
                sm: 'h-8 px-2.5',
                md: 'h-9 px-3.5',
                lg: 'h-10 px-5',
                icon: 'h-8 w-8',
            },
        },
        defaultVariants: { variant: 'outline', size: 'md' },
    },
);

export type ButtonProps = React.ButtonHTMLAttributes<HTMLButtonElement> & VariantProps<typeof buttonVariants>;

export const Button = React.forwardRef<HTMLButtonElement, ButtonProps>(
    ({ className, variant, size, type = 'button', ...props }, ref) => (
        <button ref={ref} type={type} className={cn(buttonVariants({ variant, size }), className)} {...props} />
    ),
);
Button.displayName = 'Button';
