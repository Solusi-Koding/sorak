<script lang="ts">
  import { onMount } from 'svelte';
  import { FileDown, Plus, Trash2, X } from '@lucide/svelte';
  import { api, type EventItem, type Expense, type Invoice } from '../../lib/api';
  import { formatDateID, formatIDRStrict } from '../../lib/format';

  interface EventFinanceRow {
    event_id: number;
    event_title: string;
    tickets_sold: number;
    checked_in: number;
    gross_sales: number;
    discounts: number;
    net_revenue: number;
    expenses_total: number;
  }

  let summary = $state({
    gross_sales: 0,
    discounts: 0,
    total_revenue: 0,
    total_expenses: 0,
    net_profit: 0,
  });
  let perEvent = $state<EventFinanceRow[]>([]);
  let expenses = $state<Expense[]>([]);
  let invoices = $state<Invoice[]>([]);
  let events = $state<EventItem[]>([]);
  let activeTab = $state<'summary' | 'invoices' | 'expenses'>('summary');
  let loading = $state(true);

  let showModal = $state(false);
  let exEventId = $state<number>(0);
  let exCategory = $state('produksi');
  let exTitle = $state('');
  let exVendor = $state('');
  let exAmount = $state(500000);
  let exDate = $state(new Date().toISOString().slice(0, 10));

  onMount(loadAll);

  async function loadAll() {
    loading = true;
    try {
      const [rep, exp, ev, inv] = await Promise.all([
        api.get<{ summary: typeof summary; per_event: EventFinanceRow[] }>('/api/admin/reports/finance'),
        api.get<{ expenses: Expense[] }>('/api/admin/expenses'),
        api.get<{ events: EventItem[] }>('/api/admin/events'),
        api.get<{ invoices: Invoice[] }>('/api/admin/invoices'),
      ]);
      summary = rep.summary;
      perEvent = rep.per_event || [];
      expenses = exp.expenses || [];
      events = ev.events || [];
      invoices = inv.invoices || [];
      if (events.length > 0 && exEventId === 0) exEventId = events[0].id;
    } finally {
      loading = false;
    }
  }

  async function createExpense(e: Event) {
    e.preventDefault();
    await api.post('/api/admin/expenses', {
      event_id: exEventId > 0 ? exEventId : null,
      category: exCategory,
      title: exTitle,
      vendor: exVendor,
      amount: Number(exAmount),
      expense_date: exDate,
    });
    showModal = false;
    exTitle = '';
    exVendor = '';
    await loadAll();
  }

  async function deleteExpense(id: number) {
    if (!confirm('Hapus catatan pengeluaran ini?')) return;
    await api.del(`/api/admin/expenses/${id}`);
    await loadAll();
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D2D] font-bold">
        Akunting & Settlement Promotor
      </div>
      <h1 class="text-2xl sm:text-3xl font-extrabold tracking-tight">Laporan Keuangan & Biaya Event</h1>
    </div>

    <div class="flex gap-2">
      <a
        href="/api/admin/reports/finance/pdf"
        target="_blank"
        class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-full border border-[#DFD8CA] bg-white text-xs font-bold"
      >
        <FileDown class="w-3.5 h-3.5 text-[#FF4D2D]" />
        <span>Cetak Laporan PDF</span>
      </a>
      <button
        type="button"
        onclick={() => (showModal = true)}
        class="inline-flex items-center gap-1.5 px-5 py-2.5 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-bold cursor-pointer"
      >
        <Plus class="w-4 h-4" />
        <span>Catat Biaya</span>
      </button>
    </div>
  </div>

  <!-- Summary KPIs -->
  <div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-4">
    <div class="rounded-2xl bg-white border border-[#DFD8CA] p-5">
      <div class="text-xs text-[#0F1115]/60 font-bold">Gross Penjualan</div>
      <div class="text-xl font-mono font-extrabold mt-1">{formatIDRStrict(summary.gross_sales)}</div>
      <div class="text-xs text-emerald-700 mt-1">Promo: -{formatIDRStrict(summary.discounts)}</div>
    </div>
    <div class="rounded-2xl bg-white border border-[#DFD8CA] p-5">
      <div class="text-xs text-[#0F1115]/60 font-bold">Pendapatan Lunas</div>
      <div class="text-xl font-mono font-extrabold mt-1 text-emerald-700">{formatIDRStrict(summary.total_revenue)}</div>
    </div>
    <div class="rounded-2xl bg-white border border-[#DFD8CA] p-5">
      <div class="text-xs text-[#0F1115]/60 font-bold">Biaya Produksi & Venue</div>
      <div class="text-xl font-mono font-extrabold mt-1 text-rose-600">{formatIDRStrict(summary.total_expenses)}</div>
    </div>
    <div class="rounded-2xl bg-[#0F1115] text-white p-5">
      <div class="text-xs text-white/65 font-bold">Saldo Bersih</div>
      <div class="text-xl font-mono font-extrabold mt-1 text-[#C8F65E]">{formatIDRStrict(summary.net_profit)}</div>
    </div>
  </div>

  <!-- Tab Switcher -->
  <div class="flex flex-wrap gap-2">
    <button
      type="button"
      onclick={() => (activeTab = 'summary')}
      class="px-4 py-1.5 rounded-full text-xs font-bold border cursor-pointer {activeTab === 'summary'
        ? 'bg-[#0F1115] border-[#0F1115] text-[#C8F65E]'
        : 'bg-white border-[#DFD8CA] text-[#0F1115]/70'}"
    >
      Rekap per Event ({perEvent.length})
    </button>
    <button
      type="button"
      onclick={() => (activeTab = 'invoices')}
      class="px-4 py-1.5 rounded-full text-xs font-bold border cursor-pointer {activeTab === 'invoices'
        ? 'bg-[#0F1115] border-[#0F1115] text-[#C8F65E]'
        : 'bg-white border-[#DFD8CA] text-[#0F1115]/70'}"
    >
      Daftar Invoice ({invoices.length})
    </button>
    <button
      type="button"
      onclick={() => (activeTab = 'expenses')}
      class="px-4 py-1.5 rounded-full text-xs font-bold border cursor-pointer {activeTab === 'expenses'
        ? 'bg-[#0F1115] border-[#0F1115] text-[#C8F65E]'
        : 'bg-white border-[#DFD8CA] text-[#0F1115]/70'}"
    >
      Biaya Operasional ({expenses.length})
    </button>
  </div>

  {#if activeTab === 'summary'}
    <!-- Breakdown Per Event -->
    <div class="rounded-3xl bg-white border border-[#DFD8CA] overflow-hidden">
      <div class="px-5 py-4 border-b border-[#EFECE4] font-bold text-sm">Rekap Omzet per Event</div>
      <div class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead class="bg-[#FAF8F4] font-mono uppercase text-[10px] text-[#0F1115]/60">
            <tr>
              <th class="px-4 py-3">Event</th>
              <th class="px-4 py-3">Tiket Lunas</th>
              <th class="px-4 py-3">Hadir Gate</th>
              <th class="px-4 py-3 text-right">Omzet Lunas</th>
              <th class="px-4 py-3 text-right">Pengeluaran</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[#EFECE4]">
            {#each perEvent as row}
              <tr>
                <td class="px-4 py-3 font-bold">{row.event_title}</td>
                <td class="px-4 py-3 font-mono">{row.tickets_sold}</td>
                <td class="px-4 py-3 font-mono">{row.checked_in}</td>
                <td class="px-4 py-3 font-mono text-right font-bold">{formatIDRStrict(row.net_revenue)}</td>
                <td class="px-4 py-3 font-mono text-right text-rose-600">{formatIDRStrict(row.expenses_total)}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>
  {:else if activeTab === 'invoices'}
    <!-- Invoices List -->
    <div class="rounded-3xl bg-white border border-[#DFD8CA] overflow-hidden">
      <div class="px-5 py-4 border-b border-[#EFECE4] font-bold text-sm">Daftar Invoice Tagihan Pesanan</div>
      <div class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead class="bg-[#FAF8F4] font-mono uppercase text-[10px] text-[#0F1115]/60">
            <tr>
              <th class="px-4 py-3">No. Invoice</th>
              <th class="px-4 py-3">Pembeli & Order</th>
              <th class="px-4 py-3">Status</th>
              <th class="px-4 py-3 text-right">Tagihan</th>
              <th class="px-4 py-3 text-right">PDF</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[#EFECE4]">
            {#each invoices as inv}
              <tr>
                <td class="px-4 py-3 font-mono font-bold">{inv.invoice_number}</td>
                <td class="px-4 py-3">
                  <div class="font-bold">{inv.buyer_name || '-'}</div>
                  <div class="text-[#0F1115]/55">{inv.order_code} · {inv.event_title || ''}</div>
                </td>
                <td class="px-4 py-3">
                  <span class="px-2 py-0.5 rounded-full text-[10px] font-bold uppercase {inv.status === 'paid' ? 'bg-emerald-100 text-emerald-800' : inv.status === 'void' ? 'bg-slate-100 text-slate-500' : 'bg-amber-100 text-amber-800'}">
                    {inv.status}
                  </span>
                </td>
                <td class="px-4 py-3 font-mono text-right font-bold">{formatIDRStrict(inv.total_amount)}</td>
                <td class="px-4 py-3 text-right">
                  {#if inv.order_code}
                    <a
                      href={`/api/public/orders/${inv.order_code}/invoice.pdf`}
                      target="_blank"
                      class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-[#FAF8F4] border border-[#DFD8CA] font-bold"
                    >
                      <FileDown class="w-3 h-3" />
                      <span>PDF</span>
                    </a>
                  {/if}
                </td>
              </tr>
            {:else}
              <tr><td colspan="5" class="px-4 py-6 text-center text-[#0F1115]/50">Belum ada invoice.</td></tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>
  {:else}
    <!-- Expenses List -->
    <div class="rounded-3xl bg-white border border-[#DFD8CA] overflow-hidden">
      <div class="px-5 py-4 border-b border-[#EFECE4] font-bold text-sm">Catatan Biaya Operasional & Produksi</div>
      <div class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead class="bg-[#FAF8F4] font-mono uppercase text-[10px] text-[#0F1115]/60">
            <tr>
              <th class="px-4 py-3">Tanggal</th>
              <th class="px-4 py-3">Kategori</th>
              <th class="px-4 py-3">Keterangan & Vendor</th>
              <th class="px-4 py-3 text-right">Nominal</th>
              <th class="px-4 py-3 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[#EFECE4]">
            {#each expenses as ex}
              <tr>
                <td class="px-4 py-3 font-mono">{formatDateID(ex.expense_date)}</td>
                <td class="px-4 py-3 uppercase font-mono text-[10px] font-bold">{ex.category}</td>
                <td class="px-4 py-3">
                  <div class="font-bold">{ex.title}</div>
                  <div class="text-[#0F1115]/55">{ex.vendor} · {ex.event_title || 'Operasional Umum'}</div>
                </td>
                <td class="px-4 py-3 font-mono text-right font-bold">{formatIDRStrict(ex.amount)}</td>
                <td class="px-4 py-3 text-right">
                  <button type="button" onclick={() => deleteExpense(ex.id)} class="p-1 text-rose-500 cursor-pointer">
                    <Trash2 class="w-4 h-4" />
                  </button>
                </td>
              </tr>
            {:else}
              <tr><td colspan="5" class="px-4 py-6 text-center text-[#0F1115]/50">Belum ada catatan pengeluaran.</td></tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>
  {/if}
</div>

{#if showModal}
  <div class="fixed inset-0 z-50 bg-black/65 backdrop-blur-xs flex items-end sm:items-center justify-center p-0 sm:p-4">
    <form onsubmit={createExpense} class="max-w-md w-full rounded-t-3xl sm:rounded-3xl bg-white p-5 sm:p-6 pb-[max(1.5rem,env(safe-area-inset-bottom))] space-y-4 shadow-2xl text-xs">
      <div class="w-10 h-1 rounded-full bg-slate-300 mx-auto sm:hidden"></div>
      <div class="flex items-center justify-between border-b border-[#EFECE4] pb-3">
        <h2 class="text-base font-extrabold">Catat Pengeluaran Event</h2>
        <button type="button" onclick={() => (showModal = false)} class="p-1 cursor-pointer"><X class="w-5 h-5" /></button>
      </div>
      <select bind:value={exEventId} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] bg-white">
        <option value={0}>Operasional Umum</option>
        {#each events as ev}<option value={ev.id}>{ev.title}</option>{/each}
      </select>
      <div class="grid grid-cols-2 gap-2">
        <select bind:value={exCategory} class="px-3 py-2.5 rounded-xl border border-[#DFD8CA] bg-white">
          <option value="produksi">Produksi & Stage</option>
          <option value="venue">Sewa Venue</option>
          <option value="talent">Talent & Lineup</option>
          <option value="keamanan">Keamanan & Gate</option>
        </select>
        <input type="date" bind:value={exDate} class="px-3 py-2.5 rounded-xl border border-[#DFD8CA]" />
      </div>
      <input type="text" required bind:value={exTitle} placeholder="Nama Biaya" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
      <input type="text" bind:value={exVendor} placeholder="Vendor / Rekanan" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
      <input type="number" min="1000" required bind:value={exAmount} placeholder="Nominal (Rp)" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
      <div class="flex justify-end gap-2">
        <button type="button" onclick={() => (showModal = false)} class="px-4 py-2 rounded-full border border-[#DFD8CA] font-bold">Batal</button>
        <button type="submit" class="px-5 py-2 rounded-full bg-[#FF4D2D] text-white font-bold">Simpan Biaya</button>
      </div>
    </form>
  </div>
{/if}
