import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import { itemLabel } from '@/components/ReservationCard';
import StatusBadge, { displayStatus } from '@/components/StatusBadge';
import { Button, buttonClasses, Card, Empty, ErrorList, PageHeader } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { componentSummary } from '@/lib/components';
import { formatDateTime } from '@/lib/dates';
import { t } from '@/lib/i18n';
import { type Item, type Reservation } from '@/types';

interface Props {
    code: string;
    scan: { reservation: Reservation | null; item: Item | null } | null;
    error: string | null;
    upcoming: Reservation[];
    out: Reservation[];
    now: string;
}

// Reservation codes are lowercase and item labels uppercase, so one scanner field can tell them apart.
const isReservationCode = (value: string) => /[a-z]/.test(value) || value.startsWith('#');

export default function Desk({ code, scan, error, upcoming, out, now }: Props) {
    const { errors } = usePage().props as { errors?: Record<string, string> };
    const input = useRef<HTMLInputElement>(null);
    const [value, setValue] = useState('');
    const [verified, setVerified] = useState<string[]>([]);
    const reservation = scan?.reservation ?? null;

    useEffect(() => {
        input.current?.focus();
        setVerified([]);
    }, [code]);

    function lookup(next: string) {
        router.get('/admin/desk', { code: next }, { preserveScroll: true });
    }

    function handleScan(raw: string) {
        const scanned = raw.trim();
        setValue('');
        if (!scanned) {
            return;
        }

        if (isReservationCode(scanned) || !reservation || reservation.kind !== 'material') {
            lookup(scanned);

            return;
        }

        const upper = scanned.toUpperCase();
        const belongs = reservation.items?.some((line) => line.item?.code === upper);

        if (reservation.status === 'checked_out') {
            router.post(`/admin/desk/${reservation.code}/returns`, { item_code: upper }, { preserveScroll: true });
        } else if (reservation.status === 'approved' && belongs) {
            setVerified((current) => [...new Set([...current, upper])]);
        } else if (reservation.status === 'approved') {
            router.post(`/admin/desk/${reservation.code}/swaps`, { item_code: upper }, { preserveScroll: true });
        } else {
            lookup(scanned);
        }
    }

    return (
        <AppLayout title={t('Mostrador')}>
            <PageHeader title={t('Mostrador')} />

            <div className="grid gap-6 lg:grid-cols-[1fr_360px]">
                <div className="flex flex-col gap-4">
                    <Card className="p-5">
                        <form
                            onSubmit={(e) => {
                                e.preventDefault();
                                handleScan(value);
                            }}
                        >
                            <label className="flex flex-col gap-2">
                                <span className="font-semibold">{t('Escanea un código')}</span>
                                <input
                                    ref={input}
                                    value={value}
                                    onChange={(e) => setValue(e.target.value)}
                                    autoComplete="off"
                                    className="rounded-lg border-2 border-brand-500 px-4 py-3 font-mono text-xl tracking-wider outline-none focus:ring-4 focus:ring-brand-100"
                                    placeholder="8cb7ax · MKP107"
                                />
                                <span className="text-xs text-stone-500">
                                    {reservation?.status === 'checked_out'
                                        ? t('Escanea las unidades que devuelve')
                                        : reservation?.status === 'approved'
                                          ? t('Escanea una unidad para cambiarla por la asignada')
                                          : t(
                                                'Escanea con la pistola el código de una reserva o la etiqueta de una unidad.',
                                            )}
                                </span>
                            </label>
                        </form>
                    </Card>

                    {error && <ErrorList errors={{ code: error }} />}
                    {errors && <ErrorList errors={errors} />}

                    {scan?.item && (
                        <Card className="p-5 text-sm">
                            <p className="font-semibold">
                                {t('Unidad: :label', { label: itemLabel(scan.item.product?.name, scan.item.number) })}
                            </p>
                            <p className="font-mono text-stone-500">{scan.item.code}</p>
                            <div className="mt-2">
                                <StatusBadge status={scan.item.status} />
                            </div>
                            {!reservation && <p className="mt-2 text-stone-500">{t('Sin reserva activa.')}</p>}
                        </Card>
                    )}

                    {reservation && (
                        <Card className="p-5">
                            <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
                                <div>
                                    <Link
                                        href={`/reservations/${reservation.code}`}
                                        className="font-mono text-lg font-semibold"
                                    >
                                        #{reservation.code}
                                    </Link>
                                    <p className="text-sm text-stone-600">
                                        {reservation.user?.name} · {formatDateTime(reservation.starts_at)} →{' '}
                                        {formatDateTime(reservation.ends_at)}
                                        {reservation.module && <> · {reservation.module.code}</>}
                                    </p>
                                </div>
                                <StatusBadge status={displayStatus(reservation, now)} />
                            </div>

                            {reservation.kind === 'space' ? (
                                <p className="text-sm">{reservation.space?.name}</p>
                            ) : (
                                <ul className="divide-y divide-stone-100 text-sm">
                                    {reservation.items?.map((line) => {
                                        const ok = line.item && verified.includes(line.item.code);

                                        return (
                                            <li key={line.id} className="flex items-center gap-3 py-2">
                                                <span
                                                    className={`grid size-5 place-items-center rounded-full text-[10px] ${ok || line.returned_at ? 'bg-brand-600 text-white' : 'bg-stone-100'}`}
                                                >
                                                    {ok || line.returned_at ? '✓' : ''}
                                                </span>
                                                <span className="grow font-medium">
                                                    {itemLabel(line.item?.product?.name, line.item?.number)}
                                                    {(line.item?.components?.length ?? 0) > 0 && (
                                                        <span className="block text-xs font-normal text-stone-500">
                                                            {componentSummary(line.item!.components, ' · ')}
                                                        </span>
                                                    )}
                                                </span>
                                                <span className="font-mono text-xs text-stone-500">
                                                    {line.item?.code}
                                                </span>
                                                {line.returned_at && <StatusBadge status="returned" />}
                                            </li>
                                        );
                                    })}
                                </ul>
                            )}

                            <div className="mt-4 flex flex-wrap gap-2">
                                {reservation.kind === 'material' && reservation.status === 'approved' && (
                                    <Button
                                        onClick={() =>
                                            router.post(
                                                `/admin/desk/${reservation.code}/checkout`,
                                                {},
                                                { preserveScroll: true },
                                            )
                                        }
                                    >
                                        {t('Entregar material')}
                                    </Button>
                                )}
                                {reservation.status === 'checked_out' && (
                                    <Link
                                        href={`/admin/desk/${reservation.code}/returns`}
                                        className={buttonClasses('secondary')}
                                    >
                                        {t('Revisar')}
                                    </Link>
                                )}
                            </div>
                        </Card>
                    )}
                </div>

                <div className="flex flex-col gap-4">
                    <DeskList title={t('Recogidas próximas')} reservations={upcoming} now={now} onPick={lookup} />
                    <DeskList title={t('Material prestado')} reservations={out} now={now} onPick={lookup} />
                </div>
            </div>
        </AppLayout>
    );
}

