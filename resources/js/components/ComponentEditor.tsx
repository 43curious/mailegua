import { Minus, Plus, X } from 'lucide-react';
import { useId, useState } from 'react';

import { Button, Input } from '@/components/ui';
import { countComponents, expandComponents } from '@/lib/components';
import { t } from '@/lib/i18n';

/** The things that travel inside a unit (diffusers, adapters…), each with how many there are. */
export default function ComponentEditor({
    value,
    onChange,
    suggestions = [],
}: {
    value: string[];
    onChange: (value: string[]) => void;
    suggestions?: string[];
}) {
    const listId = useId();
    const [name, setName] = useState('');
    const lines = countComponents(value);

    const setQuantity = (index: number, quantity: number) =>
        onChange(
            expandComponents(
                lines
                    .map((line, i) => (i === index ? { ...line, quantity } : line))
                    .filter((line) => line.quantity > 0),
            ),
        );

    function add() {
        const clean = name.trim();
        if (!clean) {
            return;
        }
        const index = lines.findIndex((line) => line.name.toLowerCase() === clean.toLowerCase());
        if (index >= 0) {
            setQuantity(index, lines[index].quantity + 1);
        } else {
            onChange([...value, clean]);
        }
        setName('');
    }

    return (
        <div className="flex flex-col gap-2">
            {lines.length === 0 ? (
                <p className="rounded-md border border-dashed border-stone-300 px-3 py-2 text-sm text-stone-500">
                    {t('Sin componentes.')}
                </p>
            ) : (
                <ul className="divide-y divide-stone-100 rounded-md border border-stone-200">
                    {lines.map((line, index) => (
                        <li key={line.name} className="flex items-center gap-2 px-3 py-1.5 text-sm">
                            <span className="min-w-0 grow truncate">{line.name}</span>
                            <span className="inline-flex items-center rounded-md border border-stone-200">
                                <button
                                    type="button"
                                    className="p-1 text-stone-500 hover:bg-stone-100"
                                    onClick={() => setQuantity(index, line.quantity - 1)}
                                    aria-label={t('Uno menos')}
                                >
                                    <Minus className="size-3.5" aria-hidden />
                                </button>
                                <span className="w-7 text-center font-medium tabular-nums">{line.quantity}</span>
                                <button
                                    type="button"
                                    className="p-1 text-stone-500 hover:bg-stone-100"
                                    onClick={() => setQuantity(index, line.quantity + 1)}
                                    aria-label={t('Uno más')}
                                >
                                    <Plus className="size-3.5" aria-hidden />
                                </button>
                            </span>
                            <button
                                type="button"
                                className="rounded p-1 text-stone-400 hover:bg-stone-100 hover:text-red-600"
                                onClick={() => setQuantity(index, 0)}
                                aria-label={`${t('Quitar')} ${line.name}`}
                            >
                                <X className="size-4" aria-hidden />
                            </button>
                        </li>
                    ))}
                </ul>
            )}
            <div className="flex gap-2">
                <Input
                    list={listId}
                    value={name}
                    placeholder={t('Añadir componente…')}
                    onChange={(e) => setName(e.target.value)}
                    onKeyDown={(e) => {
                        if (e.key === 'Enter') {
                            e.preventDefault();
                            add();
                        }
                    }}
                />
                <Button variant="secondary" onClick={add} disabled={!name.trim()}>
                    <Plus className="size-4" aria-hidden />
                    {t('Añadir')}
                </Button>
            </div>
            <datalist id={listId}>
                {[...new Set(suggestions)]
                    .filter((suggestion) => !lines.some((line) => line.name === suggestion))
                    .map((suggestion) => (
                        <option key={suggestion} value={suggestion} />
                    ))}
            </datalist>
        </div>
    );
}
