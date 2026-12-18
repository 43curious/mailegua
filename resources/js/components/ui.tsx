import { type ButtonHTMLAttributes, type InputHTMLAttributes, type ReactNode, type SelectHTMLAttributes } from 'react';

import { t } from '@/lib/i18n';

type Variant = 'primary' | 'secondary' | 'danger' | 'ghost';

const variants: Record<Variant, string> = {
    primary: 'bg-brand-600 text-white hover:bg-brand-700 disabled:bg-brand-600/50',
    secondary: 'border border-stone-300 bg-white text-stone-800 hover:bg-stone-50',
    danger: 'border border-red-200 bg-white text-red-700 hover:bg-red-50',
    ghost: 'text-stone-600 hover:bg-stone-100 hover:text-stone-900',
};

export function buttonClasses(variant: Variant = 'primary', className = '') {
    return `inline-flex items-center justify-center gap-1.5 rounded-md px-3 py-2 text-sm font-medium transition disabled:cursor-not-allowed ${variants[variant]} ${className}`;
}

export function Button({
    variant = 'primary',
    className = '',
    ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: Variant }) {
    return <button type="button" className={buttonClasses(variant, className)} {...props} />;
}

/** Full width unless the caller sets a width of its own. */
const width = (className: string) => (/(^|\s)w-/.test(className) ? '' : 'w-full');

export function Input({ className = '', ...props }: InputHTMLAttributes<HTMLInputElement>) {
    return (
        <input
            className={`${width(className)} min-w-0 rounded-md border border-stone-300 bg-white px-3 py-2 text-sm shadow-xs outline-none focus:border-brand-500 focus:ring-2 focus:ring-brand-100 ${className}`}
            {...props}
        />
    );
}

export function Select({ className = '', ...props }: SelectHTMLAttributes<HTMLSelectElement>) {
    return (
        <select
            className={`${width(className)} min-w-0 rounded-md border border-stone-300 bg-white py-2 pr-10 pl-3 text-sm shadow-xs outline-none focus:border-brand-500 focus:ring-2 focus:ring-brand-100 ${className}`}
            {...props}
        />
    );
}

export function Field({ label, error, children }: { label: string; error?: string; children: ReactNode }) {
    return (
        <label className="flex flex-col gap-1 text-sm">
            <span className="font-medium text-stone-700">{label}</span>
            {children}
            {error && <span className="text-xs text-red-600">{t(error)}</span>}
        </label>
    );
}

export function Card({ children, className = '' }: { children: ReactNode; className?: string }) {
    return (
        <section className={`rounded-lg border border-stone-200 bg-white shadow-xs ${className}`}>{children}</section>
    );
}

export function PageHeader({ title, children }: { title: ReactNode; children?: ReactNode }) {
    return (
        <div className="mb-6 flex flex-wrap items-end justify-between gap-3">
            <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
            {children}
        </div>
    );
}

export function Empty({ children }: { children: ReactNode }) {
    return (
        <p className="rounded-lg border border-dashed border-stone-300 p-8 text-center text-sm text-stone-500">
            {children}
        </p>
    );
}

export function ErrorList({ errors }: { errors: Record<string, string> }) {
    const messages = Object.entries(errors);
    if (messages.length === 0) {
        return null;
    }

    return (
        <div role="alert" className="rounded-md border border-red-200 bg-red-50 p-3 text-sm text-red-700">
            {messages.map(([field, message]) => (
                <p key={field}>{t(message)}</p>
            ))}
        </div>
    );
}

export interface PageMeta {
    page: number;
    per_page: number;
    total: number;
    last_page: number;
}

export function Pagination({ meta, onPage }: { meta?: PageMeta; onPage: (page: number) => void }) {
    if (!meta || meta.last_page <= 1) {
        return null;
    }

    return (
        <nav className="mt-4 flex items-center justify-between text-sm text-stone-600" aria-label={t('Paginación')}>
            <span>
                {meta.page} / {meta.last_page} ({meta.total})
            </span>
            <div className="flex gap-2">
                <Button variant="secondary" disabled={meta.page <= 1} onClick={() => onPage(meta.page - 1)}>
                    {t('Anterior')}
                </Button>
                <Button
                    variant="secondary"
                    disabled={meta.page >= meta.last_page}
                    onClick={() => onPage(meta.page + 1)}
                >
                    {t('Siguiente')}
                </Button>
            </div>
        </nav>
    );
}
