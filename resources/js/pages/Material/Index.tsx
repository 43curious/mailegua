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
import { componentSummary } from '@/lib/components';
import { formatDateTime, overlaps, toISO } from '@/lib/dates';
import { t } from '@/lib/i18n';
import { fold } from '@/lib/text';
import { type ItemAvailability, type Module, type Person, type ProductAvailability, type Window } from '@/types';

interface Props {
    availability: ProductAvailability[];
    window: Window;
    modules: Module[];
    people: Person[] | null;
}

type Line = { entry: ProductAvailability; items: ItemAvailability[] };

export default function MaterialIndex({ availability, window: view, modules, people }: Props) {
    const me = usePage().props.auth.user;
    const { when, setWhen, start, end, valid, hours } = useWhen(view);
    const [step, setStep] = useState<Step>('pick');
    const [category, setCategory] = useState('');
    const [search, setSearch] = useState('');
    const [picked, setPicked] = useState<number[]>([]);
    const [viewing, setViewing] = useState<number | null>(null);
    const [forWhom, setForWhom] = useState<ForWhomValue>({ userId: null, memberIds: [] });
    const form = useForm({ module_id: '' as number | '', notes: '' });

    const pickedSet = useMemo(() => new Set(picked), [picked]);
    const startTime = start.getTime();
    const endTime = end.getTime();

    const isFree = useCallback(
        (item: ItemAvailability) =>
            valid &&
            item.status === 'available' &&
            !item.bookings.some((b) => overlaps(start, end, b.starts_at, b.ends_at)),
        // eslint-disable-next-line react-hooks/exhaustive-deps
        [valid, startTime, endTime],
    );

    const categories = useMemo(
        () => [...new Set(availability.map((entry) => entry.product.category))].sort(),
        [availability],
    );
    const visible = useMemo(() => {
        const query = fold(search.trim());

        return availability.filter(
            (entry) =>
                (!category || entry.product.category === category) &&
                (!query || fold(entry.product.name).includes(query)),
        );
    }, [availability, category, search]);

    const basket: Line[] = useMemo(
        () =>
            availability
                .map((entry) => ({ entry, items: entry.items.filter((item) => pickedSet.has(item.id)) }))
                .filter(({ items }) => items.length > 0),
        [availability, pickedSet],
    );
    const busyCount = useMemo(
        () => basket.reduce((sum, { items }) => sum + items.filter((item) => !isFree(item)).length, 0),
        [basket, isFree],
    );
    const needsApproval =
        me?.role !== 'admin' && (hours > APPROVAL_HOURS || basket.some(({ entry }) => entry.product.requires_approval));
    const ready = valid && picked.length > 0 && busyCount === 0;

    const toggle = (id: number) => setPicked((ids) => (ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id]));
    const closeModal = useCallback(() => setViewing(null), []);
    const current = availability.find((entry) => entry.product.id === viewing);
    const chosenIn = (entry: ProductAvailability) => entry.items.filter((item) => pickedSet.has(item.id)).length;

    function go(next: Step) {
        setStep(next);
        window.scrollTo({ top: 0 });
    }

    function submit() {
        form.transform((data) => ({
            starts_at: toISO(start),
            ends_at: toISO(end),
            module_id: data.module_id === '' ? null : data.module_id,
            notes: data.notes || null,
            user_id: forWhom.userId,
            member_ids: forWhom.memberIds,
            lines: basket.map(({ entry, items }) => ({
                product_id: entry.product.id,
                quantity: items.length,
                item_ids: items.map((item) => item.id),
            })),
        }));
        form.post('/material/reservations');
    }

    return (
        <AppLayout title={t('Material')}>
            <BookingTabs active="material" />
            <Steps step={step} onPick={() => go('pick')} />

            {step === 'review' ? (
                <Review
                    summary={
                        <>
                            <Period start={start} end={end} endLabel={t('Devolución')} />
                            <ReportSection title={t('Material')}>
                                <Lines basket={basket} isFree={isFree} onRemove={toggle} detailed />
                            </ReportSection>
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
                        <WhenCard when={when} onChange={setWhen} valid={valid} endLabel={t('Devolución')} />

                        <div className="flex flex-wrap gap-3">
                            <Input
                                className="max-w-xs"
                                placeholder={t('Buscar')}
                                value={search}
                                onChange={(e) => setSearch(e.target.value)}
                            />
                            <Select className="max-w-xs" value={category} onChange={(e) => setCategory(e.target.value)}>
                                <option value="">{t('Todas las categorías')}</option>
                                {categories.map((name) => (
                                    <option key={name}>{name}</option>
                                ))}
                            </Select>
                        </div>

                        {visible.length === 0 ? (
                            <Empty>{t('Sin datos todavía.')}</Empty>
                        ) : (
                            <Card className="divide-y divide-stone-100 overflow-hidden">
                                {visible.map((entry) => {
                                    const free = entry.items.filter(isFree).length;
                                    const mine = chosenIn(entry);

                                    return (
                                        <ResourceRow
                                            key={entry.product.id}
                                            title={entry.product.name}
                                            meta={entry.product.category}
                                            details={
                                                (entry.product.components?.length ?? 0) > 0
                                                    ? t('Componentes: :list', {
                                                          list: componentSummary(entry.product.components),
                                                      })
                                                    : undefined
                                            }
                                            approval={entry.product.requires_approval}
                                            chosen={mine > 0 ? t(':count elegidas', { count: mine }) : null}
                                            status={t(':free de :total libres', { free, total: entry.total })}
                                            busy={free === 0}
                                            onOpen={() => setViewing(entry.product.id)}
                                        />
                                    );
                                })}
                            </Card>
                        )}
                    </div>

                    <Basket
                        count={picked.length}
                        empty={t('Abre un material y elige las unidades que quieras.')}
                        problem={busyCount > 0 ? t('Quita las unidades ocupadas o cambia las fechas.') : null}
                        ready={ready}
                        onContinue={() => go('review')}
                    >
                        <Lines basket={basket} isFree={isFree} onRemove={toggle} />
                    </Basket>
                </div>
            )}

            <Modal
                open={!!current}
                onClose={closeModal}
                title={current?.product.name}
                subtitle={
                    current &&
                    valid && (
                        <>
                            {formatDateTime(start)} → {formatDateTime(end)} ·{' '}
                            {t(':free de :total libres', {
                                free: current.items.filter(isFree).length,
                                total: current.total,
                            })}
                        </>
                    )
                }
                footer={
                    <Button onClick={closeModal}>
                        {t('Listo')}
                        {current && ` · ${t(':count elegidas', { count: chosenIn(current) })}`}
                    </Button>
                }
            >
                {current && (
                    <>
                        <p className="mb-3 text-sm text-stone-600">
                            {t('Cada fila es una unidad: se ve quién la tiene y cuándo. Marca las que quieras.')}
                        </p>
                        <Timeline
                            from={new Date(view.from)}
                            to={new Date(view.to)}
                            selection={valid ? { start, end } : null}
                            rows={current.items.map((item) => ({
                                key: item.id,
                                label: item.label,
                                bookings: item.bookings,
                                disabled: !isFree(item) && !picked.includes(item.id),
                                note: item.status !== 'available' ? t(item.status) : undefined,
                                selected: picked.includes(item.id),
                                onSelect: () => toggle(item.id),
                            }))}
                        />
                    </>
                )}
            </Modal>
        </AppLayout>
    );
}

