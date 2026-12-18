import { Link, router } from '@inertiajs/react';
import { ArrowLeft, CircleCheck, Hand, ScanBarcode, TriangleAlert, X } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import ConfirmDialog from '@/components/ConfirmDialog';
import { itemLabel } from '@/components/ReservationCard';
import StatusBadge, { displayStatus } from '@/components/StatusBadge';
import { Button, buttonClasses, Card } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { componentSummary } from '@/lib/components';
import { formatDateTime, formatTime } from '@/lib/dates';
import { t } from '@/lib/i18n';
import { type Reservation, type ReservationItem } from '@/types';

interface Props {
    reservation: Reservation;
    can: { return_all: boolean };
    now: string;
}

type Feedback = { ok: boolean; text: string } | null;

/** A short beep, like a supermarket till: high when the scan is good, low when it is not. */
function beep(ok: boolean) {
    try {
        const audio = new AudioContext();
        const tone = audio.createOscillator();
        const volume = audio.createGain();
        tone.type = ok ? 'sine' : 'square';
        tone.frequency.value = ok ? 1320 : 220;
        volume.gain.value = 0.08;
        tone.connect(volume).connect(audio.destination);
        tone.start();
        tone.stop(audio.currentTime + (ok ? 0.08 : 0.25));
        tone.onended = () => void audio.close();
    } catch {
        // No sound available: the message on screen is enough.
    }
}

const nameOf = (line: ReservationItem) => itemLabel(line.item?.product?.name, line.item?.number);

/**
 * Checking in a loan that has come back. Every unit is scanned (a laser scanner types the
 * code and presses Enter, so typing it by hand works the same way); a unit whose label will
 * not scan is checked in by hand, which flags the label to be replaced.
 */
