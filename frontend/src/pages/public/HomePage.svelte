<script lang="ts">
  import { onMount } from 'svelte';
  import {
    Calendar,
    MapPin,
    Search,
    ArrowRight,
    ChevronLeft,
    ChevronRight,
    QrCode,
    Ticket,
    Sparkles,
    Armchair,
    ScanLine,
    Flame,
  } from '@lucide/svelte';
  import { api, type CompanySetting, type EventItem, type Venue } from '../../lib/api';
  import { categoryLabel, formatDateID, formatIDR } from '../../lib/format';
  import { navigate, router } from '../../lib/router.svelte';
  import VenueRadarMap from '../../components/VenueRadarMap.svelte';

  let { profile }: { profile: CompanySetting | null } = $props();

  let events = $state<EventItem[]>([]);
  let venues = $state<Venue[]>([]);
  let loading = $state(true);

  let selectedCategory = $state('semua');
  let searchQuery = $state('');
  let heroSearch = $state('');
  let slideIdx = $state(0);

  const featuredEvents = $derived(
    events.filter((e) => e.is_featured).length > 0
      ? events.filter((e) => e.is_featured)
      : events.slice(0, 3)
  );

  const activeSlide = $derived(featuredEvents[slideIdx % Math.max(1, featuredEvents.length)] || null);

  const filteredEvents = $derived.by(() => {
    const q = searchQuery.trim().toLowerCase();
    return events.filter((e) => {
      if (selectedCategory !== 'semua' && e.category !== selectedCategory) return false;
      if (q) {
        const hay = `${e.title} ${e.tagline} ${e.venue_name || ''} ${e.venue_city || ''} ${e.category}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
  });

  const showSpotlight = $derived(selectedCategory === 'semua' && !searchQuery.trim() && filteredEvents.length >= 4);

  const categories = [
    { id: 'semua', label: 'Semua Event' },
    { id: 'musik', label: 'Musik & Festival' },
    { id: 'konferensi', label: 'Konferensi & Tech' },
    { id: 'olahraga', label: 'Olahraga & Run' },
    { id: 'seni', label: 'Seni & Pameran' },
  ];

  onMount(() => {
    const params = new URLSearchParams(router.search);
    const s = params.get('search');
    if (s) searchQuery = s;

    Promise.all([
      api.get<{ events: EventItem[] }>('/api/public/events'),
      api.get<{ venues: Venue[] }>('/api/public/venues'),
    ])
      .then(([evRes, venRes]) => {
        events = evRes.events || [];
        venues = venRes.venues || [];
      })
      .finally(() => {
        loading = false;
      });

    const timer = setInterval(() => {
      if (featuredEvents.length > 1) {
        slideIdx = (slideIdx + 1) % featuredEvents.length;
      }
    }, 6000);
    return () => clearInterval(timer);
  });

  function prevSlide() {
    if (featuredEvents.length <= 1) return;
    slideIdx = (slideIdx - 1 + featuredEvents.length) % featuredEvents.length;
  }

  function nextSlide() {
    if (featuredEvents.length <= 1) return;
    slideIdx = (slideIdx + 1) % featuredEvents.length;
  }

  function submitHeroSearch(e: Event) {
    e.preventDefault();
    searchQuery = heroSearch;
    document.getElementById('events-grid')?.scrollIntoView({ behavior: 'smooth' });
  }
</script>

<!-- Hero Stage Spotlight + Live Pass Card -->
<section class="relative w-full bg-[#0F1115] overflow-hidden">
  {#if activeSlide}
    <img
      src={activeSlide.cover_image_url}
      alt={activeSlide.title}
      class="absolute inset-0 w-full h-full object-cover object-center transition-all duration-700 opacity-50 scale-[1.02]"
    />
  {/if}
  <div class="absolute inset-0 bg-gradient-to-t from-[#0F1115] via-[#0F1115]/72 to-[#0F1115]/45"></div>
  <div class="absolute inset-0 bg-gradient-to-r from-[#0F1115]/95 via-[#0F1115]/60 to-[#0F1115]/35"></div>

  <div class="relative z-10 w-full max-w-7xl mx-auto px-4 sm:px-6 py-10 sm:py-14 lg:py-16">
    {#if activeSlide}
      {@const remaining = Math.max(0, (activeSlide.total_quota || 0) - (activeSlide.total_sold || 0))}
      {@const pct = activeSlide.total_quota ? Math.min(100, Math.round(((activeSlide.total_sold || 0) / activeSlide.total_quota) * 100)) : 0}
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-10 items-center">
        <!-- Left: Headline, Venue & Quick Search -->
        <div class="lg:col-span-7 space-y-5 text-white">
          <div class="flex flex-wrap items-center gap-2">
            <span class="px-3 py-1 rounded-full bg-[#C8F65E] text-[#0F1115] font-mono text-[11px] font-bold uppercase tracking-wider">
              {categoryLabel(activeSlide.category)}
            </span>
            {#if activeSlide.has_seat_map}
              <span class="inline-flex items-center gap-1 px-3 py-1 rounded-full bg-white/15 backdrop-blur-md text-white font-mono text-[11px] font-semibold">
                <Armchair class="w-3.5 h-3.5 text-[#C8F65E]" />
                Pilih Kursi Live
              </span>
            {/if}
            <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-white/12 backdrop-blur-md text-white/90 text-xs font-medium">
              <Calendar class="w-3.5 h-3.5 text-[#FF4D2D]" />
              {formatDateID(activeSlide.start_at)}
            </span>
          </div>

          <h1 class="text-3xl sm:text-5xl lg:text-[54px] font-bold tracking-tight leading-[1.06]">
            {activeSlide.title}
          </h1>

          <p class="text-sm sm:text-base text-white/80 max-w-xl leading-relaxed">
            {activeSlide.tagline}
          </p>

          <div class="flex flex-wrap items-center gap-x-5 gap-y-2 text-xs sm:text-sm text-white/85">
            <span class="inline-flex items-center gap-1.5">
              <MapPin class="w-4 h-4 text-[#FF4D2D]" />
              {activeSlide.venue_name}, {activeSlide.venue_city}
            </span>
            <span class="font-mono text-[#C8F65E] font-bold">
              Mulai {formatIDR(activeSlide.min_price)}
            </span>
          </div>

          <!-- Instant Hero Search Bar -->
          <form onsubmit={submitHeroSearch} class="pt-1 flex flex-col sm:flex-row gap-2.5 max-w-xl">
            <div class="relative flex-1">
              <Search class="w-4 h-4 text-white/50 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
              <input
                type="text"
                bind:value={heroSearch}
                placeholder="Cari konser, festival, atau kota..."
                class="w-full pl-10 pr-4 py-3 rounded-full bg-white/10 backdrop-blur-md border border-white/20 text-sm text-white placeholder:text-white/55 focus:outline-none focus:border-[#C8F65E] focus:bg-white/15"
              />
            </div>
            <button
              type="submit"
              class="px-5 py-3 rounded-full bg-[#C8F65E] hover:bg-white text-[#0F1115] font-bold text-xs sm:text-sm inline-flex items-center justify-center gap-1.5 transition-colors cursor-pointer shrink-0"
            >
              <span>Temukan Event</span>
              <ArrowRight class="w-4 h-4" />
            </button>
          </form>

          {#if featuredEvents.length > 1}
            <div class="pt-2 flex items-center gap-3">
              <div class="flex items-center gap-2">
                {#each featuredEvents as _, i}
                  <button
                    type="button"
                    onclick={() => (slideIdx = i)}
                    class="h-2 rounded-full transition-all cursor-pointer {i === slideIdx % featuredEvents.length
                      ? 'w-8 bg-[#C8F65E]'
                      : 'w-2 bg-white/30 hover:bg-white/60'}"
                    aria-label={`Slide ${i + 1}`}
                  ></button>
                {/each}
              </div>
              <div class="flex items-center gap-1.5 ml-2">
                <button
                  type="button"
                  onclick={prevSlide}
                  class="w-8 h-8 rounded-full bg-white/10 hover:bg-white/20 border border-white/15 text-white flex items-center justify-center cursor-pointer"
                  aria-label="Sebelumnya"
                >
                  <ChevronLeft class="w-4 h-4" />
                </button>
                <button
                  type="button"
                  onclick={nextSlide}
                  class="w-8 h-8 rounded-full bg-white/10 hover:bg-white/20 border border-white/15 text-white flex items-center justify-center cursor-pointer"
                  aria-label="Berikutnya"
                >
                  <ChevronRight class="w-4 h-4" />
                </button>
              </div>
            </div>
          {/if}
        </div>

        <!-- Right: Live Ticket Pass Preview Card -->
        <div class="lg:col-span-5">
          <div class="rounded-3xl bg-[#161922]/92 backdrop-blur-xl border border-white/15 shadow-2xl overflow-hidden text-white">
            <div class="p-5 space-y-4">
              <div class="flex items-center justify-between gap-2">
                <span class="inline-flex items-center gap-1.5 font-mono text-[10px] uppercase tracking-widest text-[#C8F65E] font-bold">
                  <Flame class="w-3.5 h-3.5 text-[#FF4D2D]" />
                  Spotlight Pass
                </span>
                <span class="font-mono text-[11px] px-2.5 py-0.5 rounded-full bg-white/10 text-white/85">
                  Sisa {remaining} tiket
                </span>
              </div>

              <div class="flex items-center gap-3.5">
                <img
                  src={activeSlide.cover_image_url}
                  alt={activeSlide.title}
                  class="w-16 h-16 rounded-2xl object-cover border border-white/15 shrink-0"
                />
                <div class="min-w-0">
                  <div class="font-display font-bold text-base leading-snug line-clamp-2">{activeSlide.title}</div>
                  <div class="text-xs text-white/65 truncate mt-0.5">{activeSlide.organizer_name}</div>
                </div>
              </div>

              {#if (activeSlide.tiers || []).length > 0}
                <div class="space-y-1.5">
                  {#each (activeSlide.tiers || []).slice(0, 3) as tier}
                    <div class="flex items-center justify-between px-3 py-2 rounded-xl bg-white/[0.05] border border-white/10 text-xs">
                      <span class="font-semibold text-white/90 truncate">{tier.name}</span>
                      <span class="font-mono font-bold text-[#C8F65E] shrink-0">
                        {tier.price === 0 ? 'Gratis' : formatIDR(tier.price)}
                      </span>
                    </div>
                  {/each}
                </div>
              {/if}

              <div class="space-y-1.5">
                <div class="flex items-center justify-between text-[11px] font-mono text-white/60">
                  <span>Ketersediaan Kuota</span>
                  <span>{pct}% terjual</span>
                </div>
                <div class="h-1.5 w-full rounded-full bg-white/10 overflow-hidden">
                  <div class="h-full bg-[#FF4D2D] rounded-full" style={`width:${Math.max(8, pct)}%`}></div>
                </div>
              </div>
            </div>

            <!-- Perforated Ticket Divider -->
            <div class="relative flex items-center px-5">
              <span class="w-4 h-4 rounded-full bg-[#0F1115] -ml-7 shrink-0"></span>
              <div class="flex-1 border-t border-dashed border-white/20"></div>
              <span class="w-4 h-4 rounded-full bg-[#0F1115] -mr-7 shrink-0"></span>
            </div>

            <div class="p-4 sm:p-5 flex items-center gap-2.5">
              <button
                type="button"
                onclick={() => navigate(`/event/${activeSlide.slug}`)}
                class="flex-1 inline-flex items-center justify-center gap-2 px-5 py-3 rounded-full bg-[#FF4D2D] hover:bg-[#E63E20] text-white font-bold text-xs sm:text-sm shadow-lg transition-all cursor-pointer"
              >
                <Ticket class="w-4 h-4" />
                <span>Beli Tiket Sekarang</span>
                <ArrowRight class="w-4 h-4" />
              </button>
              <a
                href="#events-grid"
                class="px-4 py-3 rounded-full bg-white/10 hover:bg-white/20 border border-white/15 text-white font-bold text-xs transition-colors shrink-0"
              >
                Semua ({events.length})
              </a>
            </div>
          </div>
        </div>
      </div>
    {:else if loading}
      <div class="py-12 text-white/60 font-mono text-sm">Memuat daftar event...</div>
    {/if}
  </div>
</section>

<!-- Events Explorer & Filters -->
<section id="events-grid" class="max-w-7xl mx-auto px-4 sm:px-6 py-12 sm:py-16 space-y-8">
  <div class="flex flex-col lg:flex-row lg:items-end justify-between gap-5">
    <div>
      <div class="inline-flex items-center gap-2 font-mono text-[11px] uppercase tracking-[0.16em] text-[#FF4D2D] font-bold">
        <Sparkles class="w-3.5 h-3.5" />
        <span>Kalender Event Resmi</span>
      </div>
      <h2 class="text-2xl sm:text-4xl font-bold tracking-tight mt-1 text-[#0F1115]">
        Pilih Event &amp; Amankan Pass
      </h2>
    </div>

    <div class="relative w-full lg:w-80">
      <Search class="w-4 h-4 text-[#0F1115]/45 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
      <input
        type="text"
        bind:value={searchQuery}
        placeholder="Cari konser, seminar, atau kota..."
        class="w-full pl-10 pr-4 py-2.5 rounded-full bg-white border border-[#DFD8CA] text-sm focus:outline-none focus:border-[#0F1115]"
      />
    </div>
  </div>

  <!-- Category Pills -->
  <div class="flex items-center gap-2 overflow-x-auto no-scrollbar pb-1 snap-x">
    {#each categories as cat}
      <button
        type="button"
        onclick={() => (selectedCategory = cat.id)}
        class="snap-start px-4 py-2 rounded-full text-xs font-bold whitespace-nowrap border transition-all active:scale-95 cursor-pointer {selectedCategory === cat.id
          ? 'bg-[#0F1115] border-[#0F1115] text-[#C8F65E]'
          : 'bg-white border-[#DFD8CA] text-[#0F1115]/75 hover:border-[#0F1115]'}"
      >
        {cat.label}
      </button>
    {/each}
  </div>

  <!-- Event Cards Grid (Balanced Bento Spotlight when unfiltered) -->
  {#if loading}
    <div class="grid md:grid-cols-2 lg:grid-cols-3 gap-6">
      {#each [1, 2, 3] as _}
        <div class="h-96 rounded-3xl bg-[#EFEBE2] animate-pulse"></div>
      {/each}
    </div>
  {:else if filteredEvents.length === 0}
    <div class="rounded-3xl bg-white border border-[#DFD8CA] p-12 text-center space-y-3">
      <div class="font-bold text-lg text-[#0F1115]">Event tidak ditemukan</div>
      <p class="text-sm text-[#0F1115]/60">Coba ubah filter kategori atau kata kunci pencarian Anda.</p>
      <button
        type="button"
        onclick={() => {
          selectedCategory = 'semua';
          searchQuery = '';
          heroSearch = '';
        }}
        class="px-5 py-2 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-bold cursor-pointer"
      >
        Reset Filter
      </button>
    </div>
  {:else}
    <div class="grid md:grid-cols-2 lg:grid-cols-3 gap-6">
      {#each filteredEvents as ev, idx}
        {@const pctSold = ev.total_quota ? Math.min(100, Math.round(((ev.total_sold || 0) / ev.total_quota) * 100)) : 0}
        {@const isSpotlight = showSpotlight && idx === 0}
        <article
          class="group rounded-3xl bg-white border border-[#DFD8CA] overflow-hidden flex flex-col hover:border-[#0F1115] hover:shadow-xl transition-all duration-300 {isSpotlight
            ? 'lg:col-span-2 lg:grid lg:grid-cols-12'
            : ''}"
        >
          <div class="relative bg-[#0F1115] overflow-hidden {isSpotlight ? 'aspect-[16/10] lg:aspect-auto lg:h-full lg:col-span-6' : 'aspect-[16/10]'}">
            <img
              src={ev.cover_image_url}
              alt={ev.title}
              class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
            />
            <div class="absolute inset-0 bg-gradient-to-t from-black/70 via-transparent to-black/20"></div>
            <div class="absolute top-3 left-3 flex flex-wrap gap-1.5">
              <span class="px-2.5 py-1 rounded-full bg-[#0F1115]/85 backdrop-blur-md text-[#C8F65E] font-mono text-[10px] font-bold uppercase">
                {categoryLabel(ev.category)}
              </span>
              {#if ev.has_seat_map}
                <span class="px-2.5 py-1 rounded-full bg-[#FF4D2D] text-white font-mono text-[10px] font-bold uppercase">
                  Pilih Kursi
                </span>
              {/if}
              {#if ev.queue_info?.high_demand}
                <span class="px-2.5 py-1 rounded-full bg-[#C8F65E] text-[#0F1115] font-mono text-[10px] font-bold uppercase inline-flex items-center gap-1">
                  <Flame class="w-3 h-3 text-[#FF4D2D]" />
                  {ev.queue_info.is_busy ? `Antrian (${ev.queue_info.waiting_count})` : 'War Tiket'}
                </span>
              {/if}
            </div>
            <div class="absolute bottom-3 left-3 right-3 flex items-end justify-between text-white">
              <div class="font-mono text-xs font-bold bg-black/60 backdrop-blur-md px-2.5 py-1 rounded-lg">
                {formatDateID(ev.start_at)}
              </div>
              <div class="font-mono text-xs font-bold bg-[#C8F65E] text-[#0F1115] px-2.5 py-1 rounded-lg">
                {ev.min_price === 0 ? 'Gratis' : `Mulai ${formatIDR(ev.min_price)}`}
              </div>
            </div>
          </div>

          <div class="p-5 sm:p-6 flex-1 flex flex-col justify-between gap-4 {isSpotlight ? 'lg:col-span-6' : ''}">
            <div class="space-y-2.5">
              {#if isSpotlight}
                <span class="inline-flex items-center gap-1 font-mono text-[10px] uppercase tracking-widest text-[#FF4D2D] font-bold">
                  <Flame class="w-3.5 h-3.5" /> Pilihan Utama
                </span>
              {/if}
              <h3 class="font-display font-bold leading-snug text-[#0F1115] group-hover:text-[#FF4D2D] transition-colors {isSpotlight ? 'text-2xl' : 'text-xl'}">
                {ev.title}
              </h3>
              <p class="text-xs sm:text-sm text-[#0F1115]/65 {isSpotlight ? 'line-clamp-3' : 'line-clamp-2'} leading-relaxed">
                {ev.tagline}
              </p>
              <div class="flex items-center gap-1.5 text-xs font-medium text-[#0F1115]/75 pt-1">
                <MapPin class="w-3.5 h-3.5 text-[#FF4D2D] shrink-0" />
                <span class="truncate">{ev.venue_name}, {ev.venue_city}</span>
              </div>
            </div>

            <div class="space-y-3 pt-3 border-t border-[#EFECE4]">
              <div class="flex items-center justify-between text-[11px] font-mono text-[#0F1115]/60">
                <span>{(ev.tiers || []).length} Kategori Tiket</span>
                <span>Tersisa {Math.max(0, (ev.total_quota || 0) - (ev.total_sold || 0))} pass</span>
              </div>
              <div class="h-1.5 w-full rounded-full bg-[#EFECE4] overflow-hidden">
                <div class="h-full bg-[#FF4D2D] rounded-full" style={`width:${Math.max(6, pctSold)}%`}></div>
              </div>
              <button
                type="button"
                onclick={() => navigate(`/event/${ev.slug}`)}
                class="w-full py-2.5 rounded-full bg-[#0F1115] group-hover:bg-[#FF4D2D] text-white text-xs font-bold flex items-center justify-center gap-1.5 transition-all active:scale-[0.98] cursor-pointer"
              >
                <span>Pilih Tiket &amp; Detail</span>
                <ArrowRight class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        </article>
      {/each}
    </div>
  {/if}
</section>

<!-- City & Venue Explorer -->
<section class="bg-[#0F1115] py-14 sm:py-20 border-y border-white/10">
  <div class="max-w-7xl mx-auto px-4 sm:px-6">
    <VenueRadarMap {venues} {events} />
  </div>
</section>

<!-- Buyer-First 3-Step Flow -->
<section class="max-w-7xl mx-auto px-4 sm:px-6 py-14 sm:py-16">
  <div class="rounded-3xl bg-white border border-[#DFD8CA] p-6 sm:p-10 grid md:grid-cols-3 gap-6">
    <div class="space-y-2.5">
      <div class="w-10 h-10 rounded-2xl bg-[#FF4D2D]/12 text-[#FF4D2D] flex items-center justify-center">
        <Armchair class="w-5 h-5" />
      </div>
      <div class="font-mono text-[11px] font-bold uppercase tracking-wider text-[#FF4D2D]">01 · Pilih Kursi Live</div>
      <h3 class="font-bold text-lg text-[#0F1115]">Denah Tribun &amp; Promo Instan</h3>
      <p class="text-sm text-[#0F1115]/65 leading-relaxed">
        Pilih kategori festival atau klik langsung nomor kursi tribun yang tersedia, lengkap dengan potongan kode promo.
      </p>
    </div>

    <div class="space-y-2.5">
      <div class="w-10 h-10 rounded-2xl bg-[#0F1115] text-[#C8F65E] flex items-center justify-center">
        <QrCode class="w-5 h-5" />
      </div>
      <div class="font-mono text-[11px] font-bold uppercase tracking-wider text-[#0F1115]/60">02 · E-Ticket QR Siap Unduh</div>
      <h3 class="font-bold text-lg text-[#0F1115]">Pass Digital &amp; Cetak PDF</h3>
      <p class="text-sm text-[#0F1115]/65 leading-relaxed">
        Begitu pembayaran terverifikasi atau klaim pass gratis selesai, E-Ticket QR langsung siap dipakai di ponsel maupun dicetak.
      </p>
    </div>

    <div class="space-y-2.5">
      <div class="w-10 h-10 rounded-2xl bg-[#C8F65E] text-[#0F1115] flex items-center justify-center">
        <ScanLine class="w-5 h-5" />
      </div>
      <div class="font-mono text-[11px] font-bold uppercase tracking-wider text-[#0F1115]/60">03 · Masuk Gate Tanpa Antre</div>
      <h3 class="font-bold text-lg text-[#0F1115]">Check-In Sekali Pindai</h3>
      <p class="text-sm text-[#0F1115]/65 leading-relaxed">
        Tunjukkan QR E-Ticket ke petugas gate saat hari H untuk masuk ke area panggung dengan cepat dan aman dari duplikasi.
      </p>
    </div>
  </div>
</section>
