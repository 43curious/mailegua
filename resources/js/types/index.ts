export type Role = 'admin' | 'irakaslea' | 'ikaslea' | 'langilea' | 'bekaduna';

export type ReservationStatus = 'pending' | 'approved' | 'rejected' | 'cancelled' | 'checked_out' | 'returned';

export type ItemStatus = 'available' | 'maintenance' | 'retired';

export interface User {
    id: number;
    name: string;
    email: string;
    role: Role;
    created_at: string;
}

export interface Product {
    id: number;
    name: string;
    category: string;
    description: string | null;
    components: string[] | null;
    requires_approval: boolean;
    items?: Item[];
    items_count?: number;
}

export interface Item {
    id: number;
    product_id: number;
    number: number;
    code: string;
    serial_number: string | null;
    purchased_on: string | null;
    components: string[] | null;
    status: ItemStatus;
    notes: string | null;
    label_damaged_at: string | null;
    product?: Product | null;
}

export interface Space {
    id: number;
    name: string;
    kind: string;
    location: string | null;
    capacity: number;
    description: string | null;
    requires_approval: boolean;
    active: boolean;
}

export interface ReservationItem {
    id: number;
    item_id: number;
    prepared_at: string | null;
    checked_out_at: string | null;
    returned_at: string | null;
    returned_by_hand: boolean;
    item?: Item | null;
}

export interface Reservation {
    id: number;
    code: string;
    kind: 'material' | 'space';
    user_id: number;
    space_id: number | null;
    starts_at: string;
    ends_at: string;
    status: ReservationStatus;
    module_id: number | null;
    module?: Module | null;
    notes: string | null;
    reviewed_at: string | null;
    review_note: string | null;
    checked_out_at: string | null;
    returned_at: string | null;
    created_at: string;
    user?: User | null;
    space?: Space | null;
    reviewer?: User | null;
    items?: ReservationItem[];
    members?: User[];
}

export interface Person {
    id: number;
    name: string;
    email: string;
    role: Role;
}

export interface UnitChoice {
    id: number;
    product_id: number;
    product: string;
    label: string;
    code: string;
    busy: boolean;
    holder: string;
}

export interface SpaceChoice {
    id: number;
    name: string;
    kind: string;
    location: string | null;
    capacity: number;
    busy: boolean;
    holder: string;
}

export interface ProductChoice {
    id: number;
    name: string;
    category: string;
}

export interface EditChoices {
    people: Person[];
    modules: Module[];
    spaces: SpaceChoice[];
    units: UnitChoice[];
    products: ProductChoice[];
}

export interface Booking {
    reservation_id: number;
    item_id?: number;
    space_id?: number;
    starts_at: string;
    ends_at: string;
    status: ReservationStatus;
    holder: string;
}

export interface ItemAvailability {
    id: number;
    number: number;
    code: string;
    label: string;
    status: ItemStatus;
    free: boolean;
    bookings: Booking[];
}

export interface ProductAvailability {
    product: Product;
    total: number;
    free: number;
    items: ItemAvailability[];
}

export interface Window {
    from: string;
    to: string;
}

export interface Notification {
    id: number;
    type: string;
    data: { code?: string; title_eu: string; body_eu: string };
    url: string | null;
    read_at: string | null;
    created_at: string;
}

export interface Toast {
    key: string;
    code?: string;
}

export interface ImportResult {
    created: number;
    updated: number;
    products: number;
    errors: string[];
}

export interface Module {
    id: number;
    code: string;
    name: string | null;
    active: boolean;
}

export type Abilities = Record<
    'inventory' | 'desk' | 'review' | 'statistics' | 'users' | 'spaces' | 'modules',
    boolean
>;

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            name: string;
            status: string | null;
            unread: number;
            auth: { user: User | null; can: Abilities };
        };
        flashDataType: {
            toast?: Toast;
            token?: string;
            import?: ImportResult;
        };
    }
}
