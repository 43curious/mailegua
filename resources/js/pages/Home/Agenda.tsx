import { Link, router, usePage } from '@inertiajs/react';
import { CircleCheck, Hand, PackageCheck, ScanBarcode, TriangleAlert, Undo2 } from 'lucide-react';
import { type ReactNode } from 'react';

import { itemLabel } from '@/components/ReservationCard';
import { Button, ErrorList } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { componentSummary } from '@/lib/components';
import { formatDateTime, formatDay, formatTime } from '@/lib/dates';
import { t } from '@/lib/i18n';
import { type Reservation, type ReservationItem } from '@/types';

interface Props {
    pickups: Reservation[];
    returns: Reservation[];
    now: string;
}

const handedOut = (reservation: Reservation) => reservation.status !== 'approved';
const cameBack = (reservation: Reservation) => reservation.status === 'returned';
const byDone = (done: (r: Reservation) => boolean) => (a: Reservation, b: Reservation) =>
    Number(done(a)) - Number(done(b));

export default function Agenda({ pickups, returns, now }: Props) {
    const toPrepare = pickups.filter((reservation) => !handedOut(reservation)).length;
    const toReturn = returns.filter((reservation) => !cameBack(reservation)).length;
    const errors = (usePage().props.errors ?? {}) as Record<string, string>;

    return (
        <AppLayout title={t('Tareas de hoy')}>
            <div className="mb-6 flex flex-wrap items-end gap-4">
                <div className="grow">
                    <p className="text-sm text-stone-500 capitalize">{formatDay(now)}</p>
                    <h1 className="text-2xl font-semibold tracking-tight">{t('Tareas de hoy')}</h1>
                </div>
                <Counter label={t('Por preparar')} value={toPrepare} />
                <Counter label={t('Por volver')} value={toReturn} />
            </div>

            {Object.keys(errors).length > 0 && (
                <div className="mb-4">
                    <ErrorList errors={errors} />
                </div>
            )}

            <div className="grid items-start gap-6 lg:grid-cols-2">
                <Column icon={<PackageCheck className="size-5" aria-hidden />} title={t('Preparar y entregar')}>
                    {pickups.length === 0 && <EmptyColumn>{t('Nada que preparar hoy.')}</EmptyColumn>}
                    {[...pickups].sort(byDone(handedOut)).map((reservation) => (
                        <Pickup key={reservation.id} reservation={reservation} now={now} />
                    ))}
                </Column>

                <Column icon={<Undo2 className="size-5" aria-hidden />} title={t('Vuelve hoy')}>
                    {returns.length === 0 && <EmptyColumn>{t('Nada pendiente de volver hoy.')}</EmptyColumn>}
                    {[...returns].sort(byDone(cameBack)).map((reservation) => (
                        <Return key={reservation.id} reservation={reservation} now={now} />
                    ))}
                </Column>
            </div>
        </AppLayout>
    );
}

function Pickup({ reservation, now }: { reservation: Reservation; now: string }) {
    const lines = reservation.items ?? [];
    const prepared = lines.filter((line) => line.prepared_at).length;
    const done = handedOut(reservation);
    const late = !done && new Date(reservation.starts_at) < new Date(now);

    const toggle = (line: ReservationItem) =>
        router.post(
            `/admin/desk/${reservation.code}/preparations`,
            { item_id: line.item_id, prepared: !line.prepared_at },
            { preserveScroll: true },
        );

    return (
        <Task
            reservation={reservation}
            done={done}
            when={t('Recogida a las :time', { time: formatTime(reservation.starts_at) })}
            late={late}
            status={
                done
                    ? t('Entregado a las :time', { time: formatTime(reservation.checked_out_at ?? now) })
                    : t(':done de :total preparado', { done: prepared, total: lines.length })
            }
            action={
                !done && (
                    <Button
                        variant={prepared === lines.length ? 'primary' : 'secondary'}
                        onClick={() =>
                            router.post(`/admin/desk/${reservation.code}/checkout`, {}, { preserveScroll: true })
                        }
                    >
                        {t('Entregar')}
                    </Button>
                )
            }
        >
            {lines.map((line) => (
                <Check
                    key={line.id}
                    line={line}
                    checked={done || !!line.prepared_at}
                    disabled={done}
                    onChange={() => toggle(line)}
                />
            ))}
        </Task>
    );
}

function Return({ reservation, now }: { reservation: Reservation; now: string }) {
    const lines = reservation.items ?? [];
    const back = lines.filter((line) => line.returned_at).length;
    const done = cameBack(reservation);
    const overdue = !done && new Date(reservation.ends_at) < new Date(now);
    const dueToday = new Date(reservation.ends_at).toDateString() === new Date(now).toDateString();

    return (
        <Task
            reservation={reservation}
            done={done}
            late={overdue}
            when={
                dueToday
                    ? t('Vuelve a las :time', { time: formatTime(reservation.ends_at) })
                    : t('Venció :date', { date: formatDateTime(reservation.ends_at) })
            }
            status={
                done
                    ? t('Devuelto a las :time', { time: formatTime(reservation.returned_at ?? now) })
                    : t(':done de :total devuelto', { done: back, total: lines.length })
            }
            action={
                !done && (
                    <Link href={`/admin/desk/${reservation.code}/returns`}>
                        <Button variant={back > 0 ? 'secondary' : 'primary'}>
                            <ScanBarcode className="size-4" aria-hidden />
                            {back > 0 ? t('Seguir revisando') : t('Revisar')}
                        </Button>
                    </Link>
                )
            }
        >
            {lines.map((line) => (
                <Returned key={line.id} line={line} />
            ))}
        </Task>
    );
}

