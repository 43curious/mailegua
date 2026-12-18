import { router, useForm } from '@inertiajs/react';
import { Pencil } from 'lucide-react';
import { useState } from 'react';

import Barcode from '@/components/Barcode';
import ConfirmDialog from '@/components/ConfirmDialog';
import EditReservation from '@/components/EditReservation';
import { itemLabel } from '@/components/ReservationCard';
import StatusBadge, { displayStatus } from '@/components/StatusBadge';
import { Button, Card, ErrorList, Field, Input, PageHeader } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { componentSummary } from '@/lib/components';
import { formatDateTime, hoursBetween } from '@/lib/dates';
import { t } from '@/lib/i18n';
import { type EditChoices, type Reservation } from '@/types';

interface Props {
    reservation: Reservation;
    can: { cancel: boolean; review: boolean; edit: boolean };
    choices?: EditChoices;
    now: string;
}

export default function ReservationShow({ reservation, can, choices, now }: Props) {
    const review = useForm({ decision: '', note: '' });
    const [editing, setEditing] = useState(false);
    const [cancelling, setCancelling] = useState(false);
    const [sending, setSending] = useState(false);

    const cancel = () =>
        router.delete(`/reservations/${reservation.code}`, {
            onStart: () => setSending(true),
            onFinish: () => setSending(false),
            onSuccess: () => setCancelling(false),
        });

    function decide(decision: 'approve' | 'reject') {
        review.transform((data) => ({ decision, note: data.note || null }));
        review.post(`/admin/reviews/${reservation.code}`);
    }

    return (
        <AppLayout title={`${reservation.user?.name ?? t('Reserva')} #${reservation.code}`}>
            <PageHeader
                title={
                    <>
                        {reservation.user?.name ?? t('Reserva')}{' '}
                        <span className="font-mono font-normal text-stone-400">#{reservation.code}</span>
                    </>
                }
            >
                <div className="flex items-center gap-3">
                    <StatusBadge status={displayStatus(reservation, now)} />
                    {can.edit && choices && !editing && (
                        <Button variant="secondary" onClick={() => setEditing(true)}>
                            <Pencil className="size-4" aria-hidden />
                            {t('Editar')}
                        </Button>
                    )}
                </div>
            </PageHeader>

            {editing && choices ? (
                <EditReservation reservation={reservation} choices={choices} onDone={() => setEditing(false)} />
            ) : (
                <div className="grid gap-6 md:grid-cols-[1fr_280px]">
                    <div className="flex flex-col gap-4">
                        <Card className="p-5">
                            <dl className="grid grid-cols-[140px_1fr] gap-y-3 text-sm">
                                <dt className="text-stone-500">{t('Código')}</dt>
                                <dd className="font-mono">#{reservation.code}</dd>
                                <dt className="text-stone-500">{t('Autor')}</dt>
                                <dd>{reservation.user?.name}</dd>
                                {(reservation.members?.length ?? 0) > 0 && (
                                    <>
                                        <dt className="text-stone-500">{t('Grupo')}</dt>
                                        <dd>{reservation.members!.map((member) => member.name).join(', ')}</dd>
                                    </>
                                )}
                                <dt className="text-stone-500">{t('Recogida')}</dt>
                                <dd>{formatDateTime(reservation.starts_at)}</dd>
                                <dt className="text-stone-500">{t('Devolución')}</dt>
                                <dd>
                                    {formatDateTime(reservation.ends_at)}{' '}
                                    <span className="text-stone-400">
                                        (
                                        {t(':hours h', {
                                            hours: Math.round(hoursBetween(reservation.starts_at, reservation.ends_at)),
                                        })}
                                        )
                                    </span>
                                </dd>
                                {reservation.module && (
                                    <>
                                        <dt className="text-stone-500">{t('Módulo')}</dt>
                                        <dd>
                                            {reservation.module.code}
                                            {reservation.module.name && ` · ${reservation.module.name}`}
                                        </dd>
                                    </>
                                )}
                                {reservation.space && (
                                    <>
                                        <dt className="text-stone-500">{t('Espacio')}</dt>
                                        <dd>
                                            {reservation.space.name}
                                            {reservation.space.location && (
                                                <span className="text-stone-500"> · {reservation.space.location}</span>
                                            )}
                                        </dd>
                                    </>
                                )}
                                {reservation.items && reservation.items.length > 0 && (
                                    <>
                                        <dt className="text-stone-500">{t('Material')}</dt>
                                        <dd>
                                            <ul className="flex flex-col gap-1">
                                                {reservation.items.map((line) => (
                                                    <li key={line.id} className="flex flex-wrap items-center gap-2">
                                                        <span className="font-medium">
                                                            {itemLabel(line.item?.product?.name, line.item?.number)}
                                                        </span>
                                                        <span className="font-mono text-xs text-stone-400">
                                                            {line.item?.code}
                                                        </span>
                                                        {line.returned_at && <StatusBadge status="returned" />}
                                                        {!line.returned_at && line.checked_out_at && (
                                                            <StatusBadge status="checked_out" />
                                                        )}
                                                        {(line.item?.components?.length ?? 0) > 0 && (
                                                            <span className="w-full text-xs text-stone-500">
                                                                {t('Componentes: :list', {
                                                                    list: componentSummary(line.item!.components),
                                                                })}
                                                            </span>
                                                        )}
                                                    </li>
                                                ))}
                                            </ul>
                                        </dd>
                                    </>
                                )}
                                {reservation.notes && (
                                    <>
                                        <dt className="text-stone-500">{t('Notas')}</dt>
                                        <dd className="whitespace-pre-line">{reservation.notes}</dd>
                                    </>
                                )}
                                {reservation.reviewer && (
                                    <>
                                        <dt className="text-stone-500">{t('Estado')}</dt>
                                        <dd>
                                            {t('Revisado por :name', { name: reservation.reviewer.name })}
                                            {reservation.review_note && (
                                                <p className="text-stone-600">“{reservation.review_note}”</p>
                                            )}
                                        </dd>
                                    </>
                                )}
                            </dl>
                        </Card>
                    </div>

                    <div className="flex flex-col gap-4">
                        <Card className="flex flex-col items-center gap-2 p-4">
                            <Barcode value={reservation.code} />
                            <p className="text-center text-xs text-stone-500">
                                {t('Presenta este código en el mostrador.')}
                            </p>
                        </Card>

                        {can.review && (
                            <Card className="flex flex-col gap-3 p-4">
                                <Field label={t('Motivo (opcional)')}>
                                    <Input
                                        value={review.data.note}
                                        onChange={(e) => review.setData('note', e.target.value)}
                                    />
                                </Field>
                                <ErrorList errors={review.errors as Record<string, string>} />
                                <div className="flex gap-2">
                                    <Button
                                        className="grow"
                                        disabled={review.processing}
                                        onClick={() => decide('approve')}
                                    >
                                        {t('Aprobar')}
                                    </Button>
                                    <Button
                                        className="grow"
                                        variant="danger"
                                        disabled={review.processing}
                                        onClick={() => decide('reject')}
                                    >
                                        {t('Rechazar')}
                                    </Button>
                                </div>
                            </Card>
                        )}

                        {can.cancel && (
                            <Button variant="danger" onClick={() => setCancelling(true)}>
                                {t('Cancelar reserva')}
                            </Button>
                        )}
                    </div>
                </div>
            )}
            {cancelling && (
                <ConfirmDialog
                    title={t('¿Cancelar la reserva #:code?', { code: reservation.code })}
                    word={t('Borrar')}
                    confirmLabel={t('Cancelar reserva')}
                    processing={sending}
                    onConfirm={cancel}
                    onClose={() => setCancelling(false)}
                >
                    <p>
                        {t(
                            ':name recibirá un aviso y lo reservado queda libre para otras personas. No se puede deshacer.',
                            {
                                name: reservation.user?.name ?? '',
                            },
                        )}
                    </p>
                </ConfirmDialog>
            )}
        </AppLayout>
    );
}