function DeskList({
    title,
    reservations,
    now,
    onPick,
}: {
    title: string;
    reservations: Reservation[];
    now: string;
    onPick: (code: string) => void;
}) {
    return (
        <Card className="p-4">
            <h2 className="mb-3 font-semibold">{title}</h2>
            {reservations.length === 0 ? (
                <Empty>{t('Nada por aquí.')}</Empty>
            ) : (
                <ul className="flex flex-col gap-1">
                    {reservations.map((reservation) => (
                        <li key={reservation.id}>
                            <button
                                type="button"
                                onClick={() => onPick(reservation.code)}
                                className="flex w-full items-center gap-3 rounded-md px-2 py-1.5 text-left text-sm hover:bg-stone-50"
                            >
                                <span className="font-mono text-xs text-stone-500">#{reservation.code}</span>
                                <span className="grow truncate">{reservation.user?.name}</span>
                                <span className="text-xs whitespace-nowrap text-stone-500">
                                    {formatDateTime(
                                        reservation.status === 'checked_out'
                                            ? reservation.ends_at
                                            : reservation.starts_at,
                                    )}
                                </span>
                                {displayStatus(reservation, now) === 'overdue' && <StatusBadge status="overdue" />}
                            </button>
                        </li>
                    ))}
                </ul>
            )}
        </Card>
    );
}
