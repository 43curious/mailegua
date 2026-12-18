import { X } from 'lucide-react';
import { type ReactNode, useId } from 'react';

import { Combobox, fold } from '@/components/Combobox';
import { t } from '@/lib/i18n';
import { type Person } from '@/types';

const matchesPerson = (person: Person, query: string) =>
    fold(person.name).includes(query) || fold(person.email).includes(query);

/** A text field that suggests people by name or e-mail as you type; Enter or a click picks one. */
export function PersonPicker({
    people,
    onPick,
    placeholder,
}: {
    people: Person[];
    onPick: (person: Person) => void;
    placeholder?: string;
}) {
    return (
        <Combobox
            options={people}
            matches={matchesPerson}
            onPick={onPick}
            placeholder={placeholder ?? t('Buscar persona…')}
            empty={t('No se ha encontrado a nadie.')}
            render={(person) => (
                <>
                    <span className="font-medium">{person.name}</span>
                    <span className="truncate text-xs text-stone-500">{person.email}</span>
                    <span className="ml-auto text-[11px] text-stone-400">{t(person.role)}</span>
                </>
            )}
        />
    );
}

export interface ForWhomValue {
    userId: number | null;
    memberIds: number[];
}

/** Lets loans staff book for someone else, or for a group with one person responsible. */
export function ForWhom({
    people,
    value,
    onChange,
    errors,
    meLabel,
}: {
    people: Person[];
    value: ForWhomValue;
    onChange: (value: ForWhomValue) => void;
    errors?: Record<string, string>;
    meLabel?: string;
}) {
    const byId = (id: number) => people.find((person) => person.id === id);
    const owner = value.userId ? byId(value.userId) : null;

    return (
        <div className="flex flex-col gap-4">
            <Group label={t('Para quién')} error={errors?.user_id}>
                {owner ? (
                    <Chip person={owner} onRemove={() => onChange({ ...value, userId: null })} />
                ) : (
                    <>
                        <PersonPicker
                            people={people.filter((person) => !value.memberIds.includes(person.id))}
                            onPick={(person) => onChange({ ...value, userId: person.id })}
                        />
                        {meLabel && <span className="text-xs text-stone-500">{meLabel}</span>}
                    </>
                )}
            </Group>
            <Group label={t('Grupo (opcional)')} error={errors?.member_ids}>
                <div className="flex flex-col gap-2">
                    {value.memberIds.length > 0 && (
                        <div className="flex flex-wrap gap-1.5">
                            {value.memberIds.map((id) => {
                                const person = byId(id);

                                return (
                                    person && (
                                        <Chip
                                            key={id}
                                            person={person}
                                            onRemove={() =>
                                                onChange({
                                                    ...value,
                                                    memberIds: value.memberIds.filter((m) => m !== id),
                                                })
                                            }
                                        />
                                    )
                                );
                            })}
                        </div>
                    )}
                    <PersonPicker
                        people={people.filter((p) => p.id !== value.userId && !value.memberIds.includes(p.id))}
                        placeholder={t('Añadir al grupo…')}
                        onPick={(person) => onChange({ ...value, memberIds: [...value.memberIds, person.id] })}
                    />
                </div>
            </Group>
        </div>
    );
}

/** Like Field, but a plain block: a <label> around chips and pickers sends clicks to the wrong control. */
function Group({ label, error, children }: { label: string; error?: string; children: ReactNode }) {
    const id = useId();

    return (
        <div role="group" aria-labelledby={id} className="flex flex-col gap-1 text-sm">
            <span id={id} className="font-medium text-stone-700">
                {label}
            </span>
            {children}
            {error && <span className="text-xs text-red-600">{t(error)}</span>}
        </div>
    );
}

function Chip({ person, onRemove }: { person: Person; onRemove: () => void }) {
    return (
        <span className="inline-flex items-center gap-1 self-start rounded-full border border-brand-200 bg-brand-50 py-0.5 pr-1 pl-2.5 text-sm">
            {person.name}
            <button
                type="button"
                onClick={onRemove}
                className="rounded-full p-0.5 text-stone-400 hover:bg-white hover:text-stone-700"
                aria-label={t('Quitar')}
            >
                <X className="size-3.5" aria-hidden />
            </button>
        </span>
    );
}
