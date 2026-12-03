export type Role = 'owner' | 'admin' | 'member';

export type OrderStatus = 'pending' | 'paid' | 'fulfilled' | 'cancelled';

export type PaymentMethod = 'cash' | 'card' | 'bank_transfer' | 'other';

export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    created_at: string;
    updated_at: string;
}

export interface WorkspaceSummary {
    id: number;
    name: string;
    slug: string;
    role: Role;
}

export interface Workspace {
    id: number;
    name: string;
    slug: string;
    currency: string;
    created_at: string;
    updated_at: string;
}

export interface Membership {
    id: number;
    workspace_id: number;
    user_id: number;
    role: Role;
    created_at: string;
    updated_at: string;
    user?: User;
    workspace?: Workspace;
}

export interface Customer {
    id: number;
    workspace_id: number;
    name: string;
    email: string | null;
    phone: string | null;
    notes: string | null;
    orders_count?: number;
    created_at: string;
    updated_at: string;
}

export interface Product {
    id: number;
    workspace_id: number;
    name: string;
    sku: string;
    description: string | null;
    price_cents: number;
    stock: number;
    active: boolean;
    created_at: string;
    updated_at: string;
}

export interface OrderItem {
    id: number;
    order_id: number;
    product_id: number | null;
    product_name: string;
    sku: string;
    unit_price_cents: number;
    quantity: number;
    line_total_cents: number;
}

export interface Payment {
    id: number;
    workspace_id: number;
    order_id: number;
    amount_cents: number;
    method: PaymentMethod;
    reference: string | null;
    paid_at: string;
    created_at: string;
}

export interface OrderEvent {
    id: number;
    order_id: number;
    type: string;
    description: string;
    created_at: string;
}

export interface Invoice {
    id: number;
    workspace_id: number;
    order_id: number;
    number: string;
    total_cents: number;
    issued_at: string;
    due_at: string | null;
    notes: string | null;
    order?: Order;
    workspace?: Workspace;
}

export interface Order {
    id: number;
    workspace_id: number;
    customer_id: number;
    number: string;
    status: OrderStatus;
    subtotal_cents: number;
    total_cents: number;
    notes: string | null;
    placed_at: string;
    created_at: string;
    updated_at: string;
    customer?: Customer;
    items?: OrderItem[];
    payments?: Payment[];
    events?: OrderEvent[];
    invoice?: Invoice | null;
    items_count?: number;
    payments_cents?: number;
}

export interface PaginatorLink {
    url: string | null;
    label: string;
    active: boolean;
}

export interface Paginator<T> {
    current_page: number;
    data: T[];
    first_page_url: string;
    from: number | null;
    last_page: number;
    last_page_url: string;
    links: PaginatorLink[];
    next_page_url: string | null;
    path: string;
    per_page: number;
    prev_page_url: string | null;
    to: number | null;
    total: number;
}

export interface SharedProps {
    name: string;
    status: string | null;
    auth: {
        user: User | null;
    };
    workspaces: WorkspaceSummary[];
    errors: Record<string, string>;
    [key: string]: unknown;
}

export interface ReportFilters {
    range: number;
}

export interface ProductTotal {
    name: string;
    sku: string;
    quantity: number;
    revenue_cents: number;
}

export interface DayTotal {
    date: string;
    revenue_cents: number;
}
