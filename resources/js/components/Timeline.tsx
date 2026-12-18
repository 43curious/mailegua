import { type ReactNode } from 'react';

import { formatDay, formatTime } from '@/lib/dates';
import { type Booking } from '@/types';

export interface TimelineRow {
    key: string | number;
    label: ReactNode;
    bookings: Booking[];
    disabled?: boolean;
    note?: string;
    selected?: boolean;
    onSelect?: () => void;
}

interface Props {
    from: Date;
    to: Date;
    rows: TimelineRow[];
    /** The times being booked, lightly shaded so people see what overlaps them. */
    selection?: { start: Date; end: Date } | null;
}

/**
 * Shows who has each unit (or space) and when, inside a window. Rows with onSelect are
 * picked by clicking them.
 */
export default function Timeline({ from, to, rows, selection }: Props) {
    const span = to.getTime() - from.getTime();
    const pct = (date: Date) =>
        span <= 0 ? 0 : Math.min(100, Math.max(0, ((date.getTime() - from.getTime()) / span) * 100));
    const ticks = buildTicks(from, to);
    const majorTicks = ticks.filter((tick) => tick.major);

    return (
        <div className="overflow-x-auto">
            <div className="min-w-[640px] text-xs">
                <div className="relative ml-44 h-6 border-b border-stone-200">
                    {ticks.map((tick) => (
                        <span
                            key={tick.date.getTime()}
                            className={`absolute -translate-x-1/2 whitespace-nowrap ${tick.major ? 'font-medium text-stone-700' : 'text-stone-400'}`}
                            style={{ left: `${pct(tick.date)}%` }}
                        >
                            {tick.major && span > 36 * 3_600_000 ? formatDay(tick.date) : formatTime(tick.date)}
                        </span>
                    ))}
                </div>

                {rows.map((row) => {
                    const clickable = !!row.onSelect && !row.disabled;

                    return (
                        <div
                            key={row.key}
                            onClick={clickable ? row.onSelect : undefined}
                            className={`flex h-9 items-stretch border-b border-stone-100 ${row.disabled ? 'opacity-50' : ''} ${clickable ? 'cursor-pointer hover:bg-brand-50' : ''} ${row.selected ? 'bg-brand-50' : ''}`}
                        >
                            <div className="flex w-44 shrink-0 items-center gap-2 pr-2">
                                {row.onSelect && (
                                    <input
                                        type="checkbox"
                                        className="size-4 accent-brand-600"
                                        checked={!!row.selected}
                                        disabled={row.disabled}
                                        onChange={row.onSelect}
                                        onClick={(e) => e.stopPropagation()}
                                    />
                                )}
                                <span className="flex min-w-0 flex-col">
                                    <span
                                        className={`truncate ${row.selected ? 'font-semibold text-brand-700' : 'text-stone-700'}`}
                                    >
                                        {row.label}
                                    </span>
                                    {row.note && (
                                        <span className="truncate text-[10px] text-stone-500">{row.note}</span>
                                    )}
                                </span>
                            </div>
                            <div className="relative grow">
                                {selection && (
                                    <div
                                        className="pointer-events-none absolute inset-y-0 bg-brand-100/50"
                                        style={{
                                            left: `${pct(selection.start)}%`,
                                            width: `${pct(selection.end) - pct(selection.start)}%`,
                                        }}
                                    />
                                )}
                                {majorTicks.map((tick) => (
                                    <div
                                        key={tick.date.getTime()}
                                        className="absolute inset-y-0 border-l border-stone-100"
                                        style={{ left: `${pct(tick.date)}%` }}
                                    />
                                ))}
                                {row.bookings.map((booking) => {
                                    const start = new Date(booking.starts_at);
                                    const end = new Date(booking.ends_at);

                                    return (
                                        <div
                                            key={`${booking.reservation_id}-${booking.starts_at}`}
                                            title={`${booking.holder} · ${formatTime(start)}–${formatTime(end)}`}
                                            className="absolute inset-y-1.5 flex items-center overflow-hidden rounded bg-stone-600 px-1.5 text-[10px] font-medium whitespace-nowrap text-white"
                                            style={{
                                                left: `${pct(start)}%`,
                                                width: `${Math.max(0.6, pct(end) - pct(start))}%`,
                                            }}
                                        >
                                            {booking.holder}
                                        </div>
                                    );
                                })}
                            </div>
                        </div>
                    );
                })}
            </div>
        </div>
    );
}

function buildTicks(from: Date, to: Date): { date: Date; major: boolean }[] {
    const hours = (to.getTime() - from.getTime()) / 3_600_000;
    const step = hours <= 30 ? 2 : hours <= 24 * 4 ? 6 : 24;
    const ticks: { date: Date; major: boolean }[] = [];

    const cursor = new Date(from);
    cursor.setMinutes(0, 0, 0);
    while (cursor <= to && (cursor < from || cursor.getHours() % step !== 0)) {
        cursor.setHours(cursor.getHours() + 1);
    }
    while (cursor <= to) {
        ticks.push({
            date: new Date(cursor),
            major: hours <= 30 ? cursor.getHours() % 6 === 0 : cursor.getHours() === 0,
        });
        if (step === 24) {
            cursor.setDate(cursor.getDate() + 1);
            cursor.setHours(0, 0, 0, 0);
        } else {
            cursor.setHours(cursor.getHours() + step);
        }
    }

    return ticks;
}
