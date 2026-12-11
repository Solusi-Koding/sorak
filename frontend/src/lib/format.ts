export function formatIDR(amount: number | undefined | null): string {
  const v = Number(amount || 0);
  if (v === 0) return 'Gratis';
  return 'Rp ' + Math.round(v).toLocaleString('id-ID');
}

export function formatIDRStrict(amount: number | undefined | null): string {
  const v = Number(amount || 0);
  return 'Rp ' + Math.round(v).toLocaleString('id-ID');
}

export function formatDateID(iso?: string | null): string {
  if (!iso) return '-';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleDateString('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  });
}

export function formatDateTimeID(iso?: string | null): string {
  if (!iso) return '-';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return (
    d.toLocaleDateString('id-ID', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
    }) +
    ' · ' +
    d.toLocaleTimeString('id-ID', {
      hour: '2-digit',
      minute: '2-digit',
      hour12: false,
    }) +
    ' WIB'
  );
}

export function categoryLabel(cat: string): string {
  switch ((cat || '').toLowerCase()) {
    case 'musik':
      return 'Musik & Festival';
    case 'konferensi':
      return 'Konferensi & Tech';
    case 'olahraga':
      return 'Olahraga & Run';
    case 'seni':
      return 'Seni & Pameran';
    default:
      return cat || 'Event';
  }
}

export function orderStatusLabel(status: string): { text: string; tone: string } {
  switch (status) {
    case 'paid':
      return { text: 'Lunas / Aktif', tone: 'bg-emerald-100 text-emerald-800 border-emerald-200' };
    case 'awaiting_verification':
      return { text: 'Menunggu Verifikasi', tone: 'bg-amber-100 text-amber-800 border-amber-200' };
    case 'pending_payment':
      return { text: 'Menunggu Pembayaran', tone: 'bg-orange-100 text-orange-800 border-orange-200' };
    case 'cancelled':
      return { text: 'Dibatalkan', tone: 'bg-rose-100 text-rose-700 border-rose-200' };
    default:
      return { text: status, tone: 'bg-slate-100 text-slate-700 border-slate-200' };
  }
}

export function ticketStatusLabel(status: string): { text: string; tone: string } {
  switch (status) {
    case 'checked_in':
      return { text: 'Sudah Check-In', tone: 'bg-[#C8F65E] text-[#0F1115] border-[#0F1115]/15' };
    case 'active':
      return { text: 'Aktif Siap Scan', tone: 'bg-emerald-100 text-emerald-800 border-emerald-200' };
    case 'pending':
      return { text: 'Belum Lunas', tone: 'bg-orange-100 text-orange-800 border-orange-200' };
    case 'cancelled':
      return { text: 'Dibatalkan', tone: 'bg-rose-100 text-rose-700 border-rose-200' };
    default:
      return { text: status, tone: 'bg-slate-100 text-slate-700 border-slate-200' };
  }
}
