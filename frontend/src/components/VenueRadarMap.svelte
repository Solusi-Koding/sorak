<script lang="ts">
  import { MapPin, Users, ArrowRight, Radio, Calendar, Ticket } from '@lucide/svelte';
  import type { EventItem, Venue } from '../lib/api';
  import { formatDateID, formatIDR } from '../lib/format';
  import { IDN_PATH, NEIGHBOR_PATH } from '../lib/naturalEarthData';
  import { navigate } from '../lib/router.svelte';

  let { venues = [], events = [] }: { venues: Venue[]; events?: EventItem[] } = $props();

  let selectedCity = $state<string>('Semua');
  let selectedId = $state<number>(0);

  const cities = $derived.by(() => {
    const seen = new Set<string>();
    const list = ['Semua'];
    for (const v of venues) {
      const c = (v.city || '').split(',')[0].trim();
      const short = c.replace(/^Jakarta\s+.*/i, 'Jakarta');
      if (short && !seen.has(short)) {
        seen.add(short);
        list.push(short);
      }
    }
    return list;
  });

  const filteredVenues = $derived.by(() => {
    if (selectedCity === 'Semua') return venues;
    return venues.filter((v) => (v.city || '').toLowerCase().includes(selectedCity.toLowerCase()));
  });

  const activeVenue = $derived(
    filteredVenues.find((v) => v.id === selectedId) || filteredVenues[0] || venues[0] || null
  );

  const venueEvents = $derived.by(() => {
    if (!activeVenue) return [];
    return events.filter((e) => e.venue_id === activeVenue.id);
  });

  function project(lat: number, lng: number): [number, number] {
    const x = ((lng - 94.5) / 25.0) * 640;
    const y = ((6.5 - lat) / 16.1) * 350;
    return [x, y];
  }

  function facilitiesFor(v: Venue | null): string[] {
    if (!v?.facilities_json) return [];
    try {
      const parsed = JSON.parse(v.facilities_json);
      return Array.isArray(parsed) ? parsed : [];
    } catch {
      return [];
    }
  }

  function labelOffset(v: Venue, idx: number): { dx: number; dy: number; anchor: 'start' | 'middle' | 'end'; short: string } {
    const c = (v.code || '').toUpperCase();
    if (c === 'JKT-GBK') return { dx: -5, dy: -6, anchor: 'end', short: 'SENAYAN GBK' };
    if (c === 'JKT-TIN') return { dx: 6, dy: 8, anchor: 'start', short: 'TENNIS INDOOR' };
    if (c === 'BDG-BCH') return { dx: 0, dy: 9, anchor: 'middle', short: 'BANDUNG' };
    if (c === 'YOG-JNM') return { dx: 0, dy: -6, anchor: 'middle', short: 'YOGYAKARTA' };
    if (c === 'SBY-PKS') return { dx: 4, dy: -6, anchor: 'start', short: 'SURABAYA' };
    return { dx: idx % 2 === 0 ? 0 : 4, dy: idx % 2 === 0 ? -6 : 8, anchor: 'middle', short: (v.city || v.code).toUpperCase() };
  }
</script>

