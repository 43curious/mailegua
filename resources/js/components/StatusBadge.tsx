import { t } from '@/lib/i18n';
import { type Reservation } from '@/types';

const styles: Record<string, string> = {
    pending: 'bg-amber-50 text-amber-800 ring-amber-200',
    approved: 'bg-brand-50 text-brand-700 ring-brand-100',
    rejected: 'bg-red-50 text-red-700 ring-red-200',
    cancelled: 'bg-stone-100 text-stone-600 ring-stone-200',
    checked_out: 'bg-sky-50 text-sky-800 ring-sky-200',
    returned: 'bg-stone-100 text-stone-700 ring-stone-200',
    overdue: 'bg-red-600 text-white ring-red-600',
    available: 'bg-brand-50 text-brand-700 ring-brand-100',
    maintenance: 'bg-amber-50 text-amber-800 ring-amber-200',
    retired: 'bg-stone-100 text-stone-500 ring-stone-200',
};

export default function StatusBadge({ status }: { status: string }) {
    return (
        <span
            className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset ${styles[status] ?? styles.cancelled}`}
        >
            {t(status)}
        </span>
    );
}

export function displayStatus(reservation: Reservation, now: string | Date = new Date()): string {
    if (reservation.status === 'checked_out' && new Date(reservation.ends_at) < new Date(now)) {
        return 'overdue';
    }

    return reservation.status;
}
