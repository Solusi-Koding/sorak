<script lang="ts">
  import { onMount } from 'svelte';
  import { MapPin, Users, Plus, Edit3, X } from '@lucide/svelte';
  import { api, ApiError, type Venue } from '../../lib/api';

  let venues = $state<Venue[]>([]);
  let loading = $state(true);
  let showModal = $state(false);
  let editingId = $state<number | null>(null);

  let code = $state('');
  let name = $state('');
  let city = $state('');
  let address = $state('');
  let venueType = $state('Concert Arena');
  let capacity = $state(5000);
  let lat = $state(-6.2179);
  let lng = $state(106.7988);
  let errMsg = $state('');

  onMount(loadVenues);

  async function loadVenues() {
    loading = true;
    try {
      const res = await api.get<{ venues: Venue[] }>('/api/admin/venues');
      venues = res.venues || [];
    } finally {
      loading = false;
    }
  }

  function openNew() {
    editingId = null;
    code = '';
    name = '';
    city = 'Jakarta';
    address = '';
    venueType = 'Concert Arena';
    capacity = 5000;
    lat = -6.2179;
    lng = 106.7988;
    errMsg = '';
    showModal = true;
  }

  function openEdit(v: Venue) {
    editingId = v.id;
    code = v.code;
    name = v.name;
    city = v.city;
    address = v.address;
    venueType = v.venue_type;
    capacity = v.capacity;
    lat = v.latitude;
    lng = v.longitude;
    errMsg = '';
    showModal = true;
  }

  async function saveVenue(e: Event) {
    e.preventDefault();
    errMsg = '';
    const payload = {
      code,
      name,
      city,
      address,
      venue_type: venueType,
      capacity: Number(capacity),
      latitude: Number(lat),
      longitude: Number(lng),
      facilities_json: '["Multi-Gate Scanner QR","Area Lounge & Toilet"]',
    };
    try {
      if (editingId) {
        await api.put(`/api/admin/venues/${editingId}`, payload);
      } else {
        await api.post('/api/admin/venues', payload);
      }
      showModal = false;
      await loadVenues();
    } catch (err: any) {
      errMsg = err instanceof ApiError ? err.message : 'Gagal menyimpan venue.';
    }
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D2D] font-bold">
        Jaringan Lokasi & Stadium
      </div>
      <h1 class="text-2xl sm:text-3xl font-extrabold tracking-tight">Manajemen Venue & Arena</h1>
    </div>

    <button
      type="button"
      onclick={openNew}
      class="inline-flex items-center gap-1.5 px-5 py-2.5 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-bold cursor-pointer"
    >
      <Plus class="w-4 h-4" />
      <span>Tambah Venue</span>
    </button>
  </div>

  {#if loading}
    <div class="h-48 rounded-3xl bg-[#EFEBE2] animate-pulse"></div>
  {:else}
    <div class="grid md:grid-cols-2 lg:grid-cols-3 gap-4">
      {#each venues as v}
        <div class="rounded-3xl bg-white border border-[#DFD8CA] p-5 space-y-3">
          <div class="flex items-start justify-between gap-2">
            <div>
              <div class="font-mono text-[11px] font-bold text-[#FF4D2D]">{v.code} · {v.venue_type}</div>
              <h2 class="font-bold text-base mt-0.5">{v.name}</h2>
            </div>
            <button type="button" onclick={() => openEdit(v)} class="p-1.5 rounded-full hover:bg-slate-100 cursor-pointer">
              <Edit3 class="w-4 h-4 text-[#0F1115]/60" />
            </button>
          </div>
          <div class="text-xs text-[#0F1115]/65 flex items-start gap-1.5">
            <MapPin class="w-3.5 h-3.5 text-[#FF4D2D] shrink-0 mt-0.5" />
            <span>{v.address}, {v.city}</span>
          </div>
          <div class="pt-2 border-t border-[#EFECE4] flex items-center justify-between text-xs font-mono">
            <span class="inline-flex items-center gap-1 font-bold">
              <Users class="w-3.5 h-3.5 text-[#0F1115]/60" />
              {v.capacity.toLocaleString('id-ID')} kap.
            </span>
            <span class="text-[#0F1115]/50">{v.latitude.toFixed(3)}, {v.longitude.toFixed(3)}</span>
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

{#if showModal}
  <div class="fixed inset-0 z-50 bg-black/65 backdrop-blur-xs flex items-end sm:items-center justify-center p-0 sm:p-4">
    <form onsubmit={saveVenue} class="max-w-lg w-full rounded-t-3xl sm:rounded-3xl bg-white p-5 sm:p-6 pb-[max(1.5rem,env(safe-area-inset-bottom))] space-y-4 max-h-[90dvh] overflow-y-auto shadow-2xl">
      <div class="w-10 h-1 rounded-full bg-slate-300 mx-auto sm:hidden"></div>
      <div class="flex items-center justify-between border-b border-[#EFECE4] pb-3">
        <h2 class="text-lg font-extrabold">{editingId ? 'Edit Venue' : 'Tambah Venue Baru'}</h2>
        <button type="button" onclick={() => (showModal = false)} class="p-1 cursor-pointer"><X class="w-5 h-5" /></button>
      </div>
      <div class="grid grid-cols-2 gap-3 text-xs">
        <input type="text" required bind:value={code} placeholder="Kode (JKT-IST)" class="px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] font-mono uppercase" />
        <input type="text" required bind:value={city} placeholder="Kota" class="px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        <input type="text" required bind:value={name} placeholder="Nama Venue" class="col-span-2 px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        <input type="text" bind:value={venueType} placeholder="Tipe Arena" class="px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        <input type="number" min="10" bind:value={capacity} placeholder="Kapasitas" class="px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        <input type="text" bind:value={address} placeholder="Alamat Lengkap" class="col-span-2 px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        <input type="number" step="0.0001" bind:value={lat} placeholder="Latitude" class="px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        <input type="number" step="0.0001" bind:value={lng} placeholder="Longitude" class="px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
      </div>
      {#if errMsg}<div class="text-xs text-rose-600">{errMsg}</div>{/if}
      <div class="flex justify-end gap-2">
        <button type="button" onclick={() => (showModal = false)} class="px-4 py-2 rounded-full border border-[#DFD8CA] text-xs font-bold cursor-pointer">Batal</button>
        <button type="submit" class="px-5 py-2 rounded-full bg-[#FF4D2D] text-white text-xs font-bold cursor-pointer">Simpan Venue</button>
      </div>
    </form>
  </div>
{/if}
