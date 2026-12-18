import { Head, Link, router, usePage } from '@inertiajs/react';
import {
    Bell,
    CalendarCheck,
    ChartColumn,
    DoorOpen,
    GraduationCap,
    ListChecks,
    LogOut,
    type LucideIcon,
    Package,
    Settings,
    UserRound,
    Users,
} from 'lucide-react';
import { type ReactNode, useEffect, useState } from 'react';

import { t } from '@/lib/i18n';
import { type Toast } from '@/types';

interface Props {
    title: string;
    children: ReactNode;
}

export default function AppLayout({ title, children }: Props) {
    const page = usePage();
    const { auth, unread, name } = page.props;
    const path = page.url.split('?')[0];
    const can = auth.can;
    const adminHref = can.statistics
        ? '/admin'
        : can.inventory
          ? '/admin/products'
          : can.spaces
            ? '/admin/spaces'
            : can.modules
              ? '/admin/modules'
              : can.users
                ? '/admin/users'
                : null;
    const isIntern = auth.user?.role === 'bekaduna';

    return (
        <div className="min-h-screen">
            <Head title={`${title} · ${name}`} />

            <header className="no-print border-b border-stone-200 bg-white">
                <div className="mx-auto flex max-w-7xl flex-wrap items-center gap-x-5 gap-y-2 px-4 py-3">
                    <Link href="/" className="flex items-center gap-2 font-semibold tracking-tight">
                        <span className="grid size-7 place-items-center rounded-md bg-brand-600 text-sm text-white">
                            M
                        </span>
                        {name}
                    </Link>

                    {isIntern ? (
                        <>
                            <NavLink href="/" active={path === '/'} icon={ListChecks} label={t('Tareas de hoy')} />
                            <NavLink
                                href="/reservations"
                                active={path.startsWith('/reservations')}
                                icon={CalendarCheck}
                                label={t('Reservas')}
                            />
                        </>
                    ) : (
                        <NavLink
                            href="/"
                            active={
                                path === '/' ||
                                ['/reservations', '/material', '/spaces'].some((p) => path.startsWith(p))
                            }
                            icon={CalendarCheck}
                            label={can.desk ? t('Reservas') : t('Mis reservas')}
                        />
                    )}

                    <nav className="ml-auto flex flex-wrap items-center gap-1 text-sm">
                        <Link
                            href="/notifications"
                            className={`relative inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 hover:bg-stone-100 ${path.startsWith('/notifications') ? 'bg-stone-100 font-medium text-stone-900' : 'text-stone-600'}`}
                        >
                            <Bell className="size-4" aria-hidden />
                            {t('Notificaciones')}
                            {unread > 0 && (
                                <span className="rounded-full bg-red-600 px-1.5 py-0.5 text-[10px] font-semibold text-white">
                                    {unread}
                                </span>
                            )}
                        </Link>
                        {adminHref && (
                            <NavLink
                                href={adminHref}
                                active={path.startsWith('/admin')}
                                icon={Settings}
                                label={t('Administración')}
                            />
                        )}

                        <div className="ml-2 flex items-center gap-1 border-l border-stone-200 pl-3">
                            <Link
                                href="/profile"
                                className={`inline-flex items-center gap-1.5 rounded-md px-2 py-1.5 hover:bg-stone-100 ${path.startsWith('/profile') ? 'text-stone-900' : 'text-stone-600'}`}
                            >
                                <UserRound className="size-4" aria-hidden />
                                {auth.user?.name}
                            </Link>
                            <button
                                type="button"
                                onClick={() => router.post('/logout')}
                                className="rounded-md p-1.5 text-stone-400 hover:bg-stone-100 hover:text-stone-700"
                                title={t('Cerrar sesión')}
                                aria-label={t('Cerrar sesión')}
                            >
                                <LogOut className="size-4" aria-hidden />
                            </button>
                        </div>
                    </nav>
                </div>

                {path.startsWith('/admin') && (
                    <div className="border-t border-stone-100 bg-stone-50">
                        <nav className="mx-auto flex max-w-7xl gap-1 overflow-x-auto px-4 py-2 text-sm">
                            {can.statistics && (
                                <SubLink href="/admin" path={path} exact icon={ChartColumn} label={t('Estadísticas')} />
                            )}
                            {can.inventory && (
                                <SubLink href="/admin/products" path={path} icon={Package} label={t('Inventario')} />
                            )}
                            {can.spaces && (
                                <SubLink href="/admin/spaces" path={path} icon={DoorOpen} label={t('Espacios')} />
                            )}
                            {can.modules && (
                                <SubLink href="/admin/modules" path={path} icon={GraduationCap} label={t('Módulos')} />
                            )}
                            {can.users && (
                                <SubLink href="/admin/users" path={path} icon={Users} label={t('Usuarios')} />
                            )}
                        </nav>
                    </div>
                )}
            </header>

            <FlashToast />

            <main className="mx-auto max-w-7xl px-4 py-8">{children}</main>
        </div>
    );
}

interface LinkProps {
    href: string;
    label: string;
    icon: LucideIcon;
}

function NavLink({ href, active, label, icon: Icon }: LinkProps & { active: boolean }) {
    return (
        <Link
            href={href}
            className={`inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm hover:bg-stone-100 ${active ? 'bg-stone-100 font-medium text-stone-900' : 'text-stone-600'}`}
        >
            <Icon className="size-4" aria-hidden />
            {label}
        </Link>
    );
}

function SubLink({ href, path, label, exact, icon: Icon }: LinkProps & { path: string; exact?: boolean }) {
    const active = exact ? path === href : path.startsWith(href);

    return (
        <Link
            href={href}
            className={`inline-flex items-center gap-1.5 rounded-md px-3 py-1 whitespace-nowrap ${active ? 'bg-white font-medium text-brand-700 shadow-sm' : 'text-stone-600 hover:text-stone-900'}`}
        >
            <Icon className="size-4" aria-hidden />
            {label}
        </Link>
    );
}

function FlashToast() {
    const { flash } = usePage();
    const [toast, setToast] = useState<Toast | null>(null);

    useEffect(() => {
        if (flash.toast) {
            setToast(flash.toast);
            const timer = window.setTimeout(() => setToast(null), 5000);

            return () => window.clearTimeout(timer);
        }
    }, [flash.toast]);

    if (!toast) {
        return null;
    }

    return (
        <div
            role="status"
            className="no-print fixed right-4 bottom-4 z-50 rounded-lg bg-stone-900 px-4 py-3 text-sm text-white shadow-lg"
        >
            {t(toast.key)}
            {toast.code && <span className="ml-2 font-mono text-stone-300">#{toast.code}</span>}
        </div>
    );
}
