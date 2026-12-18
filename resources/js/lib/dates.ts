const locale = 'eu-ES';

const dateTimeFormatter = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' });
const dayFormatter = new Intl.DateTimeFormat(locale, { weekday: 'short', day: 'numeric', month: 'short' });
const timeFormatter = new Intl.DateTimeFormat(locale, { hour: '2-digit', minute: '2-digit' });

function parseDate(value: string | Date): Date {
    if (value instanceof Date) {
        return value;
    }
    // Parse date-only strings as local midnight so they don't shift a day west of UTC.
    if (/^\d{4}-\d{2}-\d{2}$/.test(value)) {
        return new Date(`${value}T00:00:00`);
    }

    return new Date(value);
}

/** Value for an <input type="datetime-local"> in the browser's time zone. */
export function toInput(date: Date): string {
    const pad = (n: number) => String(n).padStart(2, '0');

    return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

/** RFC 3339 in UTC with whole seconds, the format the server validates. */
export function toISO(date: Date): string {
    return date.toISOString().replace(/\.\d{3}Z$/, 'Z');
}

export function fromInput(value: string): Date {
    return new Date(value);
}

export function startOfDay(date: Date): Date {
    const d = new Date(date);
    d.setHours(0, 0, 0, 0);

    return d;
}

export function addDays(date: Date, days: number): Date {
    const d = new Date(date);
    d.setDate(d.getDate() + days);

    return d;
}

export function formatDateTime(value: string | Date): string {
    const date = parseDate(value);

    return Number.isNaN(date.getTime()) ? '' : dateTimeFormatter.format(date);
}

export function formatDay(value: string | Date): string {
    const date = parseDate(value);

    return Number.isNaN(date.getTime()) ? '' : dayFormatter.format(date);
}

export function formatTime(value: string | Date): string {
    const date = parseDate(value);

    return Number.isNaN(date.getTime()) ? '' : timeFormatter.format(date);
}

export function hoursBetween(start: string | Date, end: string | Date): number {
    return (new Date(end).getTime() - new Date(start).getTime()) / 3_600_000;
}

export function overlaps(aStart: Date, aEnd: Date, bStart: string, bEnd: string): boolean {
    return aStart < new Date(bEnd) && aEnd > new Date(bStart);
}