function Lines({
    basket,
    isFree,
    onRemove,
    detailed,
}: {
    basket: Line[];
    isFree: (item: ItemAvailability) => boolean;
    onRemove: (id: number) => void;
    detailed?: boolean;
}) {
    return (
        <ul className="flex flex-col gap-3 text-sm">
            {basket.map(({ entry, items }) => (
                <li key={entry.product.id}>
                    <p className="font-medium">
                        {entry.product.name}
                        {detailed && <span className="ml-2 font-normal text-stone-500">× {items.length}</span>}
                    </p>
                    {detailed && (entry.product.components?.length ?? 0) > 0 && (
                        <p className="text-xs text-stone-500">
                            {t('Componentes: :list', { list: componentSummary(entry.product.components) })}
                        </p>
                    )}
                    <ul className="mt-1 flex flex-col gap-0.5">
                        {items.map((item) => {
                            const free = isFree(item);

                            return (
                                <li key={item.id} className="flex items-center gap-2 pl-3 text-stone-600">
                                    <span className={free ? '' : 'text-red-600 line-through'}>{item.label}</span>
                                    <span className="font-mono text-[11px] text-stone-400">{item.code}</span>
                                    {!free && <span className="text-xs text-red-600">{t('Ocupada')}</span>}
                                    <button
                                        type="button"
                                        onClick={() => onRemove(item.id)}
                                        className="ml-auto rounded p-1 text-stone-400 hover:bg-stone-100 hover:text-stone-700"
                                        aria-label={t('Quitar')}
                                    >
                                        <X className="size-3.5" aria-hidden />
                                    </button>
                                </li>
                            );
                        })}
                    </ul>
                </li>
            ))}
        </ul>
    );
}
