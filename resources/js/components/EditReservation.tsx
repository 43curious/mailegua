import { router, useForm } from '@inertiajs/react';
import { Camera, LoaderCircle, Plus, TriangleAlert, X } from 'lucide-react';
import { type ReactNode, useEffect, useMemo, useRef, useState } from 'react';

import { whenOf, WhenFields } from '@/components/BookingFlow';
import { Combobox, fold } from '@/components/Combobox';
import { ModuleSelect } from '@/components/Modules';
import { ForWhom } from '@/components/People';
import { itemLabel } from '@/components/ReservationCard';
import { Button, Card, ErrorList, Select } from '@/components/ui';
import { formatDateTime, hoursBetween, toISO } from '@/lib/dates';
import { t } from '@/lib/i18n';
import {
    type EditChoices,
    type Module,
    type Person,
    type ProductChoice,
    type Reservation,
    type UnitChoice,
} from '@/types';

/** Errors shown beside their own field; the rest go in the list beside the save button. */
const inlineErrors = ['starts_at', 'ends_at', 'user_id', 'member_ids', 'module_id', 'notes', 'item_ids'];

const matchesProduct = (product: ProductChoice, query: string) =>
    fold(product.name).includes(query) || fold(product.category).includes(query);

/** A unit beside its product's name needs only its number: "Kamara 1 10" reads as "#10". */
const shortLabel = (unit: UnitChoice) =>
    unit.label.startsWith(`${unit.product} `) ? `#${unit.label.slice(unit.product.length + 1)}` : unit.label;

/**
 * The reservation page in edit mode, for administrators: who, when, and which units or room.
 * What is free is worked out for the times being edited, and reloads as they change.
 */
