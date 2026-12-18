import { router } from '@inertiajs/react';
import { ArrowLeft, ArrowRight, Check, ChevronRight, ShoppingBasket } from 'lucide-react';
import { type ReactNode, useEffect, useRef, useState } from 'react';

import { ModuleSelect } from '@/components/Modules';
import { ForWhom, type ForWhomValue } from '@/components/People';
import { Button, Card, ErrorList, Field, Input, Select } from '@/components/ui';
import { addDays, formatDateTime, hoursBetween, startOfDay, toISO } from '@/lib/dates';
import { t } from '@/lib/i18n';
import { type Module, type Person, type Window } from '@/types';

export type Step = 'pick' | 'review';

export const APPROVAL_HOURS = 72;

/** Quarter-hour slots from 08:30 to 18:30, the service's opening hours. */
export const SLOTS = Array.from({ length: 41 }, (_, i) => {
    const minutes = 8 * 60 + 30 + i * 15;

    return `${String(Math.floor(minutes / 60)).padStart(2, '0')}:${String(minutes % 60).padStart(2, '0')}`;
});

export interface When {
    startDay: string;
    startTime: string;
    endDay: string;
    endTime: string;
}

const pad = (n: number) => String(n).padStart(2, '0');
const isoDay = (date: Date) => `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
const nearestSlot = (time: string) => SLOTS.find((slot) => slot >= time) ?? SLOTS[SLOTS.length - 1];

function initialWhen(): When {
    const params = new URLSearchParams(window.location.search);
    const [startDay, startTime] = (params.get('start') ?? '').split('T');
    const [endDay, endTime] = (params.get('end') ?? '').split('T');
    if (startDay && startTime && endDay && endTime) {
        return { startDay, startTime: nearestSlot(startTime), endDay, endTime: nearestSlot(endTime) };
    }

    const now = new Date();
    const next = `${pad(now.getHours() + 1)}:00`;
    const day = next <= '16:30' ? now : addDays(now, 1);
    const start = next <= '16:30' ? nearestSlot(next) : '10:00';
    const end = SLOTS[Math.min(SLOTS.indexOf(start) + 8, SLOTS.length - 1)];

    return { startDay: isoDay(day), startTime: start, endDay: isoDay(day), endTime: end };
}

/**
 * The booking times, shared by material and rooms. Changing them reloads who has what
 * in the window from the start day to the end day.
 */
export function useWhen(view?: Window) {
    const [when, setWhen] = useState(initialWhen);
    const start = new Date(`${when.startDay}T${when.startTime}`);
    const end = new Date(`${when.endDay}T${when.endTime}`);
    const valid = !Number.isNaN(start.getTime()) && !Number.isNaN(end.getTime()) && end > start;
    const loaded = useRef<[number, number] | null>(
        view ? [new Date(view.from).getTime(), new Date(view.to).getTime()] : null,
    );

    useEffect(() => {
        if (view) {
            loaded.current = [new Date(view.from).getTime(), new Date(view.to).getTime()];
        }
    }, [view]);

    useEffect(() => {
        if (!valid) {
            return;
        }

        const fromDate = startOfDay(start);
        const toDate = addDays(startOfDay(end), 1);
        if (loaded.current && loaded.current[0] <= fromDate.getTime() && loaded.current[1] >= toDate.getTime()) {
            return;
        }

        const timer = window.setTimeout(() => {
            router.reload({
                data: {
                    from: toISO(fromDate),
                    to: toISO(toDate),
                    start: `${when.startDay}T${when.startTime}`,
                    end: `${when.endDay}T${when.endTime}`,
                },
                only: ['availability', 'window'],
                onSuccess: () => {
                    loaded.current = [fromDate.getTime(), toDate.getTime()];
                },
            });
        }, 250);

        return () => window.clearTimeout(timer);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [when.startDay, when.startTime, when.endDay, when.endTime]);

    return { when, setWhen, start, end, valid, hours: valid ? hoursBetween(start, end) : 0 };
}

/** The When of a start and an end, for forms that start from existing times. */
export function whenOf(start: Date, end: Date): When {
    const time = (date: Date) => `${pad(date.getHours())}:${pad(date.getMinutes())}`;

    return { startDay: isoDay(start), startTime: time(start), endDay: isoDay(end), endTime: time(end) };
}

/** Start and end, each a day and a quarter-hour slot; the end moves with the start. */
export function WhenFields({
    when,
    onChange,
    endLabel,
}: {
    when: When;
    onChange: (when: When) => void;
    endLabel: string;
}) {
    const half = (label: string, day: string, time: string, set: (day: string, time: string) => void, min?: string) => (
        <div className="flex flex-col gap-1 text-sm">
            <span className="font-medium text-stone-700">{label}</span>
            <div className="grid grid-cols-[minmax(0,1fr)_6.5rem] gap-2">
                <Input
                    type="date"
                    value={day}
                    min={min}
                    onChange={(e) => set(e.target.value, time)}
                    aria-label={label}
                />
                <Select value={time} onChange={(e) => set(day, e.target.value)} aria-label={label}>
                    {/* A time set outside the opening hours stays choosable rather than silently moving. */}
                    {(SLOTS.includes(time) ? SLOTS : [...SLOTS, time].sort()).map((slot) => (
                        <option key={slot}>{slot}</option>
                    ))}
                </Select>
            </div>
        </div>
    );

    return (
        <div className="grid gap-4 sm:grid-cols-2">
            {half(t('Fecha de inicio'), when.startDay, when.startTime, (day, time) =>
                onChange({
                    startDay: day,
                    startTime: time,
                    // The end moves with the start, so a one-day booking stays one day.
                    endDay: when.endDay <= when.startDay || when.endDay < day ? day : when.endDay,
                    endTime: when.endTime,
                }),
            )}
            {half(
                endLabel,
                when.endDay,
                when.endTime,
                (day, time) => onChange({ ...when, endDay: day, endTime: time }),
                when.startDay,
            )}
        </div>
    );
}

/** The booking page's card around the start and end fields. */
export function WhenCard({
    when,
    onChange,
    valid,
    endLabel,
}: {
    when: When;
    onChange: (when: When) => void;
    valid: boolean;
    endLabel: string;
}) {
    return (
        <Card className="p-4">
            <h2 className="mb-3 font-semibold">{t('¿Cuándo lo necesitas?')}</h2>
            <WhenFields when={when} onChange={onChange} endLabel={endLabel} />
            {!valid && <p className="mt-2 text-sm text-red-600">{t('El final debe ser posterior al inicio.')}</p>}
        </Card>
    );
}

/** One row of the catalogue: opens the panel that shows who has it and when. */
export function ResourceRow({
    title,
    meta,
    details,
    approval,
    chosen,
    status,
    busy,
    onOpen,
}: {
    title: string;
    meta?: string;
    details?: string;
    approval?: boolean;
    chosen?: string | null;
    status: string;
    busy: boolean;
    onOpen: () => void;
}) {
    return (
        <button
            type="button"
            onClick={onOpen}
            className="group flex w-full items-center gap-3 px-4 py-3 text-left transition hover:bg-brand-50"
        >
            <span className="min-w-0 grow">
                <span className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
                    <span className="font-semibold text-brand-700 underline decoration-brand-300 underline-offset-4 group-hover:decoration-brand-700">
                        {title}
                    </span>
                    {meta && <span className="text-xs text-stone-500">{meta}</span>}
                    {approval && (
                        <span className="rounded-full bg-amber-50 px-2 py-0.5 text-xs text-amber-800">
                            {t('Requiere aprobación')}
                        </span>
                    )}
                </span>
                {details && <span className="mt-0.5 block truncate text-xs text-stone-500">{details}</span>}
            </span>
            {chosen && (
                <span className="rounded-full bg-brand-600 px-2 py-0.5 text-xs font-semibold whitespace-nowrap text-white">
                    {chosen}
                </span>
            )}
            <span className={`text-sm whitespace-nowrap ${busy ? 'text-red-600' : 'text-stone-600'}`}>{status}</span>
            <ChevronRight className="size-4 shrink-0 text-stone-300 group-hover:text-brand-600" aria-hidden />
        </button>
    );
}

/** The basket beside the catalogue, and the way on to step two. */
export function Basket({
    count,
    empty,
    problem,
    ready,
    onContinue,
    children,
}: {
    count: number;
    empty: string;
    problem?: string | null;
    ready: boolean;
    onContinue: () => void;
    children: ReactNode;
}) {
    return (
        <aside className="lg:sticky lg:top-4 lg:self-start">
            <Card className="flex flex-col gap-4 p-4">
                <h2 className="flex items-center gap-2 font-semibold">
                    <ShoppingBasket className="size-5 text-brand-600" aria-hidden />
                    {t('Cesta')}
                    {count > 0 && <span className="ml-auto text-sm font-normal text-stone-500">{count}</span>}
                </h2>
                {count === 0 ? <p className="text-sm text-stone-500">{empty}</p> : children}
                {problem && <p className="rounded-md bg-red-50 p-2 text-xs text-red-700">{problem}</p>}
                <Button onClick={onContinue} disabled={!ready}>
                    {t('Continuar')}
                    <ArrowRight className="size-4" aria-hidden />
                </Button>
            </Card>
        </aside>
    );
}

/** The two steps of a booking: first choose what, then check it and say who and what for. */
export function Steps({ step, onPick }: { step: Step; onPick: () => void }) {
    const item = (index: number, label: string, current: boolean, done: boolean, onClick?: () => void) => (
        <button
            type="button"
            disabled={!onClick}
            onClick={onClick}
            className={`inline-flex items-center gap-2 ${current ? 'font-semibold text-stone-900' : 'text-stone-500'} ${onClick ? 'hover:text-brand-700' : ''}`}
        >
            <span
                className={`grid size-6 place-items-center rounded-full text-xs ${current ? 'bg-brand-600 text-white' : done ? 'bg-brand-100 text-brand-700' : 'bg-stone-200 text-stone-600'}`}
            >
                {done ? <Check className="size-3.5" aria-hidden /> : index}
            </span>
            {label}
        </button>
    );

    return (
        <ol className="mb-6 flex items-center gap-3 text-sm">
            <li>{item(1, t('Elegir'), step === 'pick', step === 'review', step === 'review' ? onPick : undefined)}</li>
            <li aria-hidden className="h-px w-10 bg-stone-300" />
            <li>{item(2, t('Revisar y confirmar'), step === 'review', false)}</li>
        </ol>
    );
}

/** Start and end side by side, in bold, with the length underneath. */
export function Period({ start, end, endLabel }: { start: Date; end: Date; endLabel: string }) {
    const hours = hoursBetween(start, end);

    return (
        <div className="rounded-lg border border-stone-200">
            <div className="grid grid-cols-2 divide-x divide-stone-200">
                <div className="p-4">
                    <p className="text-xs font-medium tracking-wide text-stone-500 uppercase">{t('Fecha de inicio')}</p>
                    <p className="mt-1 text-base font-bold">{formatDateTime(start)}</p>
                </div>
                <div className="p-4">
                    <p className="text-xs font-medium tracking-wide text-stone-500 uppercase">{endLabel}</p>
                    <p className="mt-1 text-base font-bold">{formatDateTime(end)}</p>
                </div>
            </div>
            <p className="border-t border-stone-200 bg-stone-50 px-4 py-2 text-center text-xs text-stone-600">
                {t(':hours h', { hours: Math.round(hours * 4) / 4 })}
            </p>
        </div>
    );
}

export function ReportSection({ title, children }: { title: string; children: ReactNode }) {
    return (
        <section>
            <h3 className="mb-2 border-b border-stone-100 pb-1 text-sm font-semibold text-stone-800">{title}</h3>
            {children}
        </section>
    );
}

interface ReviewProps {
    summary: ReactNode;
    people: Person[] | null;
    forWhom: ForWhomValue;
    onForWhom: (value: ForWhomValue) => void;
    modules: Module[];
    moduleId: number | '';
    onModule: (id: number | '') => void;
    notes: string;
    onNotes: (notes: string) => void;
    warning?: string | null;
    errors: Record<string, string>;
    processing: boolean;
    canSubmit: boolean;
    onBack: () => void;
    onSubmit: () => void;
}

/** Step two: the reservation as it will be made, next to who it is for, the module and notes. */
export function Review(props: ReviewProps) {
    return (
        <div className="grid gap-6 lg:grid-cols-[1fr_380px]">
            <Card className="flex flex-col gap-5 p-5">
                <h2 className="font-semibold">{t('Tu reserva')}</h2>
                {props.summary}
                {props.warning && <p className="rounded-md bg-amber-50 p-2 text-sm text-amber-800">{props.warning}</p>}
            </Card>

            <Card className="flex flex-col gap-4 p-5 lg:self-start">
                {props.people && (
                    <ForWhom
                        people={props.people}
                        value={props.forWhom}
                        onChange={props.onForWhom}
                        errors={props.errors}
                        meLabel={t('Vacío: para ti.')}
                    />
                )}

                <Field label={t('Módulo')} error={props.errors.module_id}>
                    <ModuleSelect modules={props.modules} value={props.moduleId} onChange={props.onModule} />
                </Field>
                <Field label={t('Notas (opcional)')} error={props.errors.notes}>
                    <textarea
                        className="min-h-20 rounded-md border border-stone-300 px-3 py-2 text-sm"
                        value={props.notes}
                        onChange={(e) => props.onNotes(e.target.value)}
                    />
                </Field>

                <ErrorList errors={props.errors} />

                <div className="flex justify-between gap-2">
                    <Button variant="secondary" onClick={props.onBack}>
                        <ArrowLeft className="size-4" aria-hidden />
                        {t('Atrás')}
                    </Button>
                    <Button onClick={props.onSubmit} disabled={props.processing || !props.canSubmit}>
                        {props.processing ? t('Reservando…') : t('Confirmar reserva')}
                    </Button>
                </div>
            </Card>
        </div>
    );
}
