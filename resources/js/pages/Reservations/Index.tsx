import { Link, router, usePage } from '@inertiajs/react';
import { Camera, Check, DoorOpen, Users, X } from 'lucide-react';
import { useEffect, useState } from 'react';

import { ModuleBatchBar, useSelection } from '@/components/Modules';
import { reservationSummary } from '@/components/ReservationCard';
import StatusBadge, { displayStatus } from '@/components/StatusBadge';
import { Button, Input, type PageMeta, Pagination, Select } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { formatDateTime } from '@/lib/dates';
import { t } from '@/lib/i18n';
import { type Module, type Reservation } from '@/types';

type Tab = 'today' | 'upcoming' | 'pending' | 'all';

interface Props {
    everyone: boolean;
    tabs: Tab[];
    filters: { tab: Tab; search: string; module: string; status: string; page?: number };
    counts: Partial<Record<Tab, number>>;
    reservations: Reservation[];
    pagination?: PageMeta;
    modules: Module[] | null;
    now: string;
}

const tabLabels: Record<Tab, string> = {
    today: 'De hoy',
    upcoming: 'Próximas',
    pending: 'Pendientes de aprobar',
    all: 'Todas',
};

export default function ReservationsIndex({
    everyone,
    tabs,
    filters,
    counts,
    reservations,
    pagination,
    modules,
    now,
}: Props) {
    const page = usePage();
    const path = page.url.split('?')[0];
    const isAdmin = page.props.auth.user?.role === 'admin';
    const selection = useSelection();
    const [search, setSearch] = useState(filters.search);
    useEffect(() => {
        setSearch(filters.search);
    }, [filters.search]);
    const batch = isAdmin && modules !== null;
    const codes = reservations.map((reservation) => reservation.code);
    const allTicked = codes.length > 0 && codes.every(selection.has);
    const title = everyone ? t('Reservas') : t('Mis reservas');
    const reviewing = filters.tab === 'pending';

    const visit = (changes: Partial<Props['filters']>) => {
        const merged = { ...filters, search, page: 1, ...changes };
        const query = Object.fromEntries(
            Object.entries(merged).filter(
                ([key, value]) =>
                    value && !(key === 'tab' && value === 'today') && !(key === 'page' && Number(value) <= 1),
            ),
        );
        selection.clear();
        router.get(path, query, { preserveState: true, preserveScroll: true });
    };

    const decide = (reservation: Reservation, decision: 'approve' | 'reject') => {
        const note = decision === 'reject' ? window.prompt(t('Motivo (opcional)')) : null;
        if (note === null && decision === 'reject') {
            return;
        }
        router.post(`/admin/reviews/${reservation.code}`, { decision, note: note || null }, { preserveScroll: true });
    };

    return (
        <AppLayout title={title}>
            <div className="mb-8 grid gap-3 sm:grid-cols-2 lg:max-w-3xl">
                <CallToAction href="/material" icon={Camera} label={t('Reservar material')} />
                <CallToAction href="/spaces" icon={DoorOpen} label={t('Reservar aula o espacio')} />
            </div>

            <div className="flex flex-wrap items-end gap-2">
                <nav className="flex flex-wrap gap-1 text-sm" aria-label={title}>
                    {tabs.map((tab) => (
                        <button
                            key={tab}
                            type="button"
                            onClick={() => visit({ tab })}
                            className={`rounded-t-md border border-b-0 px-4 py-2 ${filters.tab === tab ? 'border-brand-700 bg-brand-700 font-medium text-white' : 'border-stone-200 bg-white text-stone-700 hover:bg-stone-50'}`}
                        >
                            {t(tabLabels[tab])}
                            <span
                                className={`ml-2 text-xs ${filters.tab === tab ? 'text-brand-100' : tab === 'pending' && counts[tab] ? 'font-semibold text-amber-700' : 'text-stone-400'}`}
                            >
                                {counts[tab] ?? 0}
                            </span>
                        </button>
                    ))}
                </nav>

                {filters.status && (
                    <button
                        type="button"
                        onClick={() => visit({ status: '' })}
                        className="mb-1.5 inline-flex items-center gap-1 rounded-full border border-brand-200 bg-brand-50 px-3 py-1 text-xs text-brand-800"
                    >
                        {filters.status === 'overdue' ? t('Atrasados') : t('Préstamos activos')}
                        <X className="size-3.5" aria-hidden />
                    </button>
                )}

                {batch && (
                    <form
                        className="mb-1.5 ml-auto flex flex-wrap gap-2"
                        onSubmit={(e) => {
                            e.preventDefault();
                            visit({});
                        }}
                    >
                        <Input
                            className="w-56"
                            placeholder={`${t('Buscar')}: ${t('Autor')}, ${t('Código')}, ${t('Módulo')}`}
                            value={search}
                            onChange={(e) => setSearch(e.target.value)}
                        />
                        <Select
                            className="w-44"
                            value={filters.module}
                            onChange={(e) => visit({ module: e.target.value })}
                        >
                            <option value="">
                                {t('Módulo')}: {t('Todas')}
                            </option>
                            <option value="none">{t('Sin módulo')}</option>
                            {modules.map((module) => (
                                <option key={module.id} value={module.id}>
                                    {module.code}
                                </option>
                            ))}
                        </Select>
                    </form>
                )}
            </div>

            <section className="overflow-hidden rounded-b-lg rounded-tr-lg border border-stone-200 bg-white shadow-xs">
                <h1 className="bg-brand-700 px-4 py-2.5 font-semibold text-white">{title}</h1>

                {reservations.length === 0 ? (
                    <p className="px-4 py-6 text-sm text-stone-500">{t('No hay reservas programadas.')}</p>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="w-full text-sm">
                            <thead className="border-b border-stone-200 text-left text-xs text-stone-500">
                                <tr>
                                    {batch && (
                                        <th className="w-10 py-2.5 pl-4">
                                            <input
                                                type="checkbox"
                                                className="size-4 accent-brand-600"
                                                aria-label={t('Seleccionar todas')}
                                                checked={allTicked}
                                                onChange={(e) => selection.setAll(codes, e.target.checked)}
                                            />
                                        </th>
                                    )}
                                    {everyone && <th className="px-4 py-2.5 font-semibold">{t('Autor')}</th>}
                                    <th className="px-4 py-2.5 font-semibold">{t('Estado')}</th>
                                    <th className="px-4 py-2.5 font-semibold">{t('Recurso')}</th>
                                    <th className="px-4 py-2.5 font-semibold">{t('Fecha de inicio')}</th>
                                    <th className="px-4 py-2.5 font-semibold">{t('Fecha de fin')}</th>
                                    <th className="px-4 py-2.5 font-semibold">{t('Módulo')}</th>
                                    <th className="px-4 py-2.5 font-semibold">{t('Código')}</th>
                                    <th className="px-4 py-2.5 font-semibold">
                                        {reviewing && isAdmin ? '' : t('Creada')}
                                    </th>
                                </tr>
                            </thead>
                            <tbody>
                                {reservations.map((reservation) => (
                                    <tr
                                        key={reservation.id}
                                        className={`border-t border-stone-100 ${selection.has(reservation.code) ? 'bg-brand-50' : 'hover:bg-stone-50'}`}
                                    >
                                        {batch && (
                                            <td className="py-2.5 pl-4">
                                                <input
                                                    type="checkbox"
                                                    className="size-4 accent-brand-600"
                                                    aria-label={`#${reservation.code}`}
                                                    checked={selection.has(reservation.code)}
                                                    onChange={() => selection.toggle(reservation.code)}
                                                />
                                            </td>
                                        )}
                                        {everyone && (
                                            <td className="px-4 py-2.5">
                                                <Link
                                                    href={`/reservations/${reservation.code}`}
                                                    className="font-medium text-brand-800 underline decoration-brand-300 underline-offset-2 hover:decoration-brand-700"
                                                >
                                                    {reservation.user?.name}
                                                </Link>
                                                {(reservation.members?.length ?? 0) > 0 && (
                                                    <span
                                                        className="ml-1.5 inline-flex items-center gap-0.5 text-xs text-stone-500"
                                                        title={reservation.members!.map((m) => m.name).join(', ')}
                                                    >
                                                        <Users className="size-3.5" aria-hidden />+
                                                        {reservation.members!.length}
                                                    </span>
                                                )}
                                            </td>
                                        )}
                                        <td className="px-4 py-2.5">
                                            <StatusBadge status={displayStatus(reservation, now)} />
                                        </td>
                                        <td className="max-w-md px-4 py-2.5">
                                            <span className="inline-flex items-start gap-1.5">
                                                {reservation.kind === 'space' ? (
                                                    <DoorOpen
                                                        className="mt-0.5 size-4 shrink-0 text-stone-400"
                                                        aria-hidden
                                                    />
                                                ) : (
                                                    <Camera
                                                        className="mt-0.5 size-4 shrink-0 text-stone-400"
                                                        aria-hidden
                                                    />
                                                )}
                                                {everyone ? (
                                                    reservationSummary(reservation)
                                                ) : (
                                                    <Link
                                                        href={`/reservations/${reservation.code}`}
                                                        className="font-medium text-brand-800 underline decoration-brand-300 underline-offset-2 hover:decoration-brand-700"
                                                    >
                                                        {reservationSummary(reservation)}
                                                    </Link>
                                                )}
                                            </span>
                                        </td>
                                        <td className="px-4 py-2.5 whitespace-nowrap">
                                            {formatDateTime(reservation.starts_at)}
                                        </td>
                                        <td className="px-4 py-2.5 whitespace-nowrap">
                                            {formatDateTime(reservation.ends_at)}
                                        </td>
                                        <td className="px-4 py-2.5 whitespace-nowrap">
                                            {reservation.module?.code ?? <span className="text-stone-300">—</span>}
                                        </td>
                                        <td className="px-4 py-2.5">
                                            <span className="font-mono text-stone-600">#{reservation.code}</span>
                                        </td>
                                        <td className="px-4 py-2.5 whitespace-nowrap text-stone-500">
                                            {reviewing && isAdmin ? (
                                                <span className="flex gap-1">
                                                    <Button
                                                        className="py-1"
                                                        onClick={() => decide(reservation, 'approve')}
                                                    >
                                                        <Check className="size-4" aria-hidden />
                                                        {t('Aprobar')}
                                                    </Button>
                                                    <Button
                                                        variant="ghost"
                                                        className="py-1"
                                                        onClick={() => decide(reservation, 'reject')}
                                                    >
                                                        <X className="size-4" aria-hidden />
                                                        {t('Rechazar')}
                                                    </Button>
                                                </span>
                                            ) : (
                                                formatDateTime(reservation.created_at)
                                            )}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}

                <Pagination meta={pagination} onPage={(page) => visit({ page })} />
            </section>

            {batch && (
                <ModuleBatchBar
                    modules={modules.filter((module) => module.active)}
                    codes={selection.codes}
                    onDone={selection.clear}
                />
            )}
        </AppLayout>
    );
}

function CallToAction({ href, icon: Icon, label }: { href: string; icon: typeof Camera; label: string }) {
    return (
        <Link
            href={href}
            className="flex items-center justify-center gap-2 rounded-lg bg-brand-500 px-5 py-3 font-medium text-white shadow-sm transition hover:bg-brand-600"
        >
            <Icon className="size-5" aria-hidden />
            {label}
        </Link>
    );
}
