<script lang="ts">
  import { onMount } from 'svelte';
  import { Tag, Plus, Trash2, Edit3, X } from '@lucide/svelte';
  import { api, ApiError, type EventItem, type PromoCode } from '../../lib/api';
  import { formatIDRStrict } from '../../lib/format';

  let promos = $state<PromoCode[]>([]);
  let events = $state<EventItem[]>([]);
  let loading = $state(true);

  let showModal = $state(false);
  let editingId = $state<number | null>(null);
  let code = $state('');
  let description = $state('');
  let discountType = $state<'percent' | 'fixed'>('percent');
  let discountValue = $state(20);
  let minSubtotal = $state(100000);
  let maxDiscount = $state(150000);
  let quota = $state(100);
  let isActive = $state(true);
  let errMsg = $state('');

  onMount(loadAll);

  async function loadAll() {
    loading = true;
    try {
      const [pRes, eRes] = await Promise.all([
        api.get<{ promos: PromoCode[] }>('/api/admin/promos'),
        api.get<{ events: EventItem[] }>('/api/admin/events'),
      ]);
      promos = pRes.promos || [];
      events = eRes.events || [];
    } finally {
      loading = false;
    }
  }

  function openNew() {
    editingId = null;
    code = '';
    description = '';
    discountType = 'percent';
    discountValue = 20;
    minSubtotal = 100000;
    maxDiscount = 150000;
    quota = 100;
    isActive = true;
    errMsg = '';
    showModal = true;
  }

  function openEdit(p: PromoCode) {
    editingId = p.id;
    code = p.code;
    description = p.description;
    discountType = p.discount_type;
    discountValue = p.discount_value;
    minSubtotal = p.min_subtotal;
    maxDiscount = p.max_discount;
    quota = p.quota;
    isActive = p.is_active;
    errMsg = '';
    showModal = true;
  }

  async function savePromo(e: Event) {
    e.preventDefault();
    errMsg = '';
    const payload = {
      code,
      description,
      discount_type: discountType,
      discount_value: Number(discountValue),
      min_subtotal: Number(minSubtotal),
      max_discount: Number(maxDiscount),
      quota: Number(quota),
      is_active: isActive,
    };
    try {
      if (editingId) {
        await api.put(`/api/admin/promos/${editingId}`, payload);
      } else {
        await api.post('/api/admin/promos', payload);
      }
      showModal = false;
      await loadAll();
    } catch (err: any) {
      errMsg = err instanceof ApiError ? err.message : 'Gagal menyimpan kode promo.';
    }
  }

  async function removePromo(p: PromoCode) {
    if (!confirm(`Hapus kode promo ${p.code}?`)) return;
    await api.del(`/api/admin/promos/${p.id}`);
    await loadAll();
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D2D] font-bold">
        Voucher & Marketing
      </div>
      <h1 class="text-2xl sm:text-3xl font-extrabold tracking-tight">Manajemen Kode Promo</h1>
    </div>

    <button
      type="button"
      onclick={openNew}
      class="inline-flex items-center gap-1.5 px-5 py-2.5 rounded-full bg-[#FF4D2D] text-white text-xs font-bold cursor-pointer"
    >
      <Plus class="w-4 h-4" />
      <span>Buat Kode Promo</span>
    </button>
  </div>

  {#if loading}
    <div class="h-44 rounded-3xl bg-[#EFEBE2] animate-pulse"></div>
  {:else}
    <div class="grid md:grid-cols-2 gap-4">
      {#each promos as p}
        <div class="rounded-3xl bg-white border border-[#DFD8CA] p-5 flex flex-col justify-between gap-3">
          <div class="flex items-start justify-between gap-2">
            <div>
              <div class="inline-flex items-center gap-2">
                <Tag class="w-4 h-4 text-[#FF4D2D]" />
                <span class="font-mono font-extrabold text-lg text-[#0F1115]">{p.code}</span>
                <span class="px-2 py-0.5 rounded-full text-[10px] font-bold {p.is_active ? 'bg-emerald-100 text-emerald-800' : 'bg-slate-100 text-slate-500'}">
                  {p.is_active ? 'AKTIF' : 'NONAKTIF'}
                </span>
              </div>
              <p class="text-xs text-[#0F1115]/65 mt-1">{p.description}</p>
            </div>
            <div class="flex gap-1">
              <button type="button" onclick={() => openEdit(p)} class="p-1.5 rounded-full hover:bg-slate-100 cursor-pointer">
                <Edit3 class="w-4 h-4 text-[#0F1115]/65" />
              </button>
              <button type="button" onclick={() => removePromo(p)} class="p-1.5 rounded-full hover:bg-rose-50 cursor-pointer">
                <Trash2 class="w-4 h-4 text-rose-500" />
              </button>
            </div>
          </div>

          <div class="grid grid-cols-3 gap-2 pt-3 border-t border-[#EFECE4] text-xs font-mono">
            <div>
              <div class="text-[10px] text-[#0F1115]/50">DISKON</div>
              <div class="font-bold text-[#FF4D2D]">
                {p.discount_type === 'percent' ? `${p.discount_value}%` : formatIDRStrict(p.discount_value)}
              </div>
            </div>
            <div>
              <div class="text-[10px] text-[#0F1115]/50">MIN. ORDER</div>
              <div class="font-bold">{formatIDRStrict(p.min_subtotal)}</div>
            </div>
            <div>
              <div class="text-[10px] text-[#0F1115]/50">TERPAKAI</div>
              <div class="font-bold">{p.used_count} / {p.quota}</div>
            </div>
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

{#if showModal}
  <div class="fixed inset-0 z-50 bg-black/65 backdrop-blur-xs flex items-end sm:items-center justify-center p-0 sm:p-4">
    <form onsubmit={savePromo} class="max-w-md w-full rounded-t-3xl sm:rounded-3xl bg-white p-5 sm:p-6 pb-[max(1.5rem,env(safe-area-inset-bottom))] space-y-4 max-h-[90dvh] overflow-y-auto shadow-2xl">
      <div class="w-10 h-1 rounded-full bg-slate-300 mx-auto sm:hidden"></div>
      <div class="flex items-center justify-between border-b border-[#EFECE4] pb-3">
        <h2 class="text-lg font-extrabold">{editingId ? 'Edit Kode Promo' : 'Buat Kode Promo'}</h2>
        <button type="button" onclick={() => (showModal = false)} class="p-1 cursor-pointer"><X class="w-5 h-5" /></button>
      </div>
      <div class="space-y-3 text-xs">
        <input type="text" required bind:value={code} placeholder="Kode Voucher (mis: HEMAT25)" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] font-mono uppercase" />
        <input type="text" bind:value={description} placeholder="Deskripsi Singkat" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        <div class="grid grid-cols-2 gap-2">
          <select bind:value={discountType} class="px-3 py-2.5 rounded-xl border border-[#DFD8CA] bg-white">
            <option value="percent">Persentase (%)</option>
            <option value="fixed">Nominal Tetap (Rp)</option>
          </select>
          <input type="number" min="1" bind:value={discountValue} placeholder="Nilai Diskon" class="px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        </div>
        <div class="grid grid-cols-3 gap-2">
          <div>
            <label class="block font-bold mb-1" for="p-min">Min Order</label>
            <input id="p-min" type="number" min="0" bind:value={minSubtotal} class="w-full px-3 py-2 rounded-xl border border-[#DFD8CA]" />
          </div>
          <div>
            <label class="block font-bold mb-1" for="p-max">Maks Pot.</label>
            <input id="p-max" type="number" min="0" bind:value={maxDiscount} class="w-full px-3 py-2 rounded-xl border border-[#DFD8CA]" />
          </div>
          <div>
            <label class="block font-bold mb-1" for="p-q">Kuota</label>
            <input id="p-q" type="number" min="1" bind:value={quota} class="w-full px-3 py-2 rounded-xl border border-[#DFD8CA]" />
          </div>
        </div>
        <label class="flex items-center gap-2 font-semibold">
          <input type="checkbox" bind:checked={isActive} />
          <span>Promo aktif bisa langsung dipakai pembeli</span>
        </label>
      </div>
      {#if errMsg}<div class="text-xs text-rose-600">{errMsg}</div>{/if}
      <div class="flex justify-end gap-2">
        <button type="button" onclick={() => (showModal = false)} class="px-4 py-2 rounded-full border border-[#DFD8CA] text-xs font-bold cursor-pointer">Batal</button>
        <button type="submit" class="px-5 py-2 rounded-full bg-[#FF4D2D] text-white text-xs font-bold cursor-pointer">Simpan Promo</button>
      </div>
    </form>
  </div>
{/if}
