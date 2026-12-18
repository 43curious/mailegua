import { X } from 'lucide-react';
import { type ReactNode, type RefObject, useEffect, useId, useRef } from 'react';
import { createPortal } from 'react-dom';

import { t } from '@/lib/i18n';

const FOCUSABLE =
    'a[href], button:not([disabled]), textarea:not([disabled]), input:not([disabled]), select:not([disabled]), [tabindex]:not([tabindex="-1"])';

const dialogStack: symbol[] = [];
let savedOverflow = '';

/**
 * Coordinates stacked dialogs: locks body scroll while any dialog is open, closes only the
 * topmost dialog on Escape, traps Tab focus inside the panel, and restores focus on close.
 */
export function useDialog(
    open: boolean,
    panel: RefObject<HTMLElement | null>,
    onClose: () => void,
    initialFocus?: RefObject<HTMLElement | null>,
) {
    // Callers pass a new onClose on every render; the effect must not rerun (and refocus) for that.
    const close = useRef(onClose);
    useEffect(() => {
        close.current = onClose;
    });

    useEffect(() => {
        if (!open) {
            return;
        }

        const id = Symbol();
        const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
        if (dialogStack.length === 0) {
            savedOverflow = document.body.style.overflow;
            document.body.style.overflow = 'hidden';
        }
        dialogStack.push(id);

        const onKey = (e: KeyboardEvent) => {
            if (dialogStack[dialogStack.length - 1] !== id) {
                return;
            }
            if (e.key === 'Escape') {
                e.preventDefault();
                close.current();

                return;
            }
            if (e.key === 'Tab' && panel.current) {
                const items = Array.from(panel.current.querySelectorAll<HTMLElement>(FOCUSABLE)).filter(
                    (el) => el.offsetParent !== null,
                );
                if (items.length === 0) {
                    e.preventDefault();
                    panel.current.focus();

                    return;
                }
                const first = items[0];
                const last = items[items.length - 1];
                if (e.shiftKey && (document.activeElement === first || document.activeElement === panel.current)) {
                    e.preventDefault();
                    last.focus();
                } else if (!e.shiftKey && document.activeElement === last) {
                    e.preventDefault();
                    first.focus();
                }
            }
        };

        document.addEventListener('keydown', onKey);
        (initialFocus?.current ?? panel.current)?.focus();

        return () => {
            document.removeEventListener('keydown', onKey);
            const idx = dialogStack.indexOf(id);
            if (idx >= 0) {
                dialogStack.splice(idx, 1);
            }
            if (dialogStack.length === 0) {
                document.body.style.overflow = savedOverflow;
            }
            if (previous && document.contains(previous)) {
                previous.focus();
            }
        };
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [open]);
}

interface Props {
    open: boolean;
    onClose: () => void;
    title: ReactNode;
    subtitle?: ReactNode;
    footer?: ReactNode;
    children: ReactNode;
}

/** A panel over the page, which is blurred behind it. Escape or a click outside closes it. */
export default function Modal({ open, onClose, title, subtitle, footer, children }: Props) {
    const titleId = useId();
    const panel = useRef<HTMLDivElement>(null);

    useDialog(open, panel, onClose);

    if (!open) {
        return null;
    }

    return createPortal(
        <div
            className="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto p-4 sm:p-10"
            role="dialog"
            aria-modal="true"
            aria-labelledby={titleId}
        >
            <div className="fixed inset-0 bg-stone-900/30 backdrop-blur-sm" onClick={onClose} aria-hidden />
            <div
                ref={panel}
                tabIndex={-1}
                className="relative flex w-full max-w-5xl flex-col rounded-xl bg-white shadow-2xl outline-none"
            >
                <header className="flex items-start gap-4 border-b border-stone-100 px-5 py-4">
                    <div className="grow">
                        <h2 id={titleId} className="text-lg font-semibold">
                            {title}
                        </h2>
                        {subtitle && <div className="text-sm text-stone-500">{subtitle}</div>}
                    </div>
                    <button
                        type="button"
                        onClick={onClose}
                        className="rounded-md p-1.5 text-stone-400 hover:bg-stone-100 hover:text-stone-700"
                        aria-label={t('Cerrar')}
                    >
                        <X className="size-5" aria-hidden />
                    </button>
                </header>
                <div className="p-5">{children}</div>
                {footer && (
                    <footer className="flex items-center justify-end gap-3 border-t border-stone-100 px-5 py-3">
                        {footer}
                    </footer>
                )}
            </div>
        </div>,
        document.body,
    );
}