export default function Return({ reservation, can, now }: Props) {
    const lines = reservation.items ?? [];
    const back = lines.filter((line) => line.returned_at).length;
    const done = reservation.status === 'returned';
    const overdue = !done && new Date(reservation.ends_at) < new Date(now);

    const input = useRef<HTMLInputElement>(null);
    const queue = useRef<string[]>([]);
    const busy = useRef(false);
    const [code, setCode] = useState('');
    const [feedback, setFeedback] = useState<Feedback>(null);
    const [byHand, setByHand] = useState<ReservationItem | null>(null);
    const [returningAll, setReturningAll] = useState(false);
    const [processing, setProcessing] = useState(false);

    const focus = () => window.setTimeout(() => input.current?.focus(), 0);

    // A scanner types wherever the focus is: send stray keystrokes to the scan field.
    useEffect(() => {
        const onKey = (e: KeyboardEvent) => {
            const target = e.target as HTMLElement;
            if (
                byHand ||
                returningAll ||
                target.closest('input, textarea, select, [role="dialog"], [role="alertdialog"]')
            ) {
                return;
            }
            if (e.key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey) {
                input.current?.focus();
            }
        };
        document.addEventListener('keydown', onKey);

        return () => document.removeEventListener('keydown', onKey);
    }, [byHand, returningAll]);

    /** Sends the scans one after another, so a fast scanner never loses one. */
    function next() {
        const scanned = queue.current.shift();
        if (scanned === undefined) {
            busy.current = false;

            return;
        }
        busy.current = true;
        router.post(
            `/admin/desk/${reservation.code}/returns`,
            { item_code: scanned },
            {
                preserveScroll: true,
                preserveState: true,
                onSuccess: (page) => {
                    const items = (page.props.reservation as Reservation).items ?? [];
                    const line = items.find((l) => l.item?.code === scanned);
                    beep(true);
                    setFeedback({ ok: true, text: t(':name devuelto', { name: line ? nameOf(line) : scanned }) });
                },
                onError: (errors) => {
                    beep(false);
                    setFeedback({ ok: false, text: `${scanned}: ${t(Object.values(errors)[0] ?? '')}` });
                },
                onFinish: () => {
                    focus();
                    next();
                },
            },
        );
    }

    function scan(e: React.FormEvent) {
        e.preventDefault();
        const value = code.trim().toUpperCase();
        setCode('');
        if (!value) {
            return;
        }
        queue.current.push(value);
        if (!busy.current) {
            next();
        }
    }

    function checkInByHand(line: ReservationItem) {
        router.post(
            `/admin/desk/${reservation.code}/returns`,
            { item_id: line.item_id },
            {
                preserveScroll: true,
                onStart: () => setProcessing(true),
                onSuccess: () => {
                    beep(true);
                    setFeedback({ ok: true, text: t(':name devuelto a mano', { name: nameOf(line) }) });
                    setByHand(null);
                },
                onFinish: () => {
                    setProcessing(false);
                    focus();
                },
            },
        );
    }

    const ordered = [...lines].sort((a, b) => Number(!!a.returned_at) - Number(!!b.returned_at));

    return (
        <AppLayout title={`${t('Revisión de la devolución')} · ${reservation.user?.name ?? ''} #${reservation.code}`}>
            <Link href="/" className="mb-3 inline-flex items-center gap-1 text-sm text-stone-500 hover:text-stone-800">
                <ArrowLeft className="size-4" aria-hidden />
                {t('Tareas de hoy')}
            </Link>
            <div className="mb-6 flex flex-wrap items-end gap-3">
                <div className="grow">
                    <p
                        className={`text-sm font-medium ${overdue ? 'text-red-700' : 'text-stone-500'} inline-flex items-center gap-1`}
                    >
                        {overdue && <TriangleAlert className="size-4" aria-hidden />}
                        {overdue
                            ? t('Venció :date', { date: formatDateTime(reservation.ends_at) })
                            : t('Vuelve a las :time', { time: formatTime(reservation.ends_at) })}
                    </p>
                    <h1 className="text-2xl font-semibold tracking-tight">
                        {reservation.user?.name}{' '}
                        <span className="font-mono font-normal text-stone-400">#{reservation.code}</span>
                    </h1>
                </div>
                <StatusBadge status={displayStatus(reservation, now)} />
            </div>

            <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_300px]">
                <Card className="overflow-hidden">
                    {done ? (
                        <div className="flex items-center gap-3 bg-emerald-50 px-5 py-4 text-emerald-800">
                            <CircleCheck className="size-6 shrink-0" aria-hidden />
                            <div className="grow">
                                <p className="font-semibold">{t('Todo devuelto')}</p>
                                <p className="text-sm">
                                    {t('Devuelto a las :time', { time: formatTime(reservation.returned_at ?? now) })}
                                </p>
                            </div>
                            <Link href="/" className={buttonClasses('secondary')}>
                                {t('Tareas de hoy')}
                            </Link>
                        </div>
                    ) : (
                        <form onSubmit={scan} className="border-b border-stone-100 p-5">
                            <label htmlFor="scan" className="mb-2 block text-sm font-medium text-stone-700">
                                {t('Escanea cada unidad')}
                            </label>
                            <div className="relative">
                                <ScanBarcode
                                    className="pointer-events-none absolute top-1/2 left-3 size-6 -translate-y-1/2 text-brand-600"
                                    aria-hidden
                                />
                                <input
                                    id="scan"
                                    ref={input}
                                    autoFocus
                                    value={code}
                                    onChange={(e) => setCode(e.target.value)}
                                    autoComplete="off"
                                    autoCapitalize="characters"
                                    spellCheck={false}
                                    placeholder={t('Escanea o escribe el código y pulsa Enter')}
                                    className="w-full rounded-lg border-2 border-brand-300 bg-white py-3 pr-4 pl-12 font-mono text-lg tracking-wider uppercase shadow-xs outline-none placeholder:font-sans placeholder:text-base placeholder:tracking-normal placeholder:normal-case focus:border-brand-500 focus:ring-4 focus:ring-brand-100"
                                />
                            </div>
                            <p className="mt-2 text-xs text-stone-500">
                                {t(
                                    'Con la pistola láser o a mano: el código y Enter. Si una etiqueta no se lee, usa «El código no se lee».',
                                )}
                            </p>
                            {feedback && (
                                <p
                                    role="status"
                                    className={`mt-3 flex items-center gap-2 rounded-md px-3 py-2 text-sm font-medium ${feedback.ok ? 'bg-emerald-50 text-emerald-800' : 'bg-red-50 text-red-700'}`}
                                >
                                    {feedback.ok ? (
                                        <CircleCheck className="size-4 shrink-0" aria-hidden />
                                    ) : (
                                        <X className="size-4 shrink-0" aria-hidden />
                                    )}
                                    {feedback.text}
                                </p>
                            )}
                        </form>
                    )}

                    <div className="px-5 pt-4">
                        <div className="mb-1 flex justify-between text-sm">
                            <span className="font-medium">{t('Material')}</span>
                            <span className="text-stone-500">
                                {t(':done de :total devuelto', { done: back, total: lines.length })}
                            </span>
                        </div>
                        <div className="h-2 overflow-hidden rounded-full bg-stone-100">
                            <div
                                className="h-full rounded-full bg-emerald-500 transition-all duration-300"
                                style={{ width: `${lines.length ? (back / lines.length) * 100 : 0}%` }}
                            />
                        </div>
                    </div>

                    <ul className="divide-y divide-stone-100 px-5 pt-2 pb-3">
                        {ordered.map((line) => (
                            <UnitRow key={line.id} line={line} onByHand={() => setByHand(line)} />
                        ))}
                    </ul>
                </Card>

                <Card className="flex flex-col gap-3 p-4 text-sm">
                    <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-2">
                        <dt className="text-stone-500">{t('Recogida')}</dt>
                        <dd>{formatDateTime(reservation.starts_at)}</dd>
                        <dt className="text-stone-500">{t('Devolución')}</dt>
                        <dd className={overdue ? 'font-medium text-red-700' : ''}>
                            {formatDateTime(reservation.ends_at)}
                        </dd>
                        {reservation.module && (
                            <>
                                <dt className="text-stone-500">{t('Módulo')}</dt>
                                <dd>{reservation.module.code}</dd>
                            </>
                        )}
                        {reservation.notes && (
                            <>
                                <dt className="text-stone-500">{t('Notas')}</dt>
                                <dd className="whitespace-pre-line">{reservation.notes}</dd>
                            </>
                        )}
                    </dl>
                    <Link
                        href={`/reservations/${reservation.code}`}
                        className="text-brand-700 underline decoration-brand-300 underline-offset-2"
                    >
                        {t('Ver la reserva')}
                    </Link>
                    {can.return_all && !done && (
                        <Button variant="secondary" onClick={() => setReturningAll(true)}>
                            {t('Devolver todo')}
                        </Button>
                    )}
                </Card>
            </div>

            {byHand && (
                <ConfirmDialog
                    title={t('¿Devolver :name a mano?', { name: nameOf(byHand) })}
                    confirmLabel={t('Devolver a mano')}
                    processing={processing}
                    onConfirm={() => checkInByHand(byHand)}
                    onClose={() => {
                        setByHand(null);
                        focus();
                    }}
                >
                    <p>
                        {t(
                            'Comprueba que la unidad :code está aquí. Se marcará con la etiqueta estropeada para imprimir una nueva.',
                            { code: byHand.item?.code ?? '' },
                        )}
                    </p>
                </ConfirmDialog>
            )}
            {returningAll && (
                <ConfirmDialog
                    title={t('¿Devolver todo sin escanear?')}
                    confirmLabel={t('Devolver todo')}
                    processing={processing}
                    onConfirm={() =>
                        router.post(
                            `/admin/desk/${reservation.code}/returns`,
                            {},
                            {
                                preserveScroll: true,
                                onStart: () => setProcessing(true),
                                onFinish: () => {
                                    setProcessing(false);
                                    setReturningAll(false);
                                },
                            },
                        )
                    }
                    onClose={() => setReturningAll(false)}
                >
                    <p>{t('Todas las unidades que faltan se dan por devueltas sin comprobarlas una a una.')}</p>
                </ConfirmDialog>
            )}
        </AppLayout>
    );
}

