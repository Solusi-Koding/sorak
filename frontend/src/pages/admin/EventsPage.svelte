<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus, Edit3, Ticket, FileDown, X, Upload, Armchair } from '@lucide/svelte';
  import { api, ApiError, type EventItem, type TicketTier, type Venue, type VenueLayoutMaster } from '../../lib/api';
  import { categoryLabel, formatDateTimeID, formatIDR } from '../../lib/format';
  import { LAYOUT_OPTIONS, parseVenueLayout } from '../../lib/venuePresets';
  import VenueLayoutBuilder from '../../components/VenueLayoutBuilder.svelte';

  let events = $state<EventItem[]>([]);
  let venues = $state<Venue[]>([]);
  let masterLayouts = $state<VenueLayoutMaster[]>([]);
  let loading = $state(true);

  let showEventModal = $state(false);
  let editingEventId = $state<number | null>(null);
  let editingEventTiers = $state<TicketTier[]>([]);
  let fTitle = $state('');
  let fCategory = $state('musik');
  let fStatus = $state('published');
  let fVenueId = $state(0);
  let fOrganizer = $state('Sorak Live Production');
  let fTagline = $state('');
  let fDescription = $state('');
  let fCoverUrl = $state('/api/public/media/gallery/seed-festival-stage.jpg');
  let fStartAt = $state('');
  let fGatesText = $state('Gate Utama A, Gate VIP Barat');
  let fHasSeatMap = $state(false);
  let fSeatMapJson = $state('{}');
  let fLineupJson = $state('[]');
  let fFeatured = $state(true);
  let fError = $state('');
  let saving = $state(false);

  function eventLayoutBadge(ev: EventItem): string | null {
    const parsed = parseVenueLayout(ev.seat_map_json, ev.has_seat_map);
    if (parsed.layout_type === 'list') return null;
    return LAYOUT_OPTIONS.find((o) => o.id === parsed.layout_type)?.label || 'Custom Denah';
  }

  // Tier Modal
  let tierTargetEvent = $state<EventItem | null>(null);
  let editingTierId = $state<number | null>(null);
  let tName = $state('');
  let tCode = $state('');
  let tPrice = $state(250000);
  let tQuota = $state(200);
  let tPerks = $state('');
  let tColor = $state('#FF4D2D');
  let tSeatPrefix = $state('');
  let tMaxPerOrder = $state(6);
  let tError = $state('');

  onMount(async () => {
    await loadAll();
  });

  async function loadAll() {
    loading = true;
    try {
      const [evRes, vRes, lRes] = await Promise.all([
        api.get<{ events: EventItem[] }>('/api/admin/events'),
        api.get<{ venues: Venue[] }>('/api/admin/venues'),
        api.get<{ layouts: VenueLayoutMaster[] }>('/api/admin/layouts'),
      ]);
      events = evRes.events || [];
      venues = vRes.venues || [];
      masterLayouts = lRes.layouts || [];
      if (venues.length > 0 && fVenueId === 0) fVenueId = venues[0].id;
    } finally {
      loading = false;
    }
  }

  function openNewEvent() {
    editingEventId = null;
    editingEventTiers = [];
    fTitle = '';
    fCategory = 'musik';
    fStatus = 'published';
    fVenueId = venues[0]?.id || 1;
    fOrganizer = 'Sorak Live Production';
    fTagline = '';
    fDescription = '';
    fCoverUrl = '/api/public/media/gallery/seed-festival-stage.jpg';
    fStartAt = new Date(Date.now() + 14 * 86400000).toISOString().slice(0, 16);
    fGatesText = 'Gate Utama A, Gate VIP Barat, Gate Timur B';
    fHasSeatMap = false;
    fSeatMapJson = '{}';
    fLineupJson = '[{"name":"Bintang Tamu Utama","role":"Headliner","time":"20:00 WIB"}]';
    fFeatured = true;
    fError = '';
    showEventModal = true;
  }

  function openEditEvent(ev: EventItem) {
    editingEventId = ev.id;
    editingEventTiers = ev.tiers || [];
    fTitle = ev.title;
    fCategory = ev.category;
    fStatus = ev.status;
    fVenueId = ev.venue_id;
    fOrganizer = ev.organizer_name;
    fTagline = ev.tagline;
    fDescription = ev.description;
    fCoverUrl = ev.cover_image_url;
    fStartAt = (ev.start_at || '').slice(0, 16);
    try {
      const g = JSON.parse(ev.gates_json || '[]');
      fGatesText = Array.isArray(g) ? g.join(', ') : 'Gate Utama A, Gate VIP Barat';
    } catch {
      fGatesText = 'Gate Utama A, Gate VIP Barat';
    }
    fHasSeatMap = ev.has_seat_map;
    fSeatMapJson = ev.seat_map_json || '{}';
    fLineupJson = ev.lineup_json || '[]';
    fFeatured = ev.is_featured;
    fError = '';
    showEventModal = true;
  }

  async function uploadBanner(ev: Event) {
    const file = (ev.currentTarget as HTMLInputElement).files?.[0];
    if (!file) return;
    const res = await api.upload<{ url: string }>('/api/admin/events/upload-image', file);
    fCoverUrl = res.url;
  }

  async function saveEvent(e: Event) {
    e.preventDefault();
    saving = true;
    fError = '';
    const gatesList = fGatesText
      .split(',')
      .map((s) => s.trim())
      .filter(Boolean);
    const payload = {
      title: fTitle,
      category: fCategory,
      status: fStatus,
      venue_id: fVenueId,
      organizer_name: fOrganizer,
      tagline: fTagline,
      description: fDescription,
      cover_image_url: fCoverUrl,
      start_at: fStartAt,
      end_at: fStartAt,
      gates_json: JSON.stringify(gatesList.length ? gatesList : ['Gate Utama A']),
      lineup_json: fLineupJson || '[]',
      has_seat_map: fHasSeatMap,
      seat_map_json: parseVenueLayout(fSeatMapJson, fHasSeatMap).layout_type === 'list' && !fHasSeatMap ? '{}' : fSeatMapJson,
      is_featured: fFeatured,
    };
    try {
      if (editingEventId) {
        await api.put(`/api/admin/events/${editingEventId}`, payload);
      } else {
        await api.post('/api/admin/events', payload);
      }
      showEventModal = false;
      await loadAll();
    } catch (err: any) {
      fError = err instanceof ApiError ? err.message : 'Gagal menyimpan event.';
    } finally {
      saving = false;
    }
  }

  function openTierModal(ev: EventItem, tier?: TicketTier) {
    tierTargetEvent = ev;
    editingTierId = tier?.id || null;
    tName = tier?.name || '';
    tCode = tier?.code || '';
    tPrice = tier?.price ?? 250000;
    tQuota = tier?.quota ?? 200;
    tPerks = tier?.perks || '';
    tColor = tier?.badge_color || '#FF4D2D';
    tSeatPrefix = tier?.seat_prefix || '';
    tMaxPerOrder = tier?.max_per_order || 6;
    tError = '';
  }

  async function saveTier(e: Event) {
    e.preventDefault();
    if (!tierTargetEvent) return;
    saving = true;
    tError = '';
    const payload = {
      name: tName,
      code: tCode,
      price: Number(tPrice),
      quota: Number(tQuota),
      perks: tPerks,
      badge_color: tColor,
      seat_prefix: tSeatPrefix.trim().toUpperCase(),
      max_per_order: Number(tMaxPerOrder) || 6,
    };
    try {
      if (editingTierId) {
        await api.put(`/api/admin/tiers/${editingTierId}`, payload);
      } else {
        await api.post(`/api/admin/events/${tierTargetEvent.id}/tiers`, payload);
      }
      tierTargetEvent = null;
      await loadAll();
    } catch (err: any) {
      tError = err instanceof ApiError ? err.message : 'Gagal menyimpan kategori tiket.';
    } finally {
      saving = false;
    }
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D2D] font-bold">
        Katalog Event & Kuota
      </div>
      <h1 class="text-2xl sm:text-3xl font-extrabold tracking-tight">Manajemen Event & Kategori Tiket</h1>
    </div>

    <button
      type="button"
      onclick={openNewEvent}
      class="inline-flex items-center gap-1.5 px-5 py-2.5 rounded-full bg-[#FF4D2D] hover:bg-[#E53E20] text-white text-xs font-bold cursor-pointer"
    >
      <Plus class="w-4 h-4" />
      <span>Buat Event Baru</span>
    </button>
  </div>

  {#if loading}
    <div class="h-64 rounded-3xl bg-[#EFEBE2] animate-pulse"></div>
  {:else}
    <div class="space-y-5">
      {#each events as ev}
        <div class="rounded-3xl bg-white border border-[#DFD8CA] overflow-hidden p-5 sm:p-6 space-y-4">
          <div class="flex flex-col lg:flex-row lg:items-center justify-between gap-4">
            <div class="flex items-start gap-4">
              <img
                src={ev.cover_image_url}
                alt={ev.title}
                class="w-24 h-16 sm:w-32 sm:h-20 rounded-2xl object-cover shrink-0 bg-[#0F1115]"
              />
              <div class="space-y-1">
                <div class="flex flex-wrap items-center gap-1.5">
                  <span class="px-2.5 py-0.5 rounded-full bg-[#0F1115] text-[#C8F65E] font-mono text-[10px] font-bold uppercase">
                    {categoryLabel(ev.category)}
                  </span>
                  <span class="px-2.5 py-0.5 rounded-full bg-[#FAF8F4] border border-[#DFD8CA] font-mono text-[10px] uppercase font-bold">
                    {ev.status}
                  </span>
                  {#if eventLayoutBadge(ev)}
                    <span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-orange-100 text-[#FF4D2D] font-mono text-[10px] font-bold">
                      <Armchair class="w-3 h-3" /> {eventLayoutBadge(ev)}
                    </span>
                  {/if}
                </div>
                <h2 class="text-lg font-extrabold">{ev.title}</h2>
                <div class="text-xs text-[#0F1115]/60">
                  {formatDateTimeID(ev.start_at)} · {ev.venue_name}, {ev.venue_city}
                </div>
              </div>
            </div>

            <div class="flex flex-wrap gap-2 shrink-0">
              <a
                href={`/api/admin/events/${ev.id}/manifest.pdf`}
                target="_blank"
                class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-full border border-[#DFD8CA] text-xs font-bold"
              >
                <FileDown class="w-3.5 h-3.5" />
                <span>Manifest PDF</span>
              </a>
              <button
                type="button"
                onclick={() => openTierModal(ev)}
                class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-full bg-[#FAF8F4] border border-[#DFD8CA] hover:border-[#0F1115] text-xs font-bold cursor-pointer"
              >
                <Ticket class="w-3.5 h-3.5 text-[#FF4D2D]" />
                <span>Tambah Tier</span>
              </button>
              <button
                type="button"
                onclick={() => openEditEvent(ev)}
                class="inline-flex items-center gap-1.5 px-4 py-2 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-bold cursor-pointer"
              >
                <Edit3 class="w-3.5 h-3.5" />
                <span>Edit Event</span>
              </button>
            </div>
          </div>

          <!-- Tiers grid -->
          <div class="grid sm:grid-cols-2 lg:grid-cols-3 gap-3 pt-3 border-t border-[#EFECE4]">
            {#each ev.tiers || [] as tier}
              <div class="rounded-2xl bg-[#FAF8F4] border border-[#E6E1D6] p-3.5 flex items-start justify-between gap-2">
                <div class="space-y-1">
                  <div class="flex items-center gap-1.5">
                    <span class="w-2.5 h-2.5 rounded-full" style={`background:${tier.badge_color}`}></span>
                    <span class="font-bold text-xs">{tier.name}</span>
                  </div>
                  <div class="font-mono text-sm font-extrabold text-[#FF4D2D]">{formatIDR(tier.price)}</div>
                  <div class="font-mono text-[11px] text-[#0F1115]/60">
                    Terjual {tier.sold_count} / {tier.quota} kuota
                  </div>
                </div>
                <button
                  type="button"
                  onclick={() => openTierModal(ev, tier)}
                  class="text-xs font-bold text-[#0F1115]/60 hover:text-[#FF4D2D] cursor-pointer"
                >
                  Edit
                </button>
              </div>
            {/each}
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

{#if showEventModal}
  <div class="fixed inset-0 z-50 bg-black/65 backdrop-blur-xs flex items-end sm:items-center justify-center p-0 sm:p-4">
    <form onsubmit={saveEvent} class="max-w-2xl w-full rounded-t-3xl sm:rounded-3xl bg-white p-5 sm:p-6 pb-[max(1.5rem,env(safe-area-inset-bottom))] space-y-4 max-h-[90dvh] overflow-y-auto shadow-2xl">
      <div class="w-10 h-1 rounded-full bg-slate-300 mx-auto sm:hidden"></div>
      <div class="flex items-center justify-between border-b border-[#EFECE4] pb-3">
        <h2 class="text-lg font-extrabold">{editingEventId ? 'Edit Event' : 'Buat Event Baru'}</h2>
        <button type="button" onclick={() => (showEventModal = false)} class="p-1 cursor-pointer">
          <X class="w-5 h-5" />
        </button>
      </div>

      <div class="grid sm:grid-cols-2 gap-3 text-xs">
        <div class="sm:col-span-2">
          <label class="block font-bold mb-1" for="ev-title">Judul Event</label>
          <input id="ev-title" type="text" required bind:value={fTitle} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        </div>
        <div>
          <label class="block font-bold mb-1" for="ev-cat">Kategori</label>
          <select id="ev-cat" bind:value={fCategory} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] bg-white">
            <option value="musik">Musik & Festival</option>
            <option value="konferensi">Konferensi & Tech</option>
            <option value="olahraga">Olahraga & Run</option>
            <option value="seni">Seni & Pameran</option>
          </select>
        </div>
        <div>
          <label class="block font-bold mb-1" for="ev-ven">Arena / Venue</label>
          <select id="ev-ven" bind:value={fVenueId} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] bg-white">
            {#each venues as v}
              <option value={v.id}>{v.name} ({v.city})</option>
            {/each}
          </select>
        </div>
        <div>
          <label class="block font-bold mb-1" for="ev-start">Tanggal & Jam Mulai</label>
          <input id="ev-start" type="datetime-local" bind:value={fStartAt} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        </div>
        <div>
          <label class="block font-bold mb-1" for="ev-stat">Status Publikasi</label>
          <select id="ev-stat" bind:value={fStatus} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] bg-white">
            <option value="published">Published (Tayang)</option>
            <option value="draft">Draft</option>
            <option value="sold_out">Sold Out</option>
            <option value="ended">Selesai</option>
          </select>
        </div>
        <div class="sm:col-span-2">
          <label class="block font-bold mb-1" for="ev-org">Promotor / Penyelenggara</label>
          <input id="ev-org" type="text" bind:value={fOrganizer} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        </div>
        <div class="sm:col-span-2">
          <label class="block font-bold mb-1" for="ev-tag">Tagline Singkat</label>
          <input id="ev-tag" type="text" bind:value={fTagline} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        </div>
        <div class="sm:col-span-2">
          <label class="block font-bold mb-1" for="ev-desc">Deskripsi Event</label>
          <textarea id="ev-desc" rows="3" bind:value={fDescription} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]"></textarea>
        </div>
        <div class="sm:col-span-2 flex items-center gap-3">
          <input type="text" bind:value={fCoverUrl} placeholder="URL Gambar Cover" class="flex-1 px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
          <label class="inline-flex items-center gap-1.5 px-3.5 py-2.5 rounded-xl bg-[#FAF8F4] border border-[#DFD8CA] font-bold cursor-pointer">
            <Upload class="w-3.5 h-3.5" />
            <span>Upload</span>
            <input type="file" accept=".jpg,.jpeg,.png,.webp" class="hidden" onchange={uploadBanner} />
          </label>
        </div>
        <div class="sm:col-span-2">
          <label class="block font-bold mb-1" for="ev-gates">Pintu / Gate Check-In (pisahkan dengan koma)</label>
          <input id="ev-gates" type="text" bind:value={fGatesText} placeholder="Gate Utama A, Gate VIP Barat, Gate Timur B" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        </div>
        <div class="sm:col-span-2">
          <label class="block font-bold mb-1" for="ev-lineup">Lineup / Pembicara (JSON)</label>
          <textarea id="ev-lineup" rows="2" bind:value={fLineupJson} class="w-full px-3.5 py-2 rounded-xl border border-[#DFD8CA] font-mono text-[11px]"></textarea>
        </div>
        <label class="flex items-center gap-2 font-semibold sm:col-span-2">
          <input type="checkbox" bind:checked={fFeatured} />
          <span>Tampilkan di Hero Slider Utama</span>
        </label>

        <div class="sm:col-span-2">
          <VenueLayoutBuilder
            bind:hasSeatMap={fHasSeatMap}
            bind:seatMapJson={fSeatMapJson}
            tiers={editingEventTiers}
            {masterLayouts}
            title="Bentuk Denah Pilihan Tiket Event"
          />
        </div>
      </div>

      {#if fError}
        <div class="text-xs text-rose-600 font-semibold">{fError}</div>
      {/if}

      <div class="flex justify-end gap-2 pt-2">
        <button type="button" onclick={() => (showEventModal = false)} class="px-4 py-2 rounded-full border border-[#DFD8CA] text-xs font-bold cursor-pointer">
          Batal
        </button>
        <button type="submit" disabled={saving} class="px-5 py-2 rounded-full bg-[#FF4D2D] text-white text-xs font-bold cursor-pointer">
          {saving ? 'Menyimpan...' : 'Simpan Event'}
        </button>
      </div>
    </form>
  </div>
{/if}

{#if tierTargetEvent}
  <div class="fixed inset-0 z-50 bg-black/65 backdrop-blur-xs flex items-end sm:items-center justify-center p-0 sm:p-4">
    <form onsubmit={saveTier} class="max-w-md w-full rounded-t-3xl sm:rounded-3xl bg-white p-5 sm:p-6 pb-[max(1.5rem,env(safe-area-inset-bottom))] space-y-4 max-h-[90dvh] overflow-y-auto shadow-2xl">
      <div class="w-10 h-1 rounded-full bg-slate-300 mx-auto sm:hidden"></div>
      <div class="flex items-center justify-between border-b border-[#EFECE4] pb-3">
        <h2 class="text-base font-extrabold">{editingTierId ? 'Edit Kategori Tiket' : 'Tambah Kategori Tiket'}</h2>
        <button type="button" onclick={() => (tierTargetEvent = null)} class="p-1 cursor-pointer">
          <X class="w-5 h-5" />
        </button>
      </div>
      <div class="space-y-3 text-xs">
        <input type="text" required bind:value={tName} placeholder="Nama Tier (mis: Early Bird VIP)" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        <div class="grid grid-cols-2 gap-2">
          <input type="text" required bind:value={tCode} placeholder="Kode (VIP-EB)" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] font-mono uppercase" />
          <input type="text" bind:value={tColor} placeholder="#FF4D2D" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] font-mono" />
        </div>
        <div class="grid grid-cols-2 gap-2">
          <div>
            <label class="block font-bold mb-1" for="t-price">Harga (Rp)</label>
            <input id="t-price" type="number" min="0" bind:value={tPrice} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
          </div>
          <div>
            <label class="block font-bold mb-1" for="t-quota">Kuota Tiket</label>
            <input id="t-quota" type="number" min="1" bind:value={tQuota} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
          </div>
        </div>
        <div class="grid grid-cols-2 gap-2">
          <div>
            <label class="block font-bold mb-1" for="t-spref">Prefix Kursi (opsional)</label>
            <input id="t-spref" type="text" bind:value={tSeatPrefix} placeholder="mis: V-" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] font-mono uppercase" />
          </div>
          <div>
            <label class="block font-bold mb-1" for="t-max">Maks / Order</label>
            <input id="t-max" type="number" min="1" max="20" bind:value={tMaxPerOrder} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
          </div>
        </div>
        <textarea rows="2" bind:value={tPerks} placeholder="Benefit & akses gate tier ini" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]"></textarea>
      </div>
      {#if tError}
        <div class="text-xs text-rose-600 font-semibold">{tError}</div>
      {/if}
      <div class="flex justify-end gap-2">
        <button type="button" onclick={() => (tierTargetEvent = null)} class="px-4 py-2 rounded-full border border-[#DFD8CA] text-xs font-bold cursor-pointer">
          Batal
        </button>
        <button type="submit" disabled={saving} class="px-5 py-2 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-bold cursor-pointer">
          Simpan Tier
        </button>
      </div>
    </form>
  </div>
{/if}
