<script lang="ts">
  import { onMount } from 'svelte';
  import {
    CalendarRange,
    Ticket,
    ScanLine,
    Clock,
    Wallet,
    ArrowRight,
    CheckCircle2,
  } from '@lucide/svelte';
  import { api, type EventItem, type GateScanLog, type Order, type User } from '../../lib/api';
  import { formatDateTimeID, formatIDRStrict, orderStatusLabel } from '../../lib/format';
  import { navigate } from '../../lib/router.svelte';

  let { user }: { user?: User | null } = $props();
  const canScan = $derived(!user || ['owner', 'admin_event', 'petugas_gate'].includes(user.role));
  const canManageOrders = $derived(!user || ['owner', 'admin_event', 'kasir'].includes(user.role));
  const canManageEvents = $derived(!user || ['owner', 'admin_event'].includes(user.role));

  let loading = $state(true);
  let stats = $state({
    published_events: 0,
    tickets_active: 0,
    tickets_checked_in: 0,
    orders_awaiting_verif: 0,
    orders_pending_pay: 0,
    revenue_paid: 0,
    expenses_total: 0,
    net_balance: 0,
  });
  let events = $state<EventItem[]>([]);
  let recentOrders = $state<Order[]>([]);
  let recentScans = $state<GateScanLog[]>([]);

  onMount(async () => {
    try {
      const res = await api.get<{
        stats: typeof stats;
        events: EventItem[];
        recent_orders: Order[];
        recent_scans: GateScanLog[];
      }>('/api/admin/dashboard');
      stats = res.stats;
      events = res.events || [];
      recentOrders = res.recent_orders || [];
      recentScans = res.recent_scans || [];
    } finally {
      loading = false;
    }
  });
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D2D] font-bold">
        Command Center Promotor
      </div>
      <h1 class="text-2xl sm:text-3xl font-extrabold tracking-tight">Ringkasan Operasional SorakLive</h1>
    </div>

    <div class="flex gap-2">
      {#if canScan}
        <button
          type="button"
          onclick={() => navigate('/admin/scanner')}
          class="inline-flex items-center gap-1.5 px-4 py-2 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-bold cursor-pointer"
        >
          <ScanLine class="w-3.5 h-3.5" />
          <span>Buka Scanner Gate</span>
        </button>
      {/if}
      {#if canManageOrders}
        <button
          type="button"
          onclick={() => navigate('/admin/orders')}
          class="inline-flex items-center gap-1.5 px-4 py-2 rounded-full bg-[#FF4D2D] text-white text-xs font-bold cursor-pointer"
        >
          <span>Verifikasi Bayar ({stats.orders_awaiting_verif})</span>
        </button>
      {/if}
    </div>
  </div>

  {#if loading}
    <div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-4">
      {#each [1, 2, 3, 4] as _}
        <div class="h-28 rounded-2xl bg-[#EFEBE2] animate-pulse"></div>
      {/each}
    </div>
  {:else}
    <!-- KPI Row -->
    <div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="rounded-2xl bg-white border border-[#DFD8CA] p-5 space-y-2">
        <div class="flex items-center justify-between text-xs font-bold text-[#0F1115]/60">
          <span>Tiket Aktif & Hadir</span>
          <Ticket class="w-4 h-4 text-[#FF4D2D]" />
        </div>
        <div class="text-2xl font-mono font-extrabold">{stats.tickets_active}</div>
        <div class="text-xs text-emerald-700 font-semibold">
          {stats.tickets_checked_in} sudah check-in gate
        </div>
      </div>

      <div class="rounded-2xl bg-white border border-[#DFD8CA] p-5 space-y-2">
        <div class="flex items-center justify-between text-xs font-bold text-[#0F1115]/60">
          <span>Menunggu Verifikasi</span>
          <Clock class="w-4 h-4 text-amber-500" />
        </div>
        <div class="text-2xl font-mono font-extrabold">{stats.orders_awaiting_verif}</div>
        <div class="text-xs text-[#0F1115]/55">
          + {stats.orders_pending_pay} menunggu transfer
        </div>
      </div>

      <div class="rounded-2xl bg-[#0F1115] text-white p-5 space-y-2">
        <div class="flex items-center justify-between text-xs font-bold text-white/65">
          <span>Omzet Tiket Lunas</span>
          <Wallet class="w-4 h-4 text-[#C8F65E]" />
        </div>
        <div class="text-2xl font-mono font-extrabold text-[#C8F65E]">{formatIDRStrict(stats.revenue_paid)}</div>
        <div class="text-xs text-white/60">Saldo bersih: {formatIDRStrict(stats.net_balance)}</div>
      </div>

      <div class="rounded-2xl bg-white border border-[#DFD8CA] p-5 space-y-2">
        <div class="flex items-center justify-between text-xs font-bold text-[#0F1115]/60">
          <span>Event Tayang</span>
          <CalendarRange class="w-4 h-4 text-[#FF4D2D]" />
        </div>
        <div class="text-2xl font-mono font-extrabold">{stats.published_events}</div>
        <div class="text-xs text-[#0F1115]/55">Semua venue terhubung QR gate</div>
      </div>
    </div>

    <!-- Occupancy & Recent Orders -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
      <div class="lg:col-span-6 min-w-0 rounded-3xl bg-white border border-[#DFD8CA] p-5 space-y-4">
        <div class="flex items-center justify-between">
          <h2 class="font-bold text-base">Okupansi Penjualan & Kehadiran Event</h2>
          {#if canManageEvents}
            <button
              type="button"
              onclick={() => navigate('/admin/events')}
              class="text-xs font-bold text-[#FF4D2D] inline-flex items-center gap-1 cursor-pointer"
            >
              <span>Kelola</span>
              <ArrowRight class="w-3.5 h-3.5" />
            </button>
          {/if}
        </div>

        <div class="space-y-4">
          {#each events as ev}
            {@const pct = ev.total_quota ? Math.min(100, Math.round(((ev.total_sold || 0) / ev.total_quota) * 100)) : 0}
            <div class="rounded-2xl bg-[#FAF8F4] border border-[#E6E1D6] p-3.5 space-y-2">
              <div class="flex items-start justify-between gap-2">
                <div>
                  <div class="font-bold text-sm">{ev.title}</div>
                  <div class="text-[11px] text-[#0F1115]/60">{ev.venue_name} · {ev.venue_city}</div>
                </div>
                <span class="font-mono text-xs font-bold bg-white px-2.5 py-1 rounded-full border border-[#E6E1D6]">
                  {ev.total_sold || 0} / {ev.total_quota || 0}
                </span>
              </div>
              <div class="h-2 rounded-full bg-[#E6E1D6] overflow-hidden">
                <div class="h-full bg-[#FF4D2D] rounded-full" style={`width:${Math.max(4, pct)}%`}></div>
              </div>
              <div class="flex justify-between text-[11px] font-mono text-[#0F1115]/60">
                <span>Check-in Gate: {ev.checked_in || 0} orang</span>
                <span>{pct}% terjual</span>
              </div>
            </div>
          {/each}
        </div>
      </div>

      <div class="lg:col-span-6 space-y-6">
        <!-- Recent Orders -->
        <div class="rounded-3xl bg-white border border-[#DFD8CA] p-5 space-y-3">
          <div class="flex items-center justify-between">
            <h2 class="font-bold text-base">Pesanan Tiket Terbaru</h2>
            {#if canManageOrders}
              <button
                type="button"
                onclick={() => navigate('/admin/orders')}
                class="text-xs font-bold text-[#FF4D2D] inline-flex items-center gap-1 cursor-pointer"
              >
                <span>Semua Order</span>
                <ArrowRight class="w-3.5 h-3.5" />
              </button>
            {/if}
          </div>
          <div class="space-y-2.5">
            {#each recentOrders.slice(0, 5) as ord}
              {@const st = orderStatusLabel(ord.status)}
              <div class="rounded-2xl bg-[#FAF8F4] border border-[#E6E1D6] p-3 flex items-center justify-between gap-3">
                <div class="min-w-0">
                  <div class="flex items-center gap-2">
                    <span class="font-mono text-xs font-bold">{ord.order_code}</span>
                    <span class={`px-2 py-0.5 rounded-full text-[10px] font-bold border ${st.tone}`}>{st.text}</span>
                  </div>
                  <div class="font-bold text-xs mt-1 truncate">{ord.buyer_name} · {ord.ticket_count} tiket</div>
                </div>
                <div class="text-right shrink-0">
                  <div class="font-mono text-xs font-extrabold">{formatIDRStrict(ord.total_amount)}</div>
                  {#if canManageOrders}
                    <button
                      type="button"
                      onclick={() => navigate('/admin/orders')}
                      class="text-[11px] font-bold text-[#FF4D2D] cursor-pointer"
                    >
                      Detail
                    </button>
                  {/if}
                </div>
              </div>
            {/each}
          </div>
        </div>

        <!-- Recent Gate Activity -->
        <div class="rounded-3xl bg-white border border-[#DFD8CA] p-5 space-y-3">
          <h2 class="font-bold text-base">Aktivitas Scan Gate Terbaru</h2>
          <div class="space-y-2">
            {#each recentScans.slice(0, 4) as log}
              <div class="flex items-center justify-between gap-2 text-xs py-1.5 border-b border-[#EFECE4] last:border-0">
                <div class="flex items-center gap-2 min-w-0">
                  <CheckCircle2 class="w-4 h-4 shrink-0 {log.result === 'valid' ? 'text-emerald-600' : 'text-amber-600'}" />
                  <span class="font-bold truncate">{log.holder_name || log.scanned_code}</span>
                </div>
                <span class="font-mono text-[10px] text-[#0F1115]/60 shrink-0">
                  {log.gate_name} · {formatDateTimeID(log.scanned_at)}
                </span>
              </div>
            {:else}
              <div class="text-xs text-[#0F1115]/50">Belum ada scan terbaru.</div>
            {/each}
          </div>
        </div>
      </div>
    </div>
  {/if}
</div>