function UnitRow({ line, onByHand }: { line: ReservationItem; onByHand: () => void }) {
    const components = componentSummary(line.item?.components, ' · ');
    const returned = !!line.returned_at;

    return (
        <li className="flex items-start gap-3 py-2.5">
            {returned ? (
                line.returned_by_hand ? (
                    <Hand className="mt-0.5 size-5 shrink-0 text-amber-600" aria-label={t('Devuelto a mano')} />
                ) : (
                    <CircleCheck className="mt-0.5 size-5 shrink-0 text-emerald-600" aria-label={t('Escaneado')} />
                )
            ) : (
                <span className="mt-0.5 size-5 shrink-0 rounded-full border-2 border-stone-300" aria-hidden />
            )}
            <span className="min-w-0 grow">
                <span className={`font-medium ${returned ? 'text-stone-500' : ''}`}>{nameOf(line)}</span>
                <span className="ml-2 font-mono text-xs text-stone-400">{line.item?.code}</span>
                {components && <span className="block text-xs text-stone-500">{components}</span>}
                {line.returned_by_hand && (
                    <span className="mt-0.5 block text-xs text-amber-700">
                        {t('Devuelto a mano · etiqueta estropeada')}
                    </span>
                )}
            </span>
            {returned ? (
                <span className="text-xs whitespace-nowrap text-stone-400">{formatTime(line.returned_at!)}</span>
            ) : (
                <button
                    type="button"
                    onClick={onByHand}
                    className="rounded-md px-2 py-1 text-xs whitespace-nowrap text-stone-500 hover:bg-amber-50 hover:text-amber-800"
                >
                    {t('El código no se lee')}
                </button>
            )}
        </li>
    );
}
