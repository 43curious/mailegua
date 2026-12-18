import { type KeyboardEvent, type ReactNode, useId, useMemo, useState } from 'react';

import { Input } from '@/components/ui';

/** Lower case without accents, so "jose" finds "José". */
export const fold = (text: string) =>
    text
        .normalize('NFD')
        .replace(/[\u0300-\u036f]/g, '')
        .toLowerCase();

/** A text field that suggests matching options as you type; Enter or a click picks one. */
export function Combobox<T extends { id: number }>({
    options,
    matches,
    render,
    onPick,
    placeholder,
    empty,
}: {
    options: T[];
    /** Whether an option matches the query, already folded with `fold`. */
    matches: (option: T, query: string) => boolean;
    render: (option: T) => ReactNode;
    onPick: (option: T) => void;
    placeholder: string;
    empty: string;
}) {
    const listId = useId();
    const [text, setText] = useState('');
    const [open, setOpen] = useState(false);
    const [active, setActive] = useState(0);

    const found = useMemo(() => {
        const query = fold(text.trim());

        return options.filter((option) => !query || matches(option, query)).slice(0, 8);
    }, [options, matches, text]);

    function pick(option: T) {
        onPick(option);
        setText('');
        setActive(0);
        setOpen(false);
    }

    function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
        if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
            e.preventDefault();
            setOpen(true);
            const step = e.key === 'ArrowDown' ? 1 : -1;
            setActive((index) => (index + step + found.length) % Math.max(1, found.length));
        } else if (e.key === 'Enter' && open && found[active]) {
            e.preventDefault();
            pick(found[active]);
        } else if (e.key === 'Escape' && open) {
            // Close the list, not the dialog the field may be in.
            e.stopPropagation();
            setOpen(false);
        }
    }

    return (
        <div className="relative">
            <Input
                role="combobox"
                aria-expanded={open}
                aria-controls={listId}
                aria-autocomplete="list"
                aria-activedescendant={open && found[active] ? `${listId}-${found[active].id}` : undefined}
                autoComplete="off"
                value={text}
                placeholder={placeholder}
                onChange={(e) => {
                    setText(e.target.value);
                    setActive(0);
                    setOpen(true);
                }}
                onFocus={() => setOpen(true)}
                onBlur={() => setOpen(false)}
                onKeyDown={onKeyDown}
            />
            {open && (
                <ul
                    id={listId}
                    role="listbox"
                    className="absolute z-30 mt-1 max-h-72 w-full overflow-y-auto rounded-md border border-stone-200 bg-white py-1 text-sm shadow-lg"
                >
                    {found.length === 0 && <li className="px-3 py-2 text-stone-500">{empty}</li>}
                    {found.map((option, index) => (
                        <li
                            key={option.id}
                            id={`${listId}-${option.id}`}
                            role="option"
                            aria-selected={index === active}
                            onMouseDown={(e) => e.preventDefault()}
                            onMouseEnter={() => setActive(index)}
                            onClick={(e) => {
                                // Inside a <label>, the click would also go on to the label's first control.
                                e.preventDefault();
                                pick(option);
                            }}
                            className={`flex cursor-pointer items-baseline gap-2 px-3 py-1.5 ${index === active ? 'bg-brand-50' : ''}`}
                        >
                            {render(option)}
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}
