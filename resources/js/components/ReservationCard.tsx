import { Link } from '@inertiajs/react';

import StatusBadge, { displayStatus } from '@/components/StatusBadge';
import { formatDateTime } from '@/lib/dates';
import { t } from '@/lib/i18n';
import { type Reservation } from '@/types';

export function itemLabel(name: string | undefined, number: number | undefined): string {
    return `${name ?? ''} ${String(number ?? '').padStart(2, '0')}`.trim();
}

export function reservationSummary(reservation: Reservation): string {
    if (reservation.kind === 'space') {
        return reservation.space?.name ?? t('Espacio');
    }

    return (reservation.items ?? []).map((line) => itemLabel(line.item?.product?.name, line.item?.number)).join(' · ');
}

export default function ReservationCard({
    reservation,
    now,
    href,
    showUser,
}: {
    reservation: Reservation;
    now?: string;
    href?: string;
    showUser?: boolean;
}) {
    return (
        <Link
            href={href ?? `/reservations/${reservation.code}`}
            className="flex flex-wrap items-center gap-x-6 gap-y-2 rounded-lg border border-stone-200 bg-white p-4 shadow-xs hover:border-stone-300"
        >
            <span className="font-mono text-sm font-semibold text-stone-500">#{reservation.code}</span>
            <div className="min-w-56 grow">
                <p className="text-sm font-medium">{reservationSummary(reservation)}</p>
                <p className="text-xs text-stone-500">
                    {formatDateTime(reservation.starts_at)} → {formatDateTime(reservation.ends_at)}
                    {reservation.module && <> · {reservation.module.code}</>}
                    {showUser && reservation.user && <> · {reservation.user.name}</>}
                </p>
            </div>
            <span className="text-xs text-stone-500">{t(reservation.kind)}</span>
            <StatusBadge status={displayStatus(reservation, now)} />
        </Link>
    );
}
