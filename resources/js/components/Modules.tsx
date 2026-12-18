import { router } from '@inertiajs/react';
import { GraduationCap, X } from 'lucide-react';
import { useState } from 'react';

import ConfirmDialog from '@/components/ConfirmDialog';
import { Button, Select } from '@/components/ui';
import { t } from '@/lib/i18n';
import { type Module } from '@/types';

export function ModuleSelect({
    modules,
    value,
    onChange,
    empty,
    className,
}: {
    modules: Module[];
    value: number | '';
    onChange: (id: number | '') => void;
    empty?: string;
    className?: string;
}) {
    return (
        <Select
            className={className}
            value={value}
            onChange={(e) => onChange(e.target.value === '' ? '' : Number(e.target.value))}
        >
            <option value="">{empty ?? t('Sin módulo')}</option>
            {(modules ?? []).map((module) => (
                <option key={module.id} value={module.id}>
                    {module.name ? `${module.code} · ${module.name}` : module.code}
                </option>
            ))}
        </Select>
    );
}

/** Tracks which reservations are ticked for a batch action, by code. */
export function useSelection() {
    const [codes, setCodes] = useState<string[]>([]);

    return {
        codes,
        has: (code: string) => codes.includes(code),
        toggle: (code: string) =>
            setCodes((current) => (current.includes(code) ? current.filter((c) => c !== code) : [...current, code])),
        setAll: (all: string[], on: boolean) => setCodes(on ? all : []),
        clear: () => setCodes([]),
    };
}

/** The bar that files the ticked reservations under a module. */
export function ModuleBatchBar({ modules, codes, onDone }: { modules: Module[]; codes: string[]; onDone: () => void }) {
    const [moduleId, setModuleId] = useState<number | ''>('');
    const [processing, setProcessing] = useState(false);
    const [asking, setAsking] = useState(false);
    // The bar stays mounted so it can slide away; while it does, it keeps showing the last count.
    const [count, setCount] = useState(codes.length);
    const open = codes.length > 0;
    if (open && codes.length !== count) {
        setCount(codes.length);
    }

    const assign = (id: number | null) =>
        router.post(
            '/admin/module-assignments',
            { codes, module_id: id },
            {
                preserveScroll: true,
                onStart: () => setProcessing(true),
                onFinish: () => setProcessing(false),
                onSuccess: () => {
                    setAsking(false);
                    onDone();
                },
            },
        );

    return (
        <div
            inert={!open}
            aria-hidden={!open}
            className={`no-print pointer-events-none fixed inset-x-0 bottom-4 z-40 flex justify-center px-4 transition duration-200 ease-in-out motion-reduce:transition-none ${open ? 'translate-y-0 opacity-100' : 'translate-y-[calc(100%+1rem)] opacity-0'}`}
        >
            <div className="pointer-events-auto flex flex-wrap items-center gap-3 rounded-xl border border-stone-200 bg-white px-4 py-3 text-sm text-stone-800 shadow-xl">
                <GraduationCap className="size-5 text-brand-600" aria-hidden />
                <span className="font-medium">{t(':count reservas seleccionadas', { count })}</span>
                <ModuleSelect
                    className="w-56"
                    modules={modules}
                    value={moduleId}
                    onChange={setModuleId}
                    empty={t('Elige un módulo…')}
                />
                <Button disabled={moduleId === '' || processing} onClick={() => moduleId !== '' && assign(moduleId)}>
                    {t('Asignar módulo')}
                </Button>
                <button
                    type="button"
                    className="rounded-md px-2 py-1.5 text-stone-600 hover:bg-stone-100"
                    disabled={processing}
                    onClick={() => setAsking(true)}
                >
                    {t('Quitar módulo')}
                </button>
                <button
                    type="button"
                    className="rounded-md p-1.5 text-stone-400 hover:bg-stone-100 hover:text-stone-700"
                    onClick={onDone}
                    aria-label={t('Cancelar')}
                    title={t('Cancelar')}
                >
                    <X className="size-4" aria-hidden />
                </button>
            </div>
            {asking && (
                <ConfirmDialog
                    title={t('¿Quitar el módulo de estas reservas?')}
                    confirmLabel={t('Quitar módulo')}
                    processing={processing}
                    onConfirm={() => assign(null)}
                    onClose={() => setAsking(false)}
                >
                    <p>{t(':count reservas seleccionadas', { count })}</p>
                </ConfirmDialog>
            )}
        </div>
    );
}
