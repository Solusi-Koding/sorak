export class ApiError extends Error {
  status: number;
  fields: Record<string, string[]>;

  constructor(status: number, message: string, fields: Record<string, string[]> = {}) {
    super(message);
    this.status = status;
    this.fields = fields;
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    credentials: 'same-origin',
    headers: {
      Accept: 'application/json',
      ...(body !== undefined ? { 'Content-Type': 'application/json' } : {}),
    },
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });

  if (res.status === 204) {
    return undefined as T;
  }

  const text = await res.text();
  let data: any = {};
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = { message: text };
    }
  }

  if (!res.ok) {
    const fields: Record<string, string[]> = {};
    if (Array.isArray(data?.errors)) {
      for (const item of data.errors) {
        if (item?.field) {
          fields[item.field] = item.messages || [item.message || 'Tidak valid'];
        }
      }
    } else if (data?.errors && typeof data.errors === 'object') {
      Object.assign(fields, data.errors);
    }

    const firstFieldMsg = Object.values(fields).flat()[0];
    const message = firstFieldMsg || data?.message || `Terjadi kesalahan (${res.status})`;
    throw new ApiError(res.status, message, fields);
  }

  return data as T;
}

export const api = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body),
  put: <T>(path: string, body?: unknown) => request<T>('PUT', path, body),
  del: <T>(path: string) => request<T>('DELETE', path),
  upload: async <T>(path: string, file: File, extra?: Record<string, string>): Promise<T> => {
    const fd = new FormData();
    fd.append('file', file);
    if (extra) {
      for (const [k, v] of Object.entries(extra)) {
        fd.append(k, v);
      }
    }
    const res = await fetch(path, { method: 'POST', credentials: 'same-origin', body: fd });
    const text = await res.text();
    let data: any = {};
    if (text) {
      try {
        data = JSON.parse(text);
      } catch {
        data = { message: text };
      }
    }
    if (!res.ok) {
      throw new ApiError(res.status, data?.message || 'Gagal mengunggah file.');
    }
    return data as T;
  },
};

export interface User {
  id: number;
  name: string;
  email: string;
  role: 'owner' | 'admin_event' | 'petugas_gate' | 'kasir' | string;
  gate_assignment: string;
  created_at?: string;
}

export interface CompanySetting {
  id: number;
  company_name: string;
  tagline: string;
  description: string;
  address: string;
  city: string;
  phone: string;
  whatsapp: string;
  email: string;
  website: string;
  npwp: string;
  bank_name: string;
  bank_account_number: string;
  bank_account_holder: string;
  qris_label: string;
  logo_url: string;
  logo_in_docs: boolean;
  order_prefix: string;
  ticket_prefix: string;
  invoice_prefix: string;
  service_fee_percent: number;
  auto_approve_free: boolean;
}

export interface Venue {
  id: number;
  code: string;
  name: string;
  city: string;
  address: string;
  venue_type: string;
  capacity: number;
  latitude: number;
  longitude: number;
  facilities_json: string;
}

export interface VenueLayoutMaster {
  id: number;
  code: string;
  name: string;
  layout_type: string;
  has_seat_map: boolean;
  seat_map_json: string;
  description: string;
}

export interface TicketTier {
  id: number;
  event_id: number;
  name: string;
  code: string;
  badge_color: string;
  price: number;
  quota: number;
  sold_count: number;
  remaining: number;
  perks: string;
  seat_prefix: string;
  max_per_order: number;
  sort_order: number;
}

export interface EventItem {
  id: number;
  title: string;
  slug: string;
  category: string;
  status: string;
  venue_id: number;
  organizer_name: string;
  tagline: string;
  description: string;
  cover_image_url: string;
  start_at: string;
  end_at: string;
  gates_json: string;
  lineup_json: string;
  has_seat_map: boolean;
  seat_map_json: string;
  is_featured: boolean;
  venue_name?: string;
  venue_city?: string;
  venue_address?: string;
  venue?: Venue;
  tiers?: TicketTier[];
  min_price?: number;
  total_quota?: number;
  total_sold?: number;
  checked_in?: number;
  occupied_seats?: string[];
  queue_info?: QueueInfo;
}

