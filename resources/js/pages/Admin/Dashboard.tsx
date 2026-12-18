import { Link } from '@inertiajs/react';

import { Card, PageHeader } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { formatDay } from '@/lib/dates';
import { t } from '@/lib/i18n';

interface Count {
    name: string;
    total: number;
}

interface Stats {
    active_loans: number;
    overdue: number;
    pending_reviews: number;
    starting_today: number;
    items: number;
    in_maintenance: number;
    users: number;
    top_products: Count[] | null;
    top_spaces: Count[] | null;
    by_role: Count[] | null;
    by_module: Count[] | null;
    days: { date: string; material: number; space: number }[];
}

export default function Dashboard({ stats }: { stats: Stats }) {
    const tiles = [
        { label: t('Préstamos activos'), value: stats.active_loans, href: '/?tab=all&status=checked_out' },
        {
            label: t('Atrasados'),
            value: stats.overdue,
            href: '/?tab=all&status=overdue',
            alert: stats.overdue > 0,
        },
        {
            label: t('Pendientes de aprobar'),
            value: stats.pending_reviews,
            href: '/?tab=pending',
            alert: stats.pending_reviews > 0,
        },
        { label: t('Empiezan hoy'), value: stats.starting_today, href: '/' },
        { label: t('Unidades en inventario'), value: stats.items, href: '/admin/products' },
        { label: t('En mantenimiento'), value: stats.in_maintenance, href: '/admin/products' },
    ];
    const peak = Math.max(1, ...stats.days.map((d) => d.material + d.space));

    return (
        <AppLayout title={t('Estadísticas')}>
            <PageHeader title={t('Estadísticas')} />

            <div className="mb-6 grid grid-cols-2 gap-3 md:grid-cols-3 lg:grid-cols-6">
                {tiles.map((tile) => (
                    <Link key={tile.label} href={tile.href}>
                        <Card className="p-4 hover:border-stone-300">
                            <p className="text-xs text-stone-500">{tile.label}</p>
                            <p
                                className={`mt-1 text-3xl font-semibold tabular-nums ${tile.alert ? 'text-red-600' : ''}`}
                            >
                                {tile.value}
                            </p>
                        </Card>
                    </Link>
                ))}
            </div>

            <Card className="mb-6 p-5">
                <div className="mb-4 flex items-center justify-between">
                    <h2 className="font-semibold">{t('Reservas por día (últimos 30 días)')}</h2>
                    <div className="flex gap-4 text-xs text-stone-500">
                        <span className="inline-flex items-center gap-1.5">
                            <span className="size-2.5 rounded-sm bg-brand-600" />
                            {t('Material')}
                        </span>
                        <span className="inline-flex items-center gap-1.5">
                            <span className="size-2.5 rounded-sm bg-sky-400" />
                            {t('Aulas y espacios')}
                        </span>
                    </div>
                </div>
                <div className="flex h-40 items-end gap-[3px]">
                    {stats.days.map((day) => (
                        <div
                            key={day.date}
                            className="group relative flex h-full grow flex-col justify-end"
                            title={`${formatDay(day.date)} · ${t('Material')}: ${day.material} · ${t('Espacios')}: ${day.space}`}
                        >
                            <div
                                className="w-full rounded-t-sm bg-sky-400"
                                style={{ height: `${(day.space / peak) * 100}%` }}
                            />
                            <div
                                className="w-full bg-brand-600"
                                style={{ height: `${(day.material / peak) * 100}%` }}
                            />
                        </div>
                    ))}
                </div>
                <div className="mt-1 flex justify-between text-[10px] text-stone-400">
                    <span>{stats.days[0] && formatDay(stats.days[0].date)}</span>
                    <span>{stats.days.at(-1) && formatDay(stats.days.at(-1)!.date)}</span>
                </div>
            </Card>

            <div className="grid gap-6 md:grid-cols-2">
                <Ranking title={t('Material más reservado')} rows={stats.top_products} />
                <Ranking title={t('Espacios más reservados')} rows={stats.top_spaces} />
                <Ranking title={t('Reservas por perfil')} rows={stats.by_role} translate />
                <Ranking title={t('Reservas por módulo')} rows={stats.by_module} />
            </div>
        </AppLayout>
    );
}

function Ranking({ title, rows, translate }: { title: string; rows: Count[] | null; translate?: boolean }) {
    const list = rows ?? [];
    const top = Math.max(1, ...list.map((row) => row.total));

    return (
        <Card className="p-5">
            <h2 className="mb-4 font-semibold">{title}</h2>
            {list.length === 0 ? (
                <p className="text-sm text-stone-500">{t('Sin datos todavía.')}</p>
            ) : (
                <ul className="flex flex-col gap-2 text-sm">
                    {list.map((row) => (
                        <li key={row.name} className="grid grid-cols-[minmax(0,10rem)_1fr_2.5rem] items-center gap-3">
                            <span className="truncate">{translate ? t(row.name) : row.name}</span>
                            <span className="h-2 rounded-full bg-stone-100">
                                <span
                                    className="block h-2 rounded-full bg-brand-600"
                                    style={{ width: `${(row.total / top) * 100}%` }}
                                />
                            </span>
                            <span className="text-right tabular-nums text-stone-600">{row.total}</span>
                        </li>
                    ))}
                </ul>
            )}
        </Card>
    );
}