<div class="space-y-7 text-white">
  <div class="flex flex-col lg:flex-row lg:items-end justify-between gap-4">
    <div class="space-y-2 max-w-2xl">
      <div class="inline-flex items-center gap-2 font-mono text-[11px] uppercase tracking-[0.16em] text-[#C8F65E] font-bold">
        <Radio class="w-3.5 h-3.5 animate-pulse" />
        <span>Jelajah Kota &amp; Arena Konser</span>
      </div>
      <h2 class="text-2xl sm:text-4xl font-extrabold tracking-tight text-white">
        {venues.length || 5} Venue Pilihan di Pulau Jawa
      </h2>
      <p class="text-sm text-white/70 leading-relaxed">
        Pilih kota atau klik titik arena di peta untuk melihat fasilitas lokasi dan jadwal acara terdekat di venue tersebut.
      </p>
    </div>

    <div class="flex flex-wrap gap-1.5">
      {#each cities as city}
        <button
          type="button"
          onclick={() => {
            selectedCity = city;
            selectedId = 0;
          }}
          class="px-3.5 py-1.5 rounded-full text-xs font-bold border transition-colors cursor-pointer {selectedCity === city
            ? 'bg-[#C8F65E] border-[#C8F65E] text-[#0F1115]'
            : 'bg-white/[0.06] border-white/15 text-white/80 hover:bg-white/15'}"
        >
          {city}
        </button>
      {/each}
    </div>
  </div>

  <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
    <!-- Left: Venue Selector + Active Venue Details & Upcoming Events -->
    <div class="lg:col-span-5 min-w-0 space-y-3">
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-1 gap-2">
        {#each filteredVenues as v}
          {@const isSel = activeVenue?.id === v.id}
          {@const evCount = events.filter((e) => e.venue_id === v.id).length}
          <button
            type="button"
            onclick={() => (selectedId = v.id)}
            class="text-left px-3.5 py-2.5 rounded-xl border transition-all cursor-pointer flex items-center justify-between gap-2 {isSel
              ? 'bg-[#FF4D2D] border-[#FF4D2D] text-white shadow-lg'
              : 'bg-white/[0.04] border-white/10 text-white/80 hover:bg-white/[0.08]'}"
          >
            <div class="min-w-0">
              <div class="font-mono text-[10px] uppercase tracking-wider {isSel ? 'text-[#C8F65E]' : 'text-white/50'}">
                {v.city} · {evCount} Event
              </div>
              <div class="font-bold text-sm truncate">{v.name}</div>
            </div>
            <span class="font-mono text-[11px] shrink-0 px-2 py-0.5 rounded-full {isSel ? 'bg-black/25 text-white' : 'bg-white/10 text-white/70'}">
              {v.capacity.toLocaleString('id-ID')} cap
            </span>
          </button>
        {/each}
      </div>

      {#if activeVenue}
        <div class="rounded-2xl bg-white/[0.05] border border-white/15 p-4 space-y-3">
          <div class="flex items-start justify-between gap-2">
            <div>
              <div class="text-[11px] font-mono text-[#C8F65E] uppercase font-bold">{activeVenue.venue_type}</div>
              <div class="font-bold text-base text-white mt-0.5">{activeVenue.name}</div>
            </div>
            <span class="inline-flex items-center gap-1 text-xs font-mono bg-white/10 px-2.5 py-1 rounded-full shrink-0">
              <Users class="w-3.5 h-3.5 text-[#C8F65E]" />
              {activeVenue.capacity.toLocaleString('id-ID')}
            </span>
          </div>
          <div class="text-xs text-white/65 flex items-start gap-1.5">
            <MapPin class="w-3.5 h-3.5 text-[#FF4D2D] shrink-0 mt-0.5" />
            <span>{activeVenue.address}, {activeVenue.city}</span>
          </div>
          <div class="flex flex-wrap gap-1.5">
            {#each facilitiesFor(activeVenue) as fac}
              <span class="px-2 py-0.5 rounded-full bg-white/10 text-[11px] text-white/85">{fac}</span>
            {/each}
          </div>

          {#if venueEvents.length > 0}
            <div class="pt-3 border-t border-white/10 space-y-2">
              <div class="font-mono text-[10px] uppercase tracking-wider text-white/55">Jadwal di Arena Ini</div>
              {#each venueEvents as ve}
                <button
                  type="button"
                  onclick={() => navigate(`/event/${ve.slug}`)}
                  class="w-full text-left p-2.5 rounded-xl bg-black/30 hover:bg-black/50 border border-white/10 hover:border-[#C8F65E]/50 flex items-center justify-between gap-3 transition-colors cursor-pointer"
                >
                  <div class="min-w-0">
                    <div class="text-xs font-bold text-white truncate">{ve.title}</div>
                    <div class="text-[11px] text-white/60 flex items-center gap-2 mt-0.5">
                      <span class="inline-flex items-center gap-1"><Calendar class="w-3 h-3 text-[#FF4D2D]" /> {formatDateID(ve.start_at)}</span>
                      <span class="font-mono text-[#C8F65E] font-bold">{formatIDR(ve.min_price)}</span>
                    </div>
                  </div>
                  <ArrowRight class="w-4 h-4 text-[#C8F65E] shrink-0" />
                </button>
              {/each}
            </div>
          {:else}
            <div class="pt-2 border-t border-white/10 flex justify-end">
              <button
                type="button"
                onclick={() => navigate(`/?search=${encodeURIComponent(activeVenue.city)}#events-grid`)}
                class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-full bg-[#C8F65E] text-[#0F1115] text-xs font-bold hover:bg-white transition-colors cursor-pointer"
              >
                <Ticket class="w-3.5 h-3.5" />
                <span>Cari Event di {activeVenue.city}</span>
              </button>
            </div>
          {/if}
        </div>
      {/if}
    </div>

    <!-- Right: Interactive Arena Map -->
    <div class="lg:col-span-7 min-w-0">
      <div class="rounded-3xl bg-[#090B0E] border border-white/15 p-3 sm:p-5 shadow-2xl overflow-hidden">
        <div class="flex items-center justify-between text-[11px] font-mono text-white/55 pb-2 px-1">
          <span>PETA VENUE KONSER &amp; FESTIVAL · PULAU JAWA</span>
          <span class="text-[#C8F65E] inline-flex items-center gap-1.5">
            <span class="w-1.5 h-1.5 rounded-full bg-[#C8F65E] animate-pulse"></span>
            E-TICKET QR AKTIF
          </span>
        </div>
        <svg viewBox="255 245 275 102" class="w-full h-auto block rounded-2xl bg-[#11151D]">
          <defs>
            <radialGradient id="stageGlow" cx="50%" cy="50%" r="50%">
              <stop offset="0%" stop-color="#FF4D2D" stop-opacity="0.45" />
              <stop offset="100%" stop-color="#FF4D2D" stop-opacity="0" />
            </radialGradient>
          </defs>
          <path d={NEIGHBOR_PATH} fill="#181D27" stroke="#232A38" stroke-width="0.4" />
          <path d={IDN_PATH} fill="#1F2633" stroke="#364156" stroke-width="0.55" />

          {#each venues as v, idx}
            {@const [rawX, rawY] = project(v.latitude || -6.21, v.longitude || 106.8)}
            {@const px = v.code === 'JKT-TIN' ? rawX + 2.5 : rawX}
            {@const py = v.code === 'JKT-TIN' ? rawY + 2.5 : rawY}
            {@const isSel = activeVenue?.id === v.id}
            {@const lbl = labelOffset(v, idx)}
            <g
              class="cursor-pointer"
              onclick={() => {
                selectedCity = 'Semua';
                selectedId = v.id;
              }}
              onkeydown={(e) => {
                if (e.key === 'Enter') {
                  selectedCity = 'Semua';
                  selectedId = v.id;
                }
              }}
              role="button"
              tabindex="0"
            >
              {#if isSel}
                <circle cx={px} cy={py} r="13" fill="url(#stageGlow)" />
                <circle cx={px} cy={py} r="5.5" fill="none" stroke="#C8F65E" stroke-width="0.8" opacity="0.9">
                  <animate attributeName="r" from="4" to="11" dur="1.8s" repeatCount="indefinite" />
                  <animate attributeName="opacity" from="0.9" to="0" dur="1.8s" repeatCount="indefinite" />
                </circle>
              {/if}
              <circle
                cx={px}
                cy={py}
                r={isSel ? 3.8 : 2.6}
                fill={isSel ? '#FF4D2D' : '#C8F65E'}
                stroke="#0F1115"
                stroke-width="0.8"
              />
              <text
                x={px + lbl.dx}
                y={py + lbl.dy}
                text-anchor={lbl.anchor}
                fill={isSel ? '#FFFFFF' : '#9AA4B8'}
                font-size={isSel ? '4.4' : '3.6'}
                font-weight="700"
                font-family="monospace"
              >
                {lbl.short}
              </text>
            </g>
          {/each}
        </svg>
      </div>
    </div>
  </div>
</div>