/** A unit of a loan coming back, as the agenda shows it: checked in (and how) or still out. */
function Returned({ line }: { line: ReservationItem }) {
    const back = !!line.returned_at;

    return (
        <li className="flex items-center gap-3 px-2 py-1.5 text-sm">
            {back ? (
                line.returned_by_hand ? (
                    <Hand className="size-4 shrink-0 text-amber-600" aria-label={t('Devuelto a mano')} />
                ) : (
                    <CircleCheck className="size-4 shrink-0 text-emerald-600" aria-label={t('Escaneado')} />
                )
            ) : (
                <span className="size-4 shrink-0 rounded-full border-2 border-stone-300" aria-hidden />
            )}
            <span className={`grow ${back ? 'text-stone-400' : ''}`}>
                {itemLabel(line.item?.product?.name, line.item?.number)}
            </span>
            <span className="font-mono text-xs text-stone-400">{line.item?.code}</span>
        </li>
    );
}

function Task({
    reservation,
    done,
    late,
    when,
    status,
    action,
    children,
}: {
    reservation: Reservation;
    done: boolean;
    late: boolean;
    when: string;
    status: string;
    action: ReactNode;
    children: ReactNode;
}) {
    return (
        <article
            className={`rounded-lg border bg-white p-4 shadow-xs ${done ? 'border-stone-200 opacity-60' : late ? 'border-red-300' : 'border-stone-200'}`}
        >
            <header className="mb-3 flex flex-wrap items-baseline gap-x-3 gap-y-1">
                <span
                    className={`inline-flex items-center gap-1 text-sm font-semibold ${late ? 'text-red-700' : 'text-brand-700'}`}
                >
                    {late && <TriangleAlert className="size-4" aria-hidden />}
                    {done && <CircleCheck className="size-4 text-emerald-600" aria-hidden />}
                    {when}
                </span>
                <span className="font-medium">{reservation.user?.name}</span>
                <Link
                    href={`/reservations/${reservation.code}`}
                    className="ml-auto font-mono text-sm text-stone-500 hover:text-brand-700"
                >
                    #{reservation.code}
                </Link>
                {reservation.module && <span className="w-full text-xs text-stone-500">{reservation.module.code}</span>}
            </header>

            <ul className="flex flex-col gap-1">{children}</ul>

            <footer className="mt-3 flex items-center gap-3 border-t border-stone-100 pt-3">
                <span className="grow text-xs text-stone-500">{status}</span>
                {action}
            </footer>
        </article>
    );
}

function Check({
    line,
    checked,
    disabled,
    onChange,
}: {
    line: ReservationItem;
    checked: boolean;
    disabled: boolean;
    onChange: () => void;
}) {
    const components = line.item?.components ?? [];

    return (
        <li>
            <label
                className={`flex items-start gap-3 rounded-md px-2 py-1.5 ${disabled ? '' : 'cursor-pointer hover:bg-brand-50'}`}
            >
                <input
                    type="checkbox"
                    className="mt-0.5 size-4 accent-brand-600"
                    checked={checked}
                    disabled={disabled}
                    onChange={onChange}
                />
                <span className={`grow text-sm ${checked ? 'text-stone-400 line-through' : ''}`}>
                    {itemLabel(line.item?.product?.name, line.item?.number)}
                    {components.length > 0 && (
                        <span className="block text-xs text-stone-500 no-underline">
                            {componentSummary(components, ' · ')}
                        </span>
                    )}
                </span>
                <span className="font-mono text-xs text-stone-400">{line.item?.code}</span>
            </label>
        </li>
    );
}

function Column({ icon, title, children }: { icon: ReactNode; title: string; children: ReactNode }) {
    return (
        <section>
            <h2 className="mb-3 flex items-center gap-2 rounded-md bg-brand-700 px-4 py-2.5 font-semibold text-white">
                {icon}
                {title}
            </h2>
            <div className="flex flex-col gap-3">{children}</div>
        </section>
    );
}

function EmptyColumn({ children }: { children: ReactNode }) {
    return (
        <p className="rounded-lg border border-dashed border-stone-300 px-4 py-6 text-center text-sm text-stone-500">
            {children}
        </p>
    );
}

function Counter({ label, value }: { label: string; value: number }) {
    return (
        <div className="rounded-lg border border-stone-200 bg-white px-4 py-2 text-center">
            <p className="text-2xl font-semibold text-brand-700">{value}</p>
            <p className="text-xs text-stone-500">{label}</p>
        </div>
    );
}
