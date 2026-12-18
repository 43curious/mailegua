import { TriangleAlert, X } from 'lucide-react';
import { type ReactNode, useId, useRef, useState } from 'react';
import { createPortal } from 'react-dom';

import { fold } from '@/components/Combobox';
import { useDialog } from '@/components/Modal';
import { t } from '@/lib/i18n';

/**
 * A small window that asks before doing something that cannot be undone. With `word`, the
 * confirm button only wakes up once that word is typed, so a stray click deletes nothing.
 * Without `onConfirm` it only informs, with a single button to close it.
 */
export default function ConfirmDialog({
    title,
    children,
    word,
    confirmLabel,
    processing = false,
    onConfirm,
    onClose,
}: {
    title: string;
    children: ReactNode;
    word?: string;
    confirmLabel?: string;
    processing?: boolean;
    onConfirm?: () => void;
    onClose: () => void;
}) {
    const titleId = useId();
    const inputId = useId();
    const [typed, setTyped] = useState('');
    const input = useRef<HTMLInputElement>(null);
    const panel = useRef<HTMLDivElement>(null);

    const ready = !!onConfirm && !processing && (!word || fold(typed.trim()) === fold(word));

    useDialog(true, panel, onClose, input);

    // "Escribe :word para confirmar." with the word set apart, whatever the language puts around it.
    const [before, after] = t('Escribe :word para confirmar.', { word: '\u0000' }).split('\u0000');

    return createPortal(
        <div
            className="fixed inset-0 z-50 flex items-center justify-center p-4"
            role="alertdialog"
            aria-modal="true"
            aria-labelledby={titleId}
        >
            <div className="fixed inset-0 bg-stone-900/30 backdrop-blur-sm" onClick={onClose} aria-hidden />
            <div
                ref={panel}
                tabIndex={-1}
                className="relative w-full max-w-md overflow-hidden rounded-xl bg-white shadow-2xl outline-none"
            >
                <form
                    onSubmit={(e) => {
                        e.preventDefault();
                        if (ready) {
                            onConfirm?.();
                        }
                    }}
                >
                    <div className="flex gap-4 p-5">
                        <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-red-50">
                            <TriangleAlert className="size-5 text-red-600" aria-hidden />
                        </span>
                        <div className="min-w-0 grow">
                            <div className="flex items-start gap-2">
                                <h2 id={titleId} className="grow font-semibold text-stone-900">
                                    {title}
                                </h2>
                                <button
                                    type="button"
                                    onClick={onClose}
                                    className="-mt-1 -mr-1 rounded-md p-1 text-stone-400 hover:bg-stone-100 hover:text-stone-700"
                                    aria-label={t('Cerrar')}
                                >
                                    <X className="size-4" aria-hidden />
                                </button>
                            </div>
                            <div className="mt-2 flex flex-col gap-3 text-sm text-stone-600">{children}</div>

                            {onConfirm && word && (
                                <div className="mt-4 flex flex-col gap-1.5">
                                    <label htmlFor={inputId} className="text-sm text-stone-700">
                                        {before}
                                        <strong className="rounded bg-stone-100 px-1 font-mono text-stone-900">
                                            {word}
                                        </strong>
                                        {after}
                                    </label>
                                    <input
                                        ref={input}
                                        id={inputId}
                                        value={typed}
                                        onChange={(e) => setTyped(e.target.value)}
                                        autoComplete="off"
                                        spellCheck={false}
                                        className="w-full rounded-md border border-stone-300 bg-white px-3 py-2 text-sm shadow-xs outline-none focus:border-red-500 focus:ring-2 focus:ring-red-100"
                                    />
                                </div>
                            )}
                        </div>
                    </div>

                    <div className="flex justify-end gap-2 border-t border-stone-100 bg-stone-50 px-5 py-3">
                        <button
                            type="button"
                            onClick={onClose}
                            className="rounded-md border border-stone-300 bg-white px-3 py-2 text-sm font-medium text-stone-800 hover:bg-stone-50"
                        >
                            {onConfirm ? t('Cancelar') : t('Cerrar')}
                        </button>
                        {onConfirm && (
                            <button
                                type="submit"
                                disabled={!ready}
                                className="rounded-md bg-red-600 px-3 py-2 text-sm font-medium text-white transition hover:bg-red-700 disabled:cursor-not-allowed disabled:bg-red-600/40"
                            >
                                {confirmLabel ?? word}
                            </button>
                        )}
                    </div>
                </form>
            </div>
        </div>,
        document.body,
    );
}
