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
