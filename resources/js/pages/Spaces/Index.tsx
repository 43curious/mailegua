import { useForm, usePage } from '@inertiajs/react';
import { X } from 'lucide-react';
import { useCallback, useMemo, useState } from 'react';

import {
    APPROVAL_HOURS,
    Basket,
    Period,
    ReportSection,
    ResourceRow,
    Review,
    type Step,
    Steps,
    useWhen,
    WhenCard,
} from '@/components/BookingFlow';
import BookingTabs from '@/components/BookingTabs';
import Modal from '@/components/Modal';
import { type ForWhomValue } from '@/components/People';
import Timeline from '@/components/Timeline';
import { Button, Card, Empty, Input, Select } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { formatDateTime, overlaps, toISO } from '@/lib/dates';
import { t } from '@/lib/i18n';
import { fold } from '@/lib/text';
import { type Booking, type Module, type Person, type Space, type Window } from '@/types';

interface Props {
    availability: { space: Space; bookings: Booking[] }[];
    window: Window;
    modules: Module[];
    people: Person[] | null;
}

const describe = (space: Space) =>
    [space.location, space.capacity ? `${t('Capacidad')}: ${space.capacity}` : null].filter(Boolean).join(' · ');

export default function SpacesIndex({ availability, window: view, modules, people }: Props) {
    const me = usePage().props.auth.user;
    const { when, setWhen, start, end, valid, hours } = useWhen(view);
    const [step, setStep] = useState<Step>('pick');
    const [kind, setKind] = useState('');
    const [search, setSearch] = useState('');
    const [spaceId, setSpaceId] = useState<number | null>(null);
    const [viewing, setViewing] = useState<number | null>(null);
    const [forWhom, setForWhom] = useState<ForWhomValue>({ userId: null, memberIds: [] });
    const form = useForm({ module_id: '' as number | '', notes: '' });

    const isFree = (bookings: Booking[]) =>
        valid && !bookings.some((b) => overlaps(start, end, b.starts_at, b.ends_at));

    const kinds = useMemo(() => [...new Set(availability.map((entry) => entry.space.kind))].sort(), [availability]);
    const visible = useMemo(() => {
        const query = fold(search.trim());

        return availability.filter(
            (entry) => (!kind || entry.space.kind === kind) && (!query || fold(entry.space.name).includes(query)),
        );
    }, [availability, kind, search]);

    const chosen = availability.find((entry) => entry.space.id === spaceId);
    const chosenFree = !!chosen && isFree(chosen.bookings);
    const needsApproval =
        me?.role !== 'admin' && !!chosen && (chosen.space.requires_approval || hours > APPROVAL_HOURS);
    const ready = valid && chosenFree;

    const toggle = (id: number) => setSpaceId((current) => (current === id ? null : id));
    const closeModal = useCallback(() => setViewing(null), []);
    const current = availability.find((entry) => entry.space.id === viewing);

    function go(next: Step) {
        setStep(next);
        window.scrollTo({ top: 0 });
    }

    function submit() {
        form.transform((data) => ({
            space_id: spaceId,
            starts_at: toISO(start),
            ends_at: toISO(end),
            module_id: data.module_id === '' ? null : data.module_id,
            notes: data.notes || null,
            user_id: forWhom.userId,
            member_ids: forWhom.memberIds,
        }));
        form.post('/spaces/reservations');
    }

    const chosenLine = chosen && (
        <div className="flex items-center gap-2 text-sm">
            <span className="min-w-0">
                <span className={`font-medium ${chosenFree ? '' : 'text-red-600 line-through'}`}>
                    {chosen.space.name}
                </span>
                <span className="block text-xs text-stone-500">
                    {chosen.space.kind}
                    {describe(chosen.space) && ` · ${describe(chosen.space)}`}
                </span>
            </span>
            {!chosenFree && <span className="text-xs text-red-600">{t('Ocupado')}</span>}
            <button
                type="button"
                onClick={() => setSpaceId(null)}
                className="ml-auto rounded p-1 text-stone-400 hover:bg-stone-100 hover:text-stone-700"
                aria-label={t('Quitar')}
            >
                <X className="size-3.5" aria-hidden />
            </button>
        </div>
    );

    return (
        <AppLayout title={t('Aulas y espacios')}>
            <BookingTabs active="spaces" />
            <Steps step={step} onPick={() => go('pick')} />

            {step === 'review' ? (
                <Review
                    summary={
                        <>
                            <Period start={start} end={end} endLabel={t('Final')} />
                            <ReportSection title={t('Espacio')}>{chosenLine}</ReportSection>
                        </>
                    }
                    people={people}
                    forWhom={forWhom}
                    onForWhom={setForWhom}
                    modules={modules}
                    moduleId={form.data.module_id}
                    onModule={(id) => form.setData('module_id', id)}
                    notes={form.data.notes}
                    onNotes={(notes) => form.setData('notes', notes)}
                    warning={
                        needsApproval
                            ? hours > APPROVAL_HOURS
                                ? t('Necesitará aprobación: más de 72 h.')
                                : t('Necesitará aprobación de un administrador.')
                            : null
                    }
                    errors={form.errors as Record<string, string>}
                    processing={form.processing}
                    canSubmit={ready}
                    onBack={() => go('pick')}
                    onSubmit={submit}
                />
            ) : (
                <div className="grid gap-6 lg:grid-cols-[1fr_340px]">
                    <div className="flex flex-col gap-4">
                        <WhenCard when={when} onChange={setWhen} valid={valid} endLabel={t('Final')} />

                        <div className="flex flex-wrap gap-3">
                            <Input
                                className="max-w-xs"
                                placeholder={t('Buscar')}
                                value={search}
                                onChange={(e) => setSearch(e.target.value)}
                            />
                            <Select className="max-w-xs" value={kind} onChange={(e) => setKind(e.target.value)}>
                                <option value="">{t('Todos los tipos')}</option>
                                {kinds.map((name) => (
                                    <option key={name}>{name}</option>
                                ))}
                            </Select>
                        </div>

                        {visible.length === 0 ? (
                            <Empty>{t('Sin datos todavía.')}</Empty>
                        ) : (
                            <Card className="divide-y divide-stone-100 overflow-hidden">
                                {visible.map(({ space, bookings }) => {
                                    const free = isFree(bookings);

                                    return (
                                        <ResourceRow
                                            key={space.id}
                                            title={space.name}
                                            meta={space.kind}
                                            details={describe(space) || undefined}
                                            approval={space.requires_approval}
                                            chosen={spaceId === space.id ? t('Elegido') : null}
                                            status={free ? t('Libre') : t('Ocupado')}
                                            busy={!free}
                                            onOpen={() => setViewing(space.id)}
                                        />
                                    );
                                })}
                            </Card>
                        )}
                    </div>

                    <Basket
                        count={chosen ? 1 : 0}
                        empty={t('Abre un espacio y elígelo si está libre.')}
                        problem={
                            chosen && !chosenFree
                                ? t('El espacio está ocupado en ese horario: cambia las horas o elige otro.')
                                : null
                        }
                        ready={ready}
                        onContinue={() => go('review')}
                    >
                        {chosenLine}
                    </Basket>
                </div>
            )}

            <Modal
                open={!!current}
                onClose={closeModal}
                title={current?.space.name}
                subtitle={
                    current &&
                    valid && (
                        <>
                            {formatDateTime(start)} → {formatDateTime(end)} ·{' '}
                            {isFree(current.bookings) ? t('Libre') : t('Ocupado')}
                        </>
                    )
                }
                footer={
                    <Button onClick={closeModal}>
                        {t('Listo')}
                        {current && spaceId === current.space.id && ` · ${t('Elegido')}`}
                    </Button>
                }
            >
                {current && (
                    <>
                        <p className="mb-3 text-sm text-stone-600">
                            {t('Se ve quién tiene el espacio y cuándo. Márcalo si lo quieres.')}
                        </p>
                        <Timeline
                            from={new Date(view.from)}
                            to={new Date(view.to)}
                            selection={valid ? { start, end } : null}
                            rows={[
                                {
                                    key: current.space.id,
                                    label: current.space.name,
                                    note: describe(current.space) || undefined,
                                    bookings: current.bookings,
                                    disabled: !isFree(current.bookings) && spaceId !== current.space.id,
                                    selected: spaceId === current.space.id,
                                    onSelect: () => toggle(current.space.id),
                                },
                            ]}
                        />
                    </>
                )}
            </Modal>
        </AppLayout>
    );
}