export default function EditReservation({
    reservation,
    choices,
    onDone,
}: {
    reservation: Reservation;
    choices: EditChoices;
    onDone: () => void;
}) {
    const material = reservation.kind === 'material';
    const handedOut = reservation.status === 'checked_out';
    const originalWhen = useMemo(
        () => whenOf(new Date(reservation.starts_at), new Date(reservation.ends_at)),
        [reservation.starts_at, reservation.ends_at],
    );
    const originalUnits = useMemo(() => (reservation.items ?? []).map((line) => line.item_id), [reservation.items]);
    const originalMembers = (reservation.members ?? []).map((member) => member.id);

    const [when, setWhen] = useState(originalWhen);
    const [added, setAdded] = useState<number[]>([]);
    const [checking, setChecking] = useState(false);
    const [notice, setNotice] = useState('');
    const form = useForm({
        user_id: reservation.user_id as number | null,
        member_ids: originalMembers,
        module_id: (reservation.module_id ?? '') as number | '',
        notes: reservation.notes ?? '',
        item_ids: originalUnits,
        space_id: reservation.space_id,
    });

    const start = new Date(`${when.startDay}T${when.startTime}`);
    const end = new Date(`${when.endDay}T${when.endTime}`);
    const valid = !Number.isNaN(start.getTime()) && !Number.isNaN(end.getTime()) && end > start;

    const keyOf = (from: Date, to: Date, extra: number[]) => `${toISO(from)}|${toISO(to)}|${extra.join(',')}`;
    const originalKey = keyOf(new Date(reservation.starts_at), new Date(reservation.ends_at), []);
    const key = valid ? keyOf(start, end, added) : null;
    const loaded = useRef(originalKey);
    // Products added before their units were loaded: each gets a unit once they arrive.
    const pending = useRef<ProductChoice[]>([]);
    // The selection as of the last change, so picks made from callbacks never work on a stale copy.
    const itemIds = useRef(form.data.item_ids);
    useEffect(() => {
        itemIds.current = form.data.item_ids;
    }, [form.data.item_ids]);

    useEffect(() => {
        if (!key || key === loaded.current) {
            return;
        }

        const timer = window.setTimeout(() => {
            router.reload({
                data: { start: toISO(start), end: toISO(end), add: added.join(',') || undefined },
                only: ['choices'],
                preserveUrl: true,
                onStart: () => setChecking(true),
                onFinish: () => setChecking(false),
                onSuccess: (page) => {
                    loaded.current = key;
                    const fresh = (page.props.choices as EditChoices).units ?? [];
                    const ready = pending.current.filter((p) => fresh.some((u) => u.product_id === p.id));
                    pending.current = pending.current.filter((p) => !ready.includes(p));
                    const notices = ready.map((product) => pickFree(product, fresh)).filter(Boolean);
                    setNotice(notices.join(' '));
                },
            });
        }, 250);

        return () => window.clearTimeout(timer);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [key]);

    const units = choices.units ?? [];
    // Every unit this edit may mention: the reservation's own (which the choices can leave out,
    // a retired one say) and then the choices for the edited times, which know who has what.
    const known = new Map<number, UnitChoice>();
    for (const line of reservation.items ?? []) {
        known.set(line.item_id, {
            id: line.item_id,
            product_id: line.item?.product_id ?? 0,
            product: line.item?.product?.name ?? '',
            label: itemLabel(line.item?.product?.name, line.item?.number),
            code: line.item?.code ?? '',
            busy: false,
            holder: '',
        });
    }
    for (const unit of units) {
        known.set(unit.id, unit);
    }
    // A unit blocks saving when someone else has it then, or when it is out of service and the
    // reservation did not hold it already: the server lets a reservation keep its own units.
    const blocks = (unit: UnitChoice | undefined) =>
        !!unit && unit.busy && (unit.holder !== '' || !originalUnits.includes(unit.id));

    const setItems = (ids: number[]) => {
        itemIds.current = ids;
        form.setData('item_ids', ids);
    };

    /** Adds the first free unit of the product that the reservation does not hold yet. */
    function pickFree(product: ProductChoice, from: UnitChoice[]): string {
        const unit = from.find((u) => u.product_id === product.id && !u.busy && !itemIds.current.includes(u.id));
        if (unit) {
            setItems([...itemIds.current, unit.id]);

            return '';
        }

        return t('No queda ninguna unidad libre de :name en ese horario.', { name: product.name });
    }

    function addProduct(product: ProductChoice) {
        if (units.some((unit) => unit.product_id === product.id)) {
            setNotice(pickFree(product, units));

            return;
        }
        // Its units are not loaded yet: ask for them, then pick one.
        pending.current = [...pending.current, product];
        if (!added.includes(product.id)) {
            setAdded([...added, product.id]);
        }
    }

    const remove = (id: number) => setItems(itemIds.current.filter((x) => x !== id));
    const swap = (from: number, to: number) => setItems(itemIds.current.map((id) => (id === from ? to : id)));

    function cancel() {
        // Leave the page's choices as they were for the reservation's own times.
        if (loaded.current !== originalKey) {
            router.reload({ only: ['choices'] });
        }
        onDone();
    }

    const chosenSpace = choices.spaces.find((space) => space.id === form.data.space_id);
    const clash = material
        ? form.data.item_ids.some((id) => blocks(known.get(id)))
        : (chosenSpace?.busy ?? false) && form.data.space_id !== null;

    const changes = describeChanges({
        reservation,
        when,
        originalWhen,
        start,
        end,
        data: form.data,
        originalUnits,
        originalMembers,
        known,
        people: choices.people,
        modules: choices.modules,
        spaceName: chosenSpace?.name,
    });

    const blocked =
        !valid ||
        clash ||
        checking ||
        form.processing ||
        !form.data.user_id ||
        (material && form.data.item_ids.length === 0) ||
        changes.length === 0;

    function submit() {
        form.transform((data) => ({
            ...data,
            starts_at: toISO(start),
            ends_at: toISO(end),
            module_id: data.module_id === '' ? null : data.module_id,
            notes: data.notes || null,
        }));
        form.put(`/reservations/${reservation.code}`, { preserveScroll: true, onSuccess: onDone });
    }

    const errors = form.errors as Record<string, string>;
    // Picked units grouped by product, products in the order they were first picked.
    const selection = form.data.item_ids.map((id) => known.get(id)).filter((unit): unit is UnitChoice => !!unit);
    const productOrder = [...new Set(selection.map((unit) => unit.product_id))];
    const picked = [...selection].sort(
        (a, b) =>
            productOrder.indexOf(a.product_id) - productOrder.indexOf(b.product_id) ||
            a.label.localeCompare(b.label, undefined, { numeric: true }),
    );

    return (
        <div className="grid items-start gap-6 md:grid-cols-[1fr_280px]">
            <Card className="flex flex-col gap-7 p-5">
                <Section title={material ? t('Material') : t('Espacio')} aside={checking && <Checking />}>
                    <div className={`flex flex-col gap-2 transition-opacity ${checking ? 'opacity-60' : ''}`}>
                        {clash && (
                            <p className="flex items-start gap-2 rounded-md bg-red-50 px-3 py-2 text-sm text-red-700">
                                <TriangleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />
                                {material
                                    ? t('Alguna unidad elegida está ocupada en ese horario.')
                                    : t('El espacio elegido está ocupado en ese horario.')}
                            </p>
                        )}

                        {material ? (
                            <>
                                {handedOut && (
                                    <p className="text-xs text-stone-500">
                                        {t('El material ya se ha entregado: sus unidades no se pueden cambiar.')}
                                    </p>
                                )}
                                <ul className="divide-y divide-stone-100">
                                    {picked.map((unit) => (
                                        <UnitLine
                                            key={unit.id}
                                            unit={unit}
                                            siblings={siblingsOf(unit, units)}
                                            blocking={blocks(unit)}
                                            picked={form.data.item_ids}
                                            isNew={!originalUnits.includes(unit.id)}
                                            locked={handedOut}
                                            onSwap={(to) => swap(unit.id, to)}
                                            onRemove={() => remove(unit.id)}
                                            onMore={() =>
                                                addProduct({ id: unit.product_id, name: unit.product, category: '' })
                                            }
                                        />
                                    ))}
                                    {picked.length === 0 && (
                                        <li className="py-2 text-sm text-stone-500">{t('Sin material.')}</li>
                                    )}
                                </ul>
                                {!handedOut && (
                                    <div className="flex items-center gap-2">
                                        <Plus className="size-4 shrink-0 text-stone-400" aria-hidden />
                                        <div className="grow">
                                            <Combobox
                                                options={choices.products}
                                                matches={matchesProduct}
                                                onPick={addProduct}
                                                placeholder={t('Añadir material…')}
                                                empty={t('No se ha encontrado nada.')}
                                                render={(product) => (
                                                    <>
                                                        <span className="font-medium">{product.name}</span>
                                                        <span className="ml-auto text-xs text-stone-400">
                                                            {product.category}
                                                        </span>
                                                    </>
                                                )}
                                            />
                                        </div>
                                    </div>
                                )}
                                {notice && <p className="text-xs text-amber-700">{notice}</p>}
                                <FieldError error={errors.item_ids} />
                            </>
                        ) : (
                            <div className="flex flex-col gap-1">
                                <Select
                                    value={form.data.space_id ?? ''}
                                    onChange={(e) => form.setData('space_id', Number(e.target.value))}
                                    aria-label={t('Espacio')}
                                >
                                    {choices.spaces.map((space) => (
                                        <option
                                            key={space.id}
                                            value={space.id}
                                            disabled={space.busy && space.id !== form.data.space_id}
                                        >
                                            {space.name}
                                            {space.busy ? ` — ${t('Ocupado')}` : ''}
                                        </option>
                                    ))}
                                </Select>
                                {chosenSpace && (
                                    <p className="flex flex-wrap gap-x-3 text-xs text-stone-500">
                                        <span>
                                            {[
                                                chosenSpace.kind,
                                                chosenSpace.location,
                                                chosenSpace.capacity && `${t('Capacidad')}: ${chosenSpace.capacity}`,
                                            ]
                                                .filter(Boolean)
                                                .join(' · ')}
                                        </span>
                                        <Availability
                                            busy={chosenSpace.busy}
                                            holder={chosenSpace.holder}
                                            blocking={chosenSpace.busy}
                                        />
                                    </p>
                                )}
                            </div>
                        )}
                    </div>
                </Section>

                <Section title={t('Cuándo')}>
                    <WhenFields when={when} onChange={setWhen} endLabel={material ? t('Devolución') : t('Final')} />
                    {valid ? (
                        <p className="mt-2 text-xs text-stone-500">
                            {t(':hours h', { hours: Math.round(hoursBetween(start, end)) })}
                        </p>
                    ) : (
                        <p className="mt-2 text-sm text-red-600">{t('El final debe ser posterior al inicio.')}</p>
                    )}
                    <FieldError error={errors.starts_at ?? errors.ends_at} />
                </Section>

                <Section title={t('Para quién')}>
                    <ForWhom
                        people={choices.people}
                        value={{ userId: form.data.user_id, memberIds: form.data.member_ids }}
                        onChange={(value) =>
                            form.setData((data) => ({ ...data, user_id: value.userId, member_ids: value.memberIds }))
                        }
                        errors={errors}
                    />
                </Section>

                <div className="grid gap-6 sm:grid-cols-2">
                    <Section title={t('Módulo')}>
                        <ModuleSelect
                            modules={choices.modules}
                            value={form.data.module_id}
                            onChange={(id) => form.setData('module_id', id)}
                        />
                        <FieldError error={errors.module_id} />
                    </Section>
                    <Section title={t('Notas')}>
                        <textarea
                            rows={2}
                            value={form.data.notes}
                            onChange={(e) => form.setData('notes', e.target.value)}
                            aria-label={t('Notas')}
                            className="w-full rounded-md border border-stone-300 bg-white px-3 py-2 text-sm shadow-xs outline-none focus:border-brand-500 focus:ring-2 focus:ring-brand-100"
                        />
                        <FieldError error={errors.notes} />
                    </Section>
                </div>
            </Card>

            <Card className="flex flex-col gap-3 p-4 md:sticky md:top-4">
                <h2 className="text-xs font-semibold tracking-wide text-stone-500 uppercase">{t('Cambios')}</h2>
                {changes.length === 0 ? (
                    <p className="text-sm text-stone-500">{t('Sin cambios')}</p>
                ) : (
                    <ul className="flex flex-col gap-1 text-sm">
                        {changes.map((change, index) => (
                            <li
                                key={index}
                                className={
                                    change.tone === 'add'
                                        ? 'text-emerald-700'
                                        : change.tone === 'remove'
                                          ? 'text-red-700'
                                          : ''
                                }
                            >
                                {change.text}
                            </li>
                        ))}
                    </ul>
                )}
                <ErrorList
                    errors={Object.fromEntries(
                        Object.entries(errors).filter(([field]) => !inlineErrors.includes(field)),
                    )}
                />
                <Button disabled={blocked} onClick={submit}>
                    {t('Guardar cambios')}
                </Button>
                <Button variant="secondary" onClick={cancel}>
                    {t('Cancelar')}
                </Button>
            </Card>
        </div>
    );
}

function Section({ title, aside, children }: { title: string; aside?: ReactNode; children: ReactNode }) {
    return (
        <section>
            <div className="mb-2 flex items-center gap-2">
                <h3 className="text-xs font-semibold tracking-wide text-stone-500 uppercase">{title}</h3>
                <span className="ml-auto">{aside}</span>
            </div>
            {children}
        </section>
    );
}

function Checking() {
    return (
        <span className="inline-flex items-center gap-1 text-xs text-stone-500">
            <LoaderCircle className="size-3.5 animate-spin" aria-hidden />
            {t('Comprobando disponibilidad…')}
        </span>
    );
}

function FieldError({ error }: { error?: string }) {
    return error ? <p className="mt-1 text-xs text-red-600">{t(error)}</p> : null;
}

/** Who has it in the edited times, or that it is free. */
function Availability({ busy, holder, blocking }: { busy: boolean; holder: string; blocking: boolean }) {
    if (!busy) {
        return <span className="text-xs whitespace-nowrap text-emerald-700">{t('Libre')}</span>;
    }

    return (
        <span className={`truncate text-xs font-medium ${blocking ? 'text-red-700' : 'text-amber-700'}`}>
            {holder ? t('Ocupada por :name', { name: holder }) : t('No disponible')}
        </span>
    );
}

/** One unit the reservation holds: which one (switchable), whether it is free, and − / + to change how many. */
function UnitLine({
    unit,
    siblings,
    picked,
    isNew,
    blocking,
    locked,
    onSwap,
    onRemove,
    onMore,
}: {
    unit: UnitChoice;
    siblings: UnitChoice[];
    picked: number[];
    isNew: boolean;
    blocking: boolean;
    locked: boolean;
    onSwap: (to: number) => void;
    onRemove: () => void;
    onMore: () => void;
}) {
    const iconButton = 'rounded p-1 text-stone-400 hover:bg-stone-100 hover:text-stone-800';

    return (
        <li className={`flex items-center gap-3 py-2 text-sm ${blocking ? 'text-red-700' : ''}`}>
            <Camera className="size-4 shrink-0 text-stone-400" aria-hidden />
            <span className="min-w-0 grow truncate font-medium">
                {unit.product}
                {isNew && (
                    <span className="ml-2 rounded-full bg-emerald-50 px-1.5 py-0.5 text-[11px] font-normal text-emerald-700">
                        {t('Nueva')}
                    </span>
                )}
            </span>
            {locked ? (
                <span className="font-mono text-xs text-stone-500">{shortLabel(unit)}</span>
            ) : (
                <Select
                    className="w-24 py-1 text-xs"
                    value={unit.id}
                    onChange={(e) => onSwap(Number(e.target.value))}
                    aria-label={`${unit.product}: ${t('Unidad')}`}
                >
                    {siblings.map((sibling) => (
                        <option
                            key={sibling.id}
                            value={sibling.id}
                            disabled={sibling.id !== unit.id && (sibling.busy || picked.includes(sibling.id))}
                        >
                            {shortLabel(sibling)}
                        </option>
                    ))}
                </Select>
            )}
            <span className="w-28 text-right">
                <Availability busy={unit.busy} holder={unit.holder} blocking={blocking} />
            </span>
            {!locked && (
                <span className="flex">
                    <button type="button" className={iconButton} onClick={onMore} title={t('Uno más')}>
                        <Plus className="size-4" aria-hidden />
                        <span className="sr-only">{t('Uno más')}</span>
                    </button>
                    <button
                        type="button"
                        className={`${iconButton} hover:text-red-600`}
                        onClick={onRemove}
                        title={t('Quitar')}
                    >
                        <X className="size-4" aria-hidden />
                        <span className="sr-only">{t('Quitar')}</span>
                    </button>
                </span>
            )}
        </li>
    );
}

/** The units a line can switch to: its product's, and always the line's own unit. */
function siblingsOf(unit: UnitChoice, units: UnitChoice[]): UnitChoice[] {
    const siblings = units.filter((u) => u.product_id === unit.product_id);

    return siblings.some((u) => u.id === unit.id) ? siblings : [unit, ...siblings];
}

interface Change {
    text: string;
    tone?: 'add' | 'remove';
}

/**
 * What saving will do, spelled out. Per product, a unit taken out and another put in read as
 * one switch ("Kamara: #10 → #09"); what is left over reads as added or removed.
 */
function describeChanges({
    reservation,
    when,
    originalWhen,
    start,
    end,
    data,
    originalUnits,
    originalMembers,
    known,
    people,
    modules,
    spaceName,
}: {
    reservation: Reservation;
    when: ReturnType<typeof whenOf>;
    originalWhen: ReturnType<typeof whenOf>;
    start: Date;
    end: Date;
    data: {
        user_id: number | null;
        member_ids: number[];
        module_id: number | '';
        notes: string;
        item_ids: number[];
        space_id: number | null;
    };
    originalUnits: number[];
    originalMembers: number[];
    known: Map<number, UnitChoice>;
    people: Person[];
    modules: Module[];
    spaceName?: string;
}): Change[] {
    const changes: Change[] = [];
    const name = (id: number | null) => people.find((person) => person.id === id)?.name ?? '';

    if (
        !Number.isNaN(start.getTime()) &&
        !Number.isNaN(end.getTime()) &&
        (when.startDay !== originalWhen.startDay ||
            when.startTime !== originalWhen.startTime ||
            when.endDay !== originalWhen.endDay ||
            when.endTime !== originalWhen.endTime)
    ) {
        changes.push({ text: `${t('Fechas')}: ${formatDateTime(start)} → ${formatDateTime(end)}` });
    }
    if (data.user_id !== reservation.user_id && data.user_id) {
        changes.push({ text: `${t('Para quién')}: ${name(data.user_id)}` });
    }
    for (const id of data.member_ids.filter((m) => !originalMembers.includes(m))) {
        changes.push({ text: `${t('Grupo')}: + ${name(id)}`, tone: 'add' });
    }
    for (const id of originalMembers.filter((m) => !data.member_ids.includes(m))) {
        changes.push({ text: `${t('Grupo')}: − ${name(id)}`, tone: 'remove' });
    }

    const short = (id: number) => {
        const unit = known.get(id);

        return unit ? shortLabel(unit) : `#${id}`;
    };
    const productOf = (id: number) => known.get(id)?.product_id ?? 0;
    const products = [...new Set([...originalUnits, ...data.item_ids].map(productOf))];
    for (const productId of products) {
        const out = originalUnits.filter((id) => productOf(id) === productId && !data.item_ids.includes(id));
        const into = data.item_ids.filter((id) => productOf(id) === productId && !originalUnits.includes(id));
        const product = known.get(out[0] ?? into[0])?.product ?? '';
        const switched = Math.min(out.length, into.length);
        for (let i = 0; i < switched; i++) {
            changes.push({ text: `${product}: ${short(out[i])} → ${short(into[i])}` });
        }
        for (const id of into.slice(switched)) {
            changes.push({ text: `+ ${product} ${short(id)}`, tone: 'add' });
        }
        for (const id of out.slice(switched)) {
            changes.push({ text: `− ${product} ${short(id)}`, tone: 'remove' });
        }
    }

    if (data.space_id !== reservation.space_id) {
        changes.push({ text: `${t('Espacio')}: ${spaceName ?? ''}` });
    }
    if (data.module_id !== (reservation.module_id ?? '')) {
        const module = modules.find((m) => m.id === data.module_id);
        changes.push({ text: `${t('Módulo')}: ${module ? module.code : t('Sin módulo')}` });
    }
    if (data.notes !== (reservation.notes ?? '')) {
        changes.push({ text: t('Notas') });
    }

    return changes;
}
