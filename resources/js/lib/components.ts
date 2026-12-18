/**
 * A unit's components are stored as a plain list where a repeated name means several of it
 * ("Difusorea", "Difusorea" is two diffusers). These turn that list into counted lines and back.
 */
export interface ComponentLine {
    name: string;
    quantity: number;
}

export function countComponents(list: string[] | null | undefined): ComponentLine[] {
    const lines: ComponentLine[] = [];
    for (const name of list ?? []) {
        const line = lines.find((l) => l.name === name);
        if (line) {
            line.quantity++;
        } else {
            lines.push({ name, quantity: 1 });
        }
    }

    return lines;
}

export function expandComponents(lines: ComponentLine[]): string[] {
    return lines.flatMap((line) => Array<string>(line.quantity).fill(line.name));
}

/** "2× Difusorea, Adaptadorea" */
export function componentSummary(list: string[] | null | undefined, separator = ', '): string {
    return countComponents(list)
        .map((line) => (line.quantity > 1 ? `${line.quantity}× ${line.name}` : line.name))
        .join(separator);
}
