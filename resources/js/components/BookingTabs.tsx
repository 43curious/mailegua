import { Link } from '@inertiajs/react';
import { Camera, DoorOpen } from 'lucide-react';

import { t } from '@/lib/i18n';

/** Material and rooms are booked separately; this switches between the two. */
export default function BookingTabs({ active }: { active: 'material' | 'spaces' }) {
    const tabs = [
        { key: 'material', href: '/material', icon: Camera, label: t('Material') },
        { key: 'spaces', href: '/spaces', icon: DoorOpen, label: t('Aulas y espacios') },
    ] as const;

    return (
        <nav className="mb-6 inline-flex rounded-lg bg-stone-100 p-1 text-sm" aria-label={t('Reservar')}>
            {tabs.map(({ key, href, icon: Icon, label }) => (
                <Link
                    key={key}
                    href={href}
                    className={`inline-flex items-center gap-1.5 rounded-md px-4 py-1.5 font-medium transition ${active === key ? 'bg-white text-brand-700 shadow-sm' : 'text-stone-600 hover:text-stone-900'}`}
                >
                    <Icon className="size-4" aria-hidden />
                    {label}
                </Link>
            ))}
        </nav>
    );
}
