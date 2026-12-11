<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus, Edit3, Trash2, X, LayoutGrid } from '@lucide/svelte';
  import { api, ApiError, type VenueLayoutMaster } from '../../lib/api';
  import { LAYOUT_OPTIONS, buildPresetLayout, parseVenueLayout } from '../../lib/venuePresets';
  import VenueSeatMap from '../../components/VenueSeatMap.svelte';
  import VenueLayoutBuilder from '../../components/VenueLayoutBuilder.svelte';

  let layouts = $state<VenueLayoutMaster[]>([]);
  let loading = $state(true);
  let showModal = $state(false);
  let editingId = $state<number | null>(null);

  let fCode = $state('');
  let fName = $state('');
  let fDescription = $state('');
  let fHasSeatMap = $state(true);
  let fSeatMapJson = $state('{}');
  let errMsg = $state('');
  let saving = $state(false);

  onMount(loadLayouts);

  async function loadLayouts() {
    loading = true;
    try {
      const res = await api.get<{ layouts: VenueLayoutMaster[] }>('/api/admin/layouts');
      layouts = res.layouts || [];
    } finally {
      loading = false;
    }
  }

  function openNew() {
    editingId = null;
    fCode = '';
    fName = '';
    fDescription = '';
    fHasSeatMap = true;
    fSeatMapJson = JSON.stringify(buildPresetLayout('stadium_tribune'), null, 2);
    errMsg = '';
    showModal = true;
  }

  function openEdit(m: VenueLayoutMaster) {
    editingId = m.id;
    fCode = m.code;
    fName = m.name;
    fDescription = m.description || '';
    fHasSeatMap = m.has_seat_map;
    fSeatMapJson = m.seat_map_json || '{}';
    errMsg = '';
    showModal = true;
  }

  async function saveLayout(e: Event) {
    e.preventDefault();
    saving = true;
    errMsg = '';
    const parsed = parseVenueLayout(fSeatMapJson, fHasSeatMap);
    const payload = {
      code: fCode.trim().toUpperCase(),
      name: fName.trim(),
      layout_type: parsed.layout_type,
      has_seat_map: fHasSeatMap,
      seat_map_json: fSeatMapJson,
      description: fDescription.trim(),
    };
    try {
      if (editingId) {
        await api.put(`/api/admin/layouts/${editingId}`, payload);
      } else {
        await api.post('/api/admin/layouts', payload);
      }
      showModal = false;
      await loadLayouts();
    } catch (err: any) {
      errMsg = err instanceof ApiError ? err.message : 'Gagal menyimpan master denah.';
    } finally {
      saving = false;
    }
  }

  async function deleteLayout(m: VenueLayoutMaster) {
    await api.del(`/api/admin/layouts/${m.id}`);
    await loadLayouts();
  }

  function typeLabel(layoutType: string): string {
    return LAYOUT_OPTIONS.find((o) => o.id === layoutType)?.label || layoutType;
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D2D] font-bold">
        Master Denah &amp; Bentuk Panggung
      </div>
      <h1 class="text-2xl sm:text-3xl font-extrabold tracking-tight">Master Denah Tiket</h1>
      <p class="text-xs text-[#0F1115]/60 mt-1">
        Buat template bentuk tribun, kotak festival, atau teater di sini lalu tinggal pilih saat membuat event.
      </p>
    </div>

    <button
      type="button"
      onclick={openNew}
      class="inline-flex items-center gap-1.5 px-5 py-2.5 rounded-full bg-[#FF4D2D] hover:bg-[#E53E20] text-white text-xs font-bold cursor-pointer"
    >
      <Plus class="w-4 h-4" />
      <span>Tambah Master Denah</span>
    </button>
  </div>

  {#if loading}
    <div class="h-48 rounded-3xl bg-[#EFEBE2] animate-pulse"></div>
  {:else if layouts.length === 0}
    <div class="rounded-3xl bg-white border border-[#DFD8CA] p-10 text-center space-y-2">
      <LayoutGrid class="w-8 h-8 text-[#0F1115]/30 mx-auto" />
      <div class="font-bold text-base">Belum ada master denah tersimpan</div>
      <p class="text-xs text-[#0F1115]/55">Tambahkan master tribun atau kotak agar dapat dipilih saat membuat event.</p>
    </div>
  {:else}
    <div class="grid lg:grid-cols-2 gap-5">
      {#each layouts as m}
        <div class="rounded-3xl bg-white border border-[#DFD8CA] p-5 space-y-4 flex flex-col justify-between">
          <div class="flex items-start justify-between gap-3">
            <div class="space-y-1">
              <div class="flex flex-wrap items-center gap-1.5">
                <span class="px-2.5 py-0.5 rounded-full bg-[#0F1115] text-[#C8F65E] font-mono text-[10px] font-bold">
                  {m.code}
                </span>
                <span class="px-2.5 py-0.5 rounded-full bg-orange-100 text-[#FF4D2D] font-mono text-[10px] font-bold">
                  {typeLabel(m.layout_type)}
                </span>
                <span class="px-2.5 py-0.5 rounded-full bg-[#FAF8F4] border border-[#DFD8CA] font-mono text-[10px] font-semibold">
                  {m.has_seat_map ? 'Kursi Bernomor' : 'Zona Kotak'}
                </span>
              </div>
              <h2 class="text-lg font-extrabold">{m.name}</h2>
              {#if m.description}
                <p class="text-xs text-[#0F1115]/60 leading-relaxed">{m.description}</p>
              {/if}
            </div>

            <div class="flex items-center gap-1 shrink-0">
              <button
                type="button"
                onclick={() => openEdit(m)}
                class="p-2 rounded-full hover:bg-slate-100 cursor-pointer"
                title="Edit master denah"
              >
                <Edit3 class="w-4 h-4 text-[#0F1115]/70" />
              </button>
              <button
                type="button"
                onclick={() => deleteLayout(m)}
                class="p-2 rounded-full hover:bg-rose-50 text-rose-600 cursor-pointer"
                title="Hapus master denah"
              >
                <Trash2 class="w-4 h-4" />
              </button>
            </div>
          </div>

          <div class="pointer-events-none opacity-95">
            <VenueSeatMap seatMapJson={m.seat_map_json} hasSeatMap={m.has_seat_map} />
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

{#if showModal}
  <div class="fixed inset-0 z-50 bg-black/65 backdrop-blur-xs flex items-end sm:items-center justify-center p-0 sm:p-4">
    <form onsubmit={saveLayout} class="max-w-2xl w-full rounded-t-3xl sm:rounded-3xl bg-white p-5 sm:p-6 space-y-4 max-h-[92dvh] overflow-y-auto shadow-2xl">
      <div class="flex items-center justify-between border-b border-[#EFECE4] pb-3">
        <h2 class="text-lg font-extrabold">{editingId ? 'Edit Master Denah' : 'Tambah Master Denah'}</h2>
        <button type="button" onclick={() => (showModal = false)} class="p-1 cursor-pointer">
          <X class="w-5 h-5" />
        </button>
      </div>

      <div class="grid sm:grid-cols-3 gap-3 text-xs">
        <div>
          <label class="block font-bold mb-1" for="ml-code">Kode Master</label>
          <input id="ml-code" type="text" required bind:value={fCode} placeholder="STD-UTARA" class="w-full px-3 py-2 rounded-xl border border-[#DFD8CA] font-mono uppercase" />
        </div>
        <div class="sm:col-span-2">
          <label class="block font-bold mb-1" for="ml-name">Nama Template Denah</label>
          <input id="ml-name" type="text" required bind:value={fName} placeholder="Stadion GBK Full Tribun" class="w-full px-3 py-2 rounded-xl border border-[#DFD8CA]" />
        </div>
        <div class="sm:col-span-3">
          <label class="block font-bold mb-1" for="ml-desc">Deskripsi Singkat</label>
          <input id="ml-desc" type="text" bind:value={fDescription} placeholder="Digunakan untuk konser kapasitas stadion dengan sayap tribun..." class="w-full px-3 py-2 rounded-xl border border-[#DFD8CA]" />
        </div>
      </div>

      <VenueLayoutBuilder
        bind:hasSeatMap={fHasSeatMap}
        bind:seatMapJson={fSeatMapJson}
        title="Desain Bentuk Tribun & Zona"
        allowListOption={false}
      />

      {#if errMsg}
        <div class="text-xs text-rose-600 font-semibold">{errMsg}</div>
      {/if}

      <div class="flex justify-end gap-2 pt-2">
        <button type="button" onclick={() => (showModal = false)} class="px-4 py-2 rounded-full border border-[#DFD8CA] text-xs font-bold cursor-pointer">
          Batal
        </button>
        <button type="submit" disabled={saving} class="px-5 py-2 rounded-full bg-[#FF4D2D] text-white text-xs font-bold cursor-pointer">
          {saving ? 'Menyimpan...' : 'Simpan Master'}
        </button>
      </div>
    </form>
  </div>
{/if}