export interface QueueInfo {
  max_active: number;
  active_count: number;
  waiting_count: number;
  is_busy: boolean;
  high_demand: boolean;
}

export interface QueueStatus {
  event_id: number;
  token: string;
  status: 'admitted' | 'waiting' | 'expired';
  ticket_number: number;
  position: number;
  initial_position: number;
  ahead: number;
  waiting_count: number;
  active_count: number;
  max_active: number;
  eta_seconds: number;
  expires_in_seconds: number;
  queue_enforced: boolean;
  simulated_rush: boolean;
}

export interface TicketPass {
  id: number;
  order_id: number;
  event_id: number;
  tier_id: number;
  ticket_code: string;
  qr_token: string;
  holder_name: string;
  holder_email: string;
  seat_code: string;
  status: 'pending' | 'active' | 'checked_in' | 'cancelled' | string;
  checked_in_at?: string | null;
  checked_in_gate: string;
  checked_in_by: string;
  tier_name?: string;
  tier_code?: string;
  badge_color?: string;
  tier_price?: number;
  order_code?: string;
  order_status?: string;
  event_title?: string;
}

export interface Invoice {
  id: number;
  invoice_number: string;
  order_id?: number | null;
  event_id?: number | null;
  title: string;
  total_amount: number;
  paid_amount: number;
  status: string;
  due_date?: string | null;
  paid_at?: string | null;
  order_code?: string;
  buyer_name?: string;
  event_title?: string;
}

export interface Order {
  id: number;
  order_code: string;
  event_id: number;
  promo_code: string;
  buyer_name: string;
  buyer_email: string;
  buyer_phone: string;
  buyer_city: string;
  subtotal: number;
  discount_amount: number;
  service_fee: number;
  total_amount: number;
  status: 'pending_payment' | 'awaiting_verification' | 'paid' | 'cancelled' | string;
  payment_method: string;
  payment_proof_url: string;
  payment_note: string;
  payment_uploaded_at?: string | null;
  confirmed_at?: string | null;
  confirmed_by: string;
  notes: string;
  created_at?: string;
  event_title?: string;
  event_slug?: string;
  venue_name?: string;
  event_start_at?: string;
  ticket_count?: number;
  tickets?: TicketPass[];
  invoice?: Invoice;
}

export interface PromoCode {
  id: number;
  code: string;
  description: string;
  discount_type: 'percent' | 'fixed';
  discount_value: number;
  min_subtotal: number;
  max_discount: number;
  quota: number;
  used_count: number;
  event_id?: number | null;
  valid_until?: string | null;
  is_active: boolean;
}

export interface GateScanLog {
  id: number;
  event_id?: number | null;
  ticket_id?: number | null;
  scanned_code: string;
  gate_name: string;
  scanner_name: string;
  result: 'valid' | 'already_checked_in' | 'unpaid' | 'wrong_event' | 'cancelled' | 'invalid' | string;
  message: string;
  scanned_at: string;
  event_title?: string;
  ticket_code?: string;
  holder_name?: string;
  tier_name?: string;
}

export interface GateScanResponse {
  result: 'valid' | 'already_checked_in' | 'unpaid' | 'wrong_event' | 'cancelled' | 'invalid' | string;
  message: string;
  ticket?: TicketPass;
  order?: Order;
  event?: EventItem;
  scan_log?: GateScanLog;
}

export interface Expense {
  id: number;
  event_id?: number | null;
  category: string;
  title: string;
  vendor: string;
  amount: number;
  expense_date: string;
  notes: string;
  event_title?: string;
}

export interface GalleryPhoto {
  id: number;
  album_id: number;
  title: string;
  caption: string;
  image_url: string;
  sort_order: number;
}

export interface GalleryAlbum {
  id: number;
  title: string;
  slug: string;
  event_name: string;
  album_date: string;
  description: string;
  cover_url: string;
  is_published: boolean;
  sort_order: number;
  photos?: GalleryPhoto[];
  photo_count?: number;
}
