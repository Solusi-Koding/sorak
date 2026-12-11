<script lang="ts">
  import { onMount } from 'svelte';
  import {
    CheckCircle2,
    XCircle,
    FileDown,
    Eye,
    Search,
    Plus,
    X,
  } from '@lucide/svelte';
  import { api, ApiError, type EventItem, type Order } from '../../lib/api';
  import { formatDateTimeID, formatIDRStrict, orderStatusLabel } from '../../lib/format';

  let orders = $state<Order[]>([]);
  let events = $state<EventItem[]>([]);
  let loading = $state(true);
  let statusFilter = $state('all');
  let search = $state('');

  let inspectOrder = $state<Order | null>(null);
  let actionBusy = $state(false);
  let actionMsg = $state('');
  let pageToast = $state('');

  // Quick Box Office Order Modal
  let showCreateModal = $state(false);
  let posEventId = $state(0);
  let posTierId = $state(0);
  let posQty = $state(1);
  let posBuyerName = $state('');
  let posBuyerEmail = $state('');
  let posBuyerPhone = $state('');
  let posMarkPaid = $state(true);
  let posError = $state('');

  const posEvent = $derived(events.find((e) => e.id === posEventId) || null);

  onMount(async () => {
    await loadAll();
  });

  async function loadAll() {
    loading = true;
    try {
      const [oRes, eRes] = await Promise.all([
        api.get<{ orders: Order[] }>('/api/admin/orders'),
        api.get<{ events: EventItem[] }>('/api/admin/events'),
      ]);
      orders = oRes.orders || [];
      events = eRes.events || [];
      if (events.length > 0 && posEventId === 0) {
        posEventId = events[0].id;
        posTierId = events[0].tiers?.[0]?.id || 0;
      }
    } finally {
      loading = false;
    }
  }

  const filtered = $derived.by(() => {
    const q = search.trim().toLowerCase();
    return orders.filter((o) => {
      if (statusFilter !== 'all' && o.status !== statusFilter) return false;
      if (q) {
        const hay = `${o.order_code} ${o.buyer_name} ${o.buyer_email} ${o.buyer_phone} ${o.event_title}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
  });

  async function confirmPayment(ord: Order) {
    actionBusy = true;
    actionMsg = '';
    pageToast = '';
    try {
      const res = await api.post<{ order: Order }>(`/api/admin/orders/${ord.id}/confirm-payment`, {
        note: 'Terverifikasi lunas oleh kasir/admin',
      });
      if (inspectOrder?.id === ord.id) {
        inspectOrder = res.order;
        actionMsg = `Pembayaran ${ord.order_code} dikonfirmasi! E-Ticket QR aktif.`;
      } else {
        pageToast = `Pembayaran ${ord.order_code} dikonfirmasi! E-Ticket QR aktif.`;
      }
      await loadAll();
    } catch (e: any) {
      actionMsg = e instanceof ApiError ? e.message : 'Gagal konfirmasi.';
    } finally {
      actionBusy = false;
    }
  }

  async function cancelOrder(ord: Order) {
    if (!confirm(`Batalkan pesanan ${ord.order_code} dan kembalikan kuota kursi/tiket?`)) return;
    actionBusy = true;
    try {
      const res = await api.post<{ order: Order }>(`/api/admin/orders/${ord.id}/cancel`, {
        reason: 'Dibatalkan oleh admin box office',
      });
      if (inspectOrder?.id === ord.id) {
        inspectOrder = res.order;
      } else {
        pageToast = `Pesanan ${ord.order_code} dibatalkan dan kuota dikembalikan.`;
      }
      await loadAll();
    } catch (e: any) {
      alert(e instanceof ApiError ? e.message : 'Gagal membatalkan.');
    } finally {
      actionBusy = false;
    }
  }

  async function submitPosOrder(e: Event) {
    e.preventDefault();
    posError = '';
    if (!posEventId || !posTierId) {
      posError = 'Pilih event dan tier terlebih dahulu.';
      return;
    }
    actionBusy = true;
    try {
      await api.post('/api/admin/orders', {
        event_id: posEventId,
        buyer_name: posBuyerName,
        buyer_email: posBuyerEmail,
        buyer_phone: posBuyerPhone,
        payment_method: 'box_office',
        mark_paid: posMarkPaid,
        items: [{ tier_id: posTierId, quantity: posQty }],
      });
      showCreateModal = false;
      posBuyerName = '';
      posBuyerEmail = '';
      posBuyerPhone = '';
      await loadAll();
    } catch (err: any) {
      posError = err instanceof ApiError ? err.message : 'Gagal membuat tiket box office.';
    } finally {
      actionBusy = false;
    }
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D2D] font-bold">
        Box Office & Verifikasi
      </div>
      <h1 class="text-2xl sm:text-3xl font-extrabold tracking-tight">Pesanan & Konfirmasi Bayar</h1>
    </div>

    <button
      type="button"
      onclick={() => (showCreateModal = true)}
      class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-bold cursor-pointer"
    >
      <Plus class="w-4 h-4" />
      <span>Terbitkan Tiket On-The-Spot</span>
    </button>
  </div>

  <!-- Filter & Search -->
  {#if pageToast}
    <div class="rounded-2xl bg-emerald-50 border border-emerald-200 px-4 py-3 text-xs font-bold text-emerald-800 flex items-center justify-between gap-2">
      <span>{pageToast}</span>
      <button type="button" onclick={() => (pageToast = '')} class="cursor-pointer"><X class="w-4 h-4" /></button>
    </div>
  {/if}

  <div class="flex flex-col sm:flex-row gap-3 justify-between">
    <div class="flex flex-wrap gap-1.5">
      {#each [
        { id: 'all', label: 'Semua' },
        { id: 'awaiting_verification', label: 'Perlu Verifikasi' },
        { id: 'pending_payment', label: 'Belum Upload' },
        { id: 'paid', label: 'Lunas / Aktif' },
        { id: 'cancelled', label: 'Dibatalkan' },
      ] as f}
        <button
          type="button"
          onclick={() => (statusFilter = f.id)}
          class="px-3.5 py-1.5 rounded-full text-xs font-bold border cursor-pointer {statusFilter === f.id
            ? 'bg-[#0F1115] border-[#0F1115] text-[#C8F65E]'
            : 'bg-white border-[#DFD8CA] text-[#0F1115]/70'}"
        >
          {f.label}
        </button>
      {/each}
    </div>

    <div class="relative sm:w-72">
      <Search class="w-3.5 h-3.5 text-[#0F1115]/45 absolute left-3.5 top-1/2 -translate-y-1/2" />
      <input
        type="text"
        bind:value={search}
        placeholder="Cari kode booking / pembeli..."
        class="w-full pl-9 pr-3 py-2 rounded-full bg-white border border-[#DFD8CA] text-xs"
      />
    </div>
  </div>

  <!-- Orders Responsive List & Desktop Table -->
  <div class="rounded-3xl bg-white border border-[#DFD8CA] overflow-hidden">
    <!-- Mobile Card View -->
    <div class="md:hidden divide-y divide-[#EFECE4]">
      {#if loading}
        <div class="p-6 text-center text-xs">Memuat pesanan...</div>
      {:else}
        {#each filtered as ord}
          {@const st = orderStatusLabel(ord.status)}
          <div class="p-4 space-y-2.5 text-xs">
            <div class="flex items-center justify-between gap-2">
              <span class="font-mono font-bold text-[#0F1115]">{ord.order_code}</span>
              <span class={`px-2.5 py-0.5 rounded-full text-[10px] font-bold border whitespace-nowrap ${st.tone}`}>{st.text}</span>
            </div>
            <div>
              <div class="font-bold">{ord.buyer_name} · {ord.ticket_count} pass</div>
              <div class="text-[#0F1115]/60 truncate">{ord.event_title}</div>
            </div>
            <div class="flex items-center justify-between pt-1">
              <span class="font-mono font-extrabold text-sm">{formatIDRStrict(ord.total_amount)}</span>
              <div class="flex gap-1.5">
                <button
                  type="button"
                  onclick={() => {
                    inspectOrder = ord;
                    actionMsg = '';
                  }}
                  class="px-3 py-1.5 rounded-full bg-[#FAF8F4] border border-[#DFD8CA] font-bold"
                >
                  Periksa
                </button>
                {#if ord.status === 'pending_payment' || ord.status === 'awaiting_verification'}
                  <button
                    type="button"
                    onclick={() => confirmPayment(ord)}
                    class="px-3 py-1.5 rounded-full bg-emerald-600 text-white font-bold"
                  >
                    Lunas
                  </button>
                {/if}
              </div>
            </div>
          </div>
        {:else}
          <div class="p-6 text-center text-xs text-[#0F1115]/50">Tidak ada pesanan.</div>
        {/each}
      {/if}
    </div>

    <!-- Desktop Table -->
    <div class="hidden md:block overflow-x-auto">
      <table class="w-full text-left text-xs">
        <thead class="bg-[#FAF8F4] font-mono uppercase text-[10px] text-[#0F1115]/60">
          <tr>
            <th class="px-3.5 py-3">Booking</th>
            <th class="px-3.5 py-3">Pembeli</th>
            <th class="px-3.5 py-3">Event & Tiket</th>
            <th class="px-3.5 py-3">Total</th>
            <th class="px-3.5 py-3">Status</th>
            <th class="px-3.5 py-3 text-right">Aksi</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[#EFECE4]">
          {#if loading}
            <tr><td colspan="6" class="px-4 py-8 text-center">Memuat pesanan...</td></tr>
          {:else}
            {#each filtered as ord}
              {@const st = orderStatusLabel(ord.status)}
              <tr class="hover:bg-[#FAF8F4]/70">
                <td class="px-3.5 py-3 font-mono whitespace-nowrap">
                  <div class="font-bold text-[#0F1115]">{ord.order_code}</div>
                  <div class="text-[10px] text-[#0F1115]/50">{formatDateTimeID(ord.created_at)}</div>
                </td>
                <td class="px-3.5 py-3 max-w-[170px]">
                  <div class="font-bold truncate">{ord.buyer_name}</div>
                  <div class="text-[11px] text-[#0F1115]/60 truncate">{ord.buyer_phone} · {ord.buyer_email}</div>
                </td>
                <td class="px-3.5 py-3 max-w-[170px]">
                  <div class="font-bold truncate">{ord.event_title}</div>
                  <div class="text-[11px] text-[#0F1115]/60">{ord.ticket_count} pass</div>
                </td>
                <td class="px-3.5 py-3 font-mono font-extrabold whitespace-nowrap">
                  {formatIDRStrict(ord.total_amount)}
                </td>
                <td class="px-3.5 py-3 whitespace-nowrap">
                  <span class={`px-2 py-0.5 rounded-full text-[10px] font-bold border ${st.tone}`}>{st.text}</span>
                </td>
                <td class="px-3.5 py-3 text-right whitespace-nowrap">
                  <div class="inline-flex items-center gap-1.5">
                    <button
                      type="button"
                      onclick={() => {
                        inspectOrder = ord;
                        actionMsg = '';
                      }}
                      class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-full bg-[#FAF8F4] border border-[#DFD8CA] hover:border-[#0F1115] font-bold cursor-pointer"
                    >
                      <Eye class="w-3.5 h-3.5" />
                      <span>Periksa</span>
                    </button>
                    {#if ord.status === 'pending_payment' || ord.status === 'awaiting_verification'}
                      <button
                        type="button"
                        onclick={() => confirmPayment(ord)}
                        class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-full bg-emerald-600 text-white font-bold cursor-pointer"
                      >
                        <CheckCircle2 class="w-3.5 h-3.5" />
                        <span>Lunas</span>
                      </button>
                    {/if}
                  </div>
                </td>
              </tr>
            {:else}
              <tr><td colspan="6" class="px-4 py-8 text-center text-[#0F1115]/50">Tidak ada pesanan.</td></tr>
            {/each}
          {/if}
        </tbody>
      </table>
    </div>
  </div>
</div>

<!-- Inspect / Payment Proof Modal (Native Bottom Sheet on Mobile) -->
{#if inspectOrder}
  <div class="fixed inset-0 z-50 bg-black/65 backdrop-blur-xs flex items-end sm:items-center justify-center p-0 sm:p-4">
    <div class="max-w-2xl w-full rounded-t-3xl sm:rounded-3xl bg-white p-5 sm:p-6 pb-[max(1.5rem,env(safe-area-inset-bottom))] space-y-5 max-h-[90dvh] overflow-y-auto shadow-2xl">
      <div class="w-10 h-1 rounded-full bg-slate-300 mx-auto sm:hidden"></div>
      <div class="flex items-start justify-between gap-3 border-b border-[#EFECE4] pb-3">
        <div>
          <div class="font-mono text-xs font-bold text-[#FF4D2D]">{inspectOrder.order_code}</div>
          <h2 class="text-xl font-extrabold">{inspectOrder.buyer_name} — {inspectOrder.event_title}</h2>
        </div>
        <button
          type="button"
          onclick={() => (inspectOrder = null)}
          class="p-1.5 rounded-full hover:bg-slate-100 cursor-pointer"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      {#if actionMsg}
        <div class="rounded-xl bg-emerald-50 border border-emerald-200 p-3 text-xs font-bold text-emerald-800">
          {actionMsg}
        </div>
      {/if}

      <div class="grid sm:grid-cols-2 gap-4 text-xs">
        <div class="rounded-2xl bg-[#FAF8F4] p-4 space-y-1.5">
          <div class="font-mono uppercase text-[10px] text-[#0F1115]/55 font-bold">Ringkasan Tagihan</div>
          <div>Subtotal: <strong>{formatIDRStrict(inspectOrder.subtotal)}</strong></div>
          <div>Promo ({inspectOrder.promo_code || '-'}): <strong>-{formatIDRStrict(inspectOrder.discount_amount)}</strong></div>
          <div>Platform Fee: <strong>{formatIDRStrict(inspectOrder.service_fee)}</strong></div>
          <div class="text-sm font-extrabold pt-1 text-[#FF4D2D]">Total: {formatIDRStrict(inspectOrder.total_amount)}</div>
        </div>
        <div class="rounded-2xl bg-[#FAF8F4] p-4 space-y-1.5">
          <div class="font-mono uppercase text-[10px] text-[#0F1115]/55 font-bold">Bukti Pembayaran</div>
          <div>Metode: <strong>{inspectOrder.payment_method}</strong></div>
          <div>Catatan: <strong>{inspectOrder.payment_note || '-'}</strong></div>
          {#if inspectOrder.payment_proof_url}
            <img
              src={inspectOrder.payment_proof_url}
              alt="Bukti Transfer"
              class="mt-2 h-24 w-full object-cover rounded-xl border border-[#DFD8CA]"
            />
          {:else}
            <div class="text-[#0F1115]/50 italic pt-1">Belum ada lampiran gambar bukti transfer.</div>
          {/if}
        </div>
      </div>

      <!-- Ticket list inside order -->
      <div class="space-y-2">
        <div class="font-bold text-xs uppercase font-mono text-[#0F1115]/60">Daftar Tiket</div>
        {#each inspectOrder.tickets || [] as t}
          <div class="rounded-xl border border-[#E6E1D6] px-3.5 py-2.5 flex items-center justify-between text-xs">
            <div>
              <span class="font-mono font-bold">{t.ticket_code}</span> ·
              <span class="font-bold">{t.holder_name}</span>
              <span class="text-[#0F1115]/60">({t.tier_name}{t.seat_code ? ` · Kursi ${t.seat_code}` : ''})</span>
            </div>
            <span class="font-mono text-[10px] uppercase font-bold">{t.status}</span>
          </div>
        {/each}
      </div>

      <div class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-[#EFECE4]">
        <div class="flex gap-2">
          <a
            href={`/api/public/orders/${inspectOrder.order_code}/invoice.pdf`}
            target="_blank"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-full border border-[#DFD8CA] text-xs font-bold"
          >
            <FileDown class="w-3.5 h-3.5" />
            <span>Invoice PDF</span>
          </a>
          {#if inspectOrder.status === 'paid'}
            <a
              href={`/api/public/orders/${inspectOrder.order_code}/eticket.pdf`}
              target="_blank"
              class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-bold"
            >
              <FileDown class="w-3.5 h-3.5" />
              <span>E-Ticket PDF</span>
            </a>
          {/if}
        </div>

        <div class="flex gap-2">
          {#if inspectOrder.status !== 'cancelled'}
            <button
              type="button"
              disabled={actionBusy}
              onclick={() => inspectOrder && cancelOrder(inspectOrder)}
              class="inline-flex items-center gap-1 px-4 py-2 rounded-full border border-rose-300 text-rose-600 text-xs font-bold cursor-pointer"
            >
              <XCircle class="w-3.5 h-3.5" />
              <span>Batalkan</span>
            </button>
          {/if}
          {#if inspectOrder.status === 'pending_payment' || inspectOrder.status === 'awaiting_verification'}
            <button
              type="button"
              disabled={actionBusy}
              onclick={() => inspectOrder && confirmPayment(inspectOrder)}
              class="inline-flex items-center gap-1.5 px-5 py-2 rounded-full bg-emerald-600 text-white text-xs font-bold cursor-pointer"
            >
              <CheckCircle2 class="w-4 h-4" />
              <span>Konfirmasi Lunas & Aktifkan QR</span>
            </button>
          {/if}
        </div>
      </div>
    </div>
  </div>
{/if}

<!-- POS Create Modal (Native Bottom Sheet on Mobile) -->
{#if showCreateModal}
  <div class="fixed inset-0 z-50 bg-black/65 backdrop-blur-xs flex items-end sm:items-center justify-center p-0 sm:p-4">
    <form
      onsubmit={submitPosOrder}
      class="max-w-lg w-full rounded-t-3xl sm:rounded-3xl bg-white p-5 sm:p-6 pb-[max(1.5rem,env(safe-area-inset-bottom))] space-y-4 max-h-[90dvh] overflow-y-auto shadow-2xl"
    >
      <div class="w-10 h-1 rounded-full bg-slate-300 mx-auto sm:hidden"></div>
      <div class="flex items-center justify-between border-b border-[#EFECE4] pb-3">
        <h2 class="text-lg font-extrabold">Terbitkan Tiket On-The-Spot (Box Office)</h2>
        <button type="button" onclick={() => (showCreateModal = false)} class="p-1 cursor-pointer">
          <X class="w-5 h-5" />
        </button>
      </div>

      <div class="space-y-3 text-xs">
        <div>
          <label class="block font-bold mb-1" for="pos-ev">Pilih Event</label>
          <select
            id="pos-ev"
            bind:value={posEventId}
            onchange={() => (posTierId = posEvent?.tiers?.[0]?.id || 0)}
            class="w-full px-3 py-2.5 rounded-xl border border-[#DFD8CA] bg-white"
          >
            {#each events.filter((e) => !e.has_seat_map) as ev}
              <option value={ev.id}>{ev.title}</option>
            {/each}
          </select>
        </div>

        <div class="grid grid-cols-3 gap-2">
          <div class="col-span-2">
            <label class="block font-bold mb-1" for="pos-tier">Kategori Tier</label>
            <select
              id="pos-tier"
              bind:value={posTierId}
              class="w-full px-3 py-2.5 rounded-xl border border-[#DFD8CA] bg-white"
            >
              {#each posEvent?.tiers || [] as tr}
                <option value={tr.id}>{tr.name} ({formatIDRStrict(tr.price)})</option>
              {/each}
            </select>
          </div>
          <div>
            <label class="block font-bold mb-1" for="pos-qty">Jumlah</label>
            <input
              id="pos-qty"
              type="number"
              min="1"
              max="10"
              bind:value={posQty}
              class="w-full px-3 py-2.5 rounded-xl border border-[#DFD8CA]"
            />
          </div>
        </div>

        <input
          type="text"
          required
          bind:value={posBuyerName}
          placeholder="Nama Pengunjung *"
          class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]"
        />
        <div class="grid grid-cols-2 gap-2">
          <input
            type="email"
            required
            bind:value={posBuyerEmail}
            placeholder="Email *"
            class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]"
          />
          <input
            type="tel"
            required
            bind:value={posBuyerPhone}
            placeholder="No. HP *"
            class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]"
          />
        </div>
        <label class="flex items-center gap-2 font-semibold">
          <input type="checkbox" bind:checked={posMarkPaid} />
          <span>Langsung tandai lunas (pembayaran tunai/EDC diterima di loket)</span>
        </label>
      </div>

      {#if posError}
        <div class="text-xs text-rose-600 font-semibold">{posError}</div>
      {/if}

      <div class="flex justify-end gap-2 pt-2">
        <button
          type="button"
          onclick={() => (showCreateModal = false)}
          class="px-4 py-2 rounded-full border border-[#DFD8CA] text-xs font-bold cursor-pointer"
        >
          Batal
        </button>
        <button
          type="submit"
          disabled={actionBusy}
          class="px-5 py-2 rounded-full bg-[#FF4D2D] text-white text-xs font-bold cursor-pointer"
        >
          Terbitkan Tiket
        </button>
      </div>
    </form>
  </div>
{/if}
