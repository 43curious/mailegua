import { Link, router } from '@inertiajs/react';
import { Bell, CircleCheck, Clock } from 'lucide-react';

import { Button, Empty, PageHeader } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { formatDateTime } from '@/lib/dates';
import { t } from '@/lib/i18n';
import { type Notification } from '@/types';

type Filter = 'all' | 'unread' | 'overdue' | 'approvals' | 'other';

interface Props {
    notifications: Notification[];
    filters: { filter: Filter };
    counts: Record<Filter, number>;
}

const filterLabels: Record<Filter, string> = {
    all: 'Todas',
    unread: 'Sin leer',
    overdue: 'Retrasos',
    approvals: 'Aprobaciones',
    other: 'Otras',
};

const approvalTypes = [
    'reservation.pending',
    'reservation.awaiting_review',
    'reservation.approved',
    'reservation.rejected',
];

/** The icon says at a glance which filter a notification belongs to. */
function TypeIcon({ type }: { type: string }) {
    if (type === 'reservation.overdue') {
        return <Clock className="size-5 shrink-0 text-red-600" aria-hidden />;
    }
    if (approvalTypes.includes(type)) {
        return <CircleCheck className="size-5 shrink-0 text-amber-600" aria-hidden />;
    }

    return <Bell className="size-5 shrink-0 text-brand-600" aria-hidden />;
}

export default function NotificationsIndex({ notifications, filters, counts }: Props) {
    const unread = counts.unread > 0;

    const show = (filter: Filter) =>
        router.get('/notifications', filter === 'all' ? {} : { filter }, { preserveState: true, preserveScroll: true });

    return (
        <AppLayout title={t('Notificaciones')}>
            <PageHeader title={t('Notificaciones')}>
                {unread && (
                    <Button variant="secondary" onClick={() => router.post('/notifications/read')}>
                        {t('Marcar todo como leído')}
                    </Button>
                )}
            </PageHeader>

            <div className="mb-4 flex flex-wrap gap-1.5" role="group" aria-label={t('Filtrar')}>
                {(Object.keys(filterLabels) as Filter[]).map((filter) => {
                    const active = filters.filter === filter;
                    // Beside "all" the count is everything; beside the rest, what is still unread.
                    const count = counts[filter];

                    return (
                        <button
                            key={filter}
                            type="button"
                            aria-pressed={active}
                            onClick={() => show(filter)}
                            className={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-sm transition ${active ? 'border-brand-700 bg-brand-700 text-white' : 'border-stone-200 bg-white text-stone-700 hover:border-stone-300 hover:bg-stone-50'}`}
                        >
                            {t(filterLabels[filter])}
                            {count > 0 && (
                                <span
                                    className={`rounded-full px-1.5 text-xs ${active ? 'bg-white/20 text-white' : filter === 'all' ? 'text-stone-400' : filter === 'overdue' ? 'bg-red-100 text-red-700' : 'bg-brand-100 text-brand-800'}`}
                                >
                                    {count}
                                </span>
                            )}
                        </button>
                    );
                })}
            </div>

            {notifications.length === 0 ? (
                <Empty>
                    {filters.filter === 'all' ? t('No tienes notificaciones.') : t('No hay notificaciones aquí.')}
                </Empty>
            ) : (
                <ul className="flex flex-col gap-2">
                    {notifications.map((notification) => (
                        <li key={notification.id}>
                            <Link
                                href={notification.url ?? '#'}
                                className={`flex gap-3 rounded-lg border p-4 shadow-xs hover:border-stone-300 ${notification.read_at ? 'border-stone-200 bg-white' : 'border-brand-100 bg-brand-50'}`}
                            >
                                <TypeIcon type={notification.type} />
                                <div className="min-w-0 grow">
                                    <div className="flex justify-between gap-4">
                                        <p className="font-medium">{notification.data.title_eu}</p>
                                        <time className="text-xs whitespace-nowrap text-stone-500">
                                            {formatDateTime(notification.created_at)}
                                        </time>
                                    </div>
                                    <p className="text-sm text-stone-600">{notification.data.body_eu}</p>
                                </div>
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
