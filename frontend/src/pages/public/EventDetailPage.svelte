<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import {
    Calendar,
    MapPin,
    Clock,
    DoorOpen,
    Ticket,
    Plus,
    Minus,
    Tag,
    CheckCircle2,
    ArrowLeft,
    Users,
    AlertCircle,
    Sparkles,
    ShieldCheck,
    Flame,
  } from '@lucide/svelte';
  import {
    api,
    ApiError,
    type CompanySetting,
    type EventItem,
    type PromoCode,
    type QueueStatus,
    type TicketTier,
  } from '../../lib/api';
  import { categoryLabel, formatDateTimeID, formatIDR, formatIDRStrict } from '../../lib/format';
  import { navigate } from '../../lib/router.svelte';
  import { parseVenueLayout } from '../../lib/venuePresets';
  import VenueSeatMap from '../../components/VenueSeatMap.svelte';
  import WaitingRoomView from '../../components/WaitingRoomView.svelte';

  let {
    slug,
    profile,
    demo = false,
  }: { slug: string; profile: CompanySetting | null; demo?: boolean } = $props();

  let event = $state<EventItem | null>(null);
  let loading = $state(true);
  let errorMsg = $state('');

  // Virtual Waiting Room State
  let serverDemo = $state(false);
  const isDemo = $derived(serverDemo || demo);
  let queueStatus = $state<QueueStatus | null>(null);
  let queueExpiresAt = $state(0);
  let nowMs = $state(Date.now());
  let fastTracking = $state(false);
  let simLoading = $state(false);
  let pollTimer: number | undefined;
  let heartbeatTimer: number | undefined;
  let tickTimer: number | undefined;

  // Standing / general qty by tierId
  let qtyMap = $state<Record<number, number>>({});
  // Seated selection: { seatCode, tier }
  let selectedSeats = $state<Array<{ seat: string; tier: TicketTier }>>([]);

  // Promo
  let promoInput = $state('');
  let appliedPromo = $state<PromoCode | null>(null);
  let discountAmount = $state(0);
  let promoMessage = $state('');
  let promoError = $state('');
  let checkingPromo = $state(false);

  // Buyer Checkout Form
  let buyerName = $state('');
  let buyerEmail = $state('');
  let buyerPhone = $state('');
  let buyerCity = $state('');
  let paymentMethod = $state('transfer_bank');
  let notes = $state('');
  let customizeHolders = $state(false);
  let holderNamesMap = $state<Record<string, string>>({});
  let submitting = $state(false);
  let submitError = $state('');

  const lineup = $derived.by<Array<{ name: string; role: string; time: string }>>(() => {
    try {
      const p = JSON.parse(event?.lineup_json || '[]');
      return Array.isArray(p) ? p : [];
    } catch {
      return [];
    }
  });

  const gates = $derived.by<string[]>(() => {
    try {
      const p = JSON.parse(event?.gates_json || '[]');
      return Array.isArray(p) ? p : [];
    } catch {
      return [];
    }
  });

  const venueLayout = $derived(
    parseVenueLayout(event?.seat_map_json, Boolean(event?.has_seat_map))
  );

  const hasInteractiveMap = $derived(
    Boolean(event && (event.has_seat_map || (venueLayout.layout_type !== 'list' && venueLayout.sections.length > 0)))
  );

  const seatedTierCodes = $derived.by(() => {
    const codes = new Set<string>();
    if (!event?.has_seat_map) return codes;
    for (const sec of venueLayout.sections) {
      if (sec.mode !== 'zone' && (sec.rows?.length || 0) > 0 && sec.tier_code) {
        codes.add(sec.tier_code.toUpperCase());
      }
    }
    return codes;
  });

  const mappedTierCodes = $derived(
    new Set(venueLayout.sections.map((s) => (s.tier_code || '').toUpperCase()).filter(Boolean))
  );

  const listFallbackTiers = $derived.by(() => {
    const tiers = event?.tiers || [];
    if (!hasInteractiveMap) return tiers;
    return tiers.filter(
      (t) => !seatedTierCodes.has(t.code.toUpperCase()) && !mappedTierCodes.has(t.code.toUpperCase())
    );
  });

  const cartItems = $derived.by(() => {
    if (!event) return [];
    const tiers = event.tiers || [];
    const items: Array<{ tier: TicketTier; quantity: number; seats: string[] }> = [];
    const byTier = new Map<number, { tier: TicketTier; seats: string[] }>();

    for (const s of selectedSeats) {
      const entry = byTier.get(s.tier.id);
      if (entry) {
        entry.seats.push(s.seat);
      } else {
        byTier.set(s.tier.id, { tier: s.tier, seats: [s.seat] });
      }
    }
    for (const entry of byTier.values()) {
      items.push({
        tier: entry.tier,
        quantity: entry.seats.length,
        seats: entry.seats,
      });
    }
    for (const t of tiers) {
      if (byTier.has(t.id)) continue;
      const qty = qtyMap[t.id] || 0;
      if (qty > 0) {
        items.push({ tier: t, quantity: qty, seats: [] });
      }
    }
    return items;
  });

  const totalQty = $derived(cartItems.reduce((acc, it) => acc + it.quantity, 0));
  const subtotal = $derived(cartItems.reduce((acc, it) => acc + it.tier.price * it.quantity, 0));
  const afterDiscount = $derived(Math.max(0, subtotal - discountAmount));
  const feePct = $derived(profile?.service_fee_percent ?? 3);
  const serviceFee = $derived(afterDiscount > 0 ? Math.floor((afterDiscount * feePct) / 100) : 0);
  const grandTotal = $derived(afterDiscount + serviceFee);

  const ticketSlots = $derived.by(() => {
    const slots: Array<{ key: string; label: string }> = [];
    if (!event) return slots;
    for (const it of cartItems) {
      if (it.seats.length > 0) {
        for (const s of it.seats) {
          slots.push({ key: `seat-${s}`, label: `${it.tier.name} · Kursi ${s}` });
        }
      } else {
        for (let i = 0; i < it.quantity; i++) {
          slots.push({ key: `tier-${it.tier.id}-${i}`, label: `${it.tier.name} #${i + 1}` });
        }
      }
    }
    return slots;
  });

  const remainingCheckoutSeconds = $derived(
    queueExpiresAt > 0 ? Math.max(0, Math.floor((queueExpiresAt - nowMs) / 1000)) : 0
  );

  function formatCountdown(sec: number): string {
    const mins = Math.floor(sec / 60);
    const rem = sec % 60;
    return `${String(mins).padStart(2, '0')}:${String(rem).padStart(2, '0')}`;
  }

  function tokStorageKey(s: string): string {
    return `sorak_q_tok_${s}`;
  }

  function clearQueueTimers() {
    if (pollTimer !== undefined) {
      clearInterval(pollTimer);
      pollTimer = undefined;
    }
    if (heartbeatTimer !== undefined) {
      clearInterval(heartbeatTimer);
      heartbeatTimer = undefined;
    }
  }

  function applyQueueStatus(q: QueueStatus) {
    queueStatus = q;
    if (typeof sessionStorage !== 'undefined' && q.token) {
      sessionStorage.setItem(tokStorageKey(slug), q.token);
    }
    clearQueueTimers();
    if (q.status === 'admitted') {
      queueExpiresAt = Date.now() + (q.expires_in_seconds || 600) * 1000;
      heartbeatTimer = window.setInterval(() => {
        void pollQueue();
      }, 15000);
    } else if (q.status === 'waiting') {
      queueExpiresAt = 0;
      pollTimer = window.setInterval(() => {
        void pollQueue();
      }, 1000);
    } else {
      queueExpiresAt = 0;
      if (typeof sessionStorage !== 'undefined') {
        sessionStorage.removeItem(tokStorageKey(slug));
      }
      void joinQueue(isDemo, '');
    }
  }

  async function joinQueue(simulate: boolean, existingToken = '') {
    try {
      if (simulate) simLoading = true;
      const res = await api.post<{ queue: QueueStatus; demo: boolean }>(
        `/api/public/events/${encodeURIComponent(slug)}/queue/join`,
        {
          token: existingToken,
          simulate,
          waiters: simulate ? 10 : 0,
        }
      );
      if (res.demo) serverDemo = true;
      applyQueueStatus(res.queue);
    } catch {
      // Fall back quietly if queue endpoint unavailable
    } finally {
      simLoading = false;
    }
  }

  async function pollQueue() {
    if (!queueStatus?.token) return;
    try {
      const res = await api.get<{ queue: QueueStatus }>(
        `/api/public/events/${encodeURIComponent(slug)}/queue/status?token=${encodeURIComponent(queueStatus.token)}`
      );
      applyQueueStatus(res.queue);
    } catch {
      // Ignore transient polling errors and retry next tick
    }
  }

  async function handleFastTrack() {
    fastTracking = true;
    try {
      const res = await api.post<{ queue: QueueStatus }>(
        `/api/public/events/${encodeURIComponent(slug)}/queue/fast-track`,
        { token: queueStatus?.token || '' }
      );
      applyQueueStatus(res.queue);
    } catch {
      // Ignore
    } finally {
      fastTracking = false;
    }
  }

  async function handleLeaveToHome() {
    clearQueueTimers();
    const tok = queueStatus?.token || '';
    if (tok) {
      if (typeof sessionStorage !== 'undefined') {
        sessionStorage.removeItem(tokStorageKey(slug));
      }
      void api.post(`/api/public/events/${encodeURIComponent(slug)}/queue/leave`, { token: tok }).catch(() => {});
    }
    navigate('/');
  }

  onMount(async () => {
    loading = true;
    tickTimer = window.setInterval(() => {
      nowMs = Date.now();
    }, 1000);
    try {
      const res = await api.get<{ event: EventItem; demo?: boolean }>(
        `/api/public/events/${encodeURIComponent(slug)}`
      );
      event = res.event;
      const useDemo = Boolean(res.demo ?? demo);
      serverDemo = useDemo;

      const savedToken =
        typeof sessionStorage !== 'undefined' ? sessionStorage.getItem(tokStorageKey(slug)) || '' : '';
      let resumed = false;
      if (savedToken) {
        try {
          const stRes = await api.get<{ queue: QueueStatus; demo?: boolean }>(
            `/api/public/events/${encodeURIComponent(slug)}/queue/status?token=${encodeURIComponent(savedToken)}`
          );
          if (stRes.queue && stRes.queue.status !== 'expired') {
            applyQueueStatus(stRes.queue);
            resumed = true;
          } else if (typeof sessionStorage !== 'undefined') {
            sessionStorage.removeItem(tokStorageKey(slug));
          }
        } catch {
          if (typeof sessionStorage !== 'undefined') {
            sessionStorage.removeItem(tokStorageKey(slug));
          }
        }
      }

      if (!resumed) {
        await joinQueue(useDemo, '');
      }
    } catch (e: any) {
      errorMsg = e?.message || 'Event tidak ditemukan.';
    } finally {
      loading = false;
    }
  });

  onDestroy(() => {
    clearQueueTimers();
    if (tickTimer !== undefined) {
      clearInterval(tickTimer);
      tickTimer = undefined;
    }
  });

  function clearPromo() {
    appliedPromo = null;
    discountAmount = 0;
    promoMessage = '';
    promoError = '';
  }

  function changeQty(tier: TicketTier, delta: number) {
    const cur = qtyMap[tier.id] || 0;
    const maxAllowed = Math.min(tier.remaining, tier.max_per_order || 10);
    const next = Math.max(0, Math.min(maxAllowed, cur + delta));
    qtyMap = { ...qtyMap, [tier.id]: next };
    if (appliedPromo) clearPromo();
  }

  function toggleSeat(seatCode: string, tier: TicketTier) {
    const exists = selectedSeats.some((x) => x.seat === seatCode);
    if (exists) {
      selectedSeats = selectedSeats.filter((x) => x.seat !== seatCode);
      if (appliedPromo) clearPromo();
      return;
    }
    const sameTierCount = selectedSeats.filter((x) => x.tier.id === tier.id).length;
    const maxAllowed = Math.min(tier.remaining, tier.max_per_order || 6);
    if (sameTierCount >= maxAllowed) {
      submitError = `Maksimal ${maxAllowed} kursi untuk kategori ${tier.name}.`;
      return;
    }
    submitError = '';
    selectedSeats = [...selectedSeats, { seat: seatCode, tier }];
    if (appliedPromo) clearPromo();
  }

  async function applyPromo() {
    if (!event || !promoInput.trim()) return;
    if (subtotal <= 0) {
      promoError = 'Pilih tiket berbayar terlebih dahulu.';
      return;
    }
    checkingPromo = true;
    promoError = '';
    promoMessage = '';
    try {
      const res = await api.post<{ promo: PromoCode; discount_amount: number; message: string }>(
        '/api/public/promo/check',
        { code: promoInput.trim(), event_id: event.id, subtotal }
      );
      appliedPromo = res.promo;
      discountAmount = res.discount_amount;
      promoMessage = res.message;
    } catch (e: any) {
      appliedPromo = null;
      discountAmount = 0;
      promoError = e instanceof ApiError ? e.message : 'Kode promo tidak berlaku.';
    } finally {
      checkingPromo = false;
    }
  }

  async function handleCheckout(e: Event) {
    e.preventDefault();
    if (!event || cartItems.length === 0) return;
    submitting = true;
    submitError = '';
    try {
      const res = await api.post<{ order: { order_code: string } }>('/api/public/orders', {
        event_id: event.id,
        queue_token: queueStatus?.token || '',
        promo_code: appliedPromo?.code || '',
        buyer_name: buyerName.trim(),
        buyer_email: buyerEmail.trim(),
        buyer_phone: buyerPhone.trim(),
        buyer_city: buyerCity.trim(),
        payment_method: paymentMethod,
        notes: notes.trim(),
        items: cartItems.map((it) => {
          const itemPayload: Record<string, any> = {
            tier_id: it.tier.id,
            quantity: it.quantity,
            seats: it.seats,
          };
          if (customizeHolders) {
            itemPayload.holder_names =
              it.seats.length > 0
                ? it.seats.map((s) => (holderNamesMap[`seat-${s}`] || buyerName).trim())
                : Array.from({ length: it.quantity }, (_, idx) =>
                    (holderNamesMap[`tier-${it.tier.id}-${idx}`] || buyerName).trim()
                  );
          }
          return itemPayload;
        }),
      });
      if (typeof sessionStorage !== 'undefined') {
        sessionStorage.removeItem(tokStorageKey(slug));
      }
      clearQueueTimers();
      navigate(`/cek-tiket?code=${encodeURIComponent(res.order.order_code)}`);
    } catch (err: any) {
      submitError = err instanceof ApiError ? err.message : 'Gagal membuat pesanan.';
      if (err instanceof ApiError && err.status === 429) {
        void joinQueue(false, queueStatus?.token || '');
      }
    } finally {
      submitting = false;
    }
  }
</script>

{#if loading}
  <div class="max-w-7xl mx-auto px-4 sm:px-6 py-16">
    <div class="h-72 rounded-3xl bg-[#EFEBE2] animate-pulse"></div>
  </div>
{:else if errorMsg || !event}
  <div class="max-w-3xl mx-auto px-4 sm:px-6 py-16 text-center space-y-4">
    <h1 class="text-2xl font-bold">{errorMsg || 'Event tidak ditemukan'}</h1>
    <button
      type="button"
      onclick={() => navigate('/')}
      class="px-5 py-2.5 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-bold cursor-pointer"
    >
      Kembali ke Daftar Event
    </button>
  </div>
{:else if queueStatus && queueStatus.status === 'waiting'}
  <WaitingRoomView
    {event}
    status={queueStatus}
    demo={isDemo}
    {fastTracking}
    onFastTrack={handleFastTrack}
    onBack={handleLeaveToHome}
  />
{:else}
  <!-- Admitted Queue Checkout Guard Strip -->
  {#if queueStatus && queueStatus.status === 'admitted'}
    <div class="bg-[#0F1115] border-b border-white/10 text-white">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 py-2 flex items-center justify-between gap-2 text-xs">
        <div class="inline-flex items-center gap-2 font-mono">
          <ShieldCheck class="w-3.5 h-3.5 text-[#C8F65E] shrink-0" />
          <span class="text-white/80">Sisa waktu checkout</span>
          <span class="font-bold text-[#C8F65E] tabular-nums">{formatCountdown(remainingCheckoutSeconds)}</span>
        </div>
        {#if isDemo}
          <button
            type="button"
            disabled={simLoading}
            onclick={() => joinQueue(true, '')}
            class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-white/10 hover:bg-[#FF4D2D] text-white/90 hover:text-white font-medium text-[11px] transition-colors disabled:opacity-50 cursor-pointer"
          >
            <Flame class="w-3 h-3" />
            <span>{simLoading ? 'Memuat...' : 'Simulasi Antrian'}</span>
          </button>
        {/if}
      </div>
    </div>
  {/if}

  <!-- Event Hero Banner -->
  <section class="relative bg-[#0F1115] text-white overflow-hidden">
    <img
      src={event.cover_image_url}
      alt={event.title}
      class="absolute inset-0 w-full h-full object-cover opacity-40"
    />
    <div class="absolute inset-0 bg-gradient-to-t from-[#0F1115] via-[#0F1115]/75 to-[#0F1115]/40"></div>

    <div class="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 py-10 sm:py-14 space-y-5">
      <button
        type="button"
        onclick={handleLeaveToHome}
        class="inline-flex items-center gap-1.5 text-xs font-mono uppercase tracking-wider text-white/75 hover:text-[#C8F65E] cursor-pointer"
      >
        <ArrowLeft class="w-3.5 h-3.5" />
        <span>Semua Event</span>
      </button>

      <div class="flex flex-wrap items-center gap-2">
        <span class="px-3 py-1 rounded-full bg-[#C8F65E] text-[#0F1115] font-mono text-[11px] font-bold uppercase">
          {categoryLabel(event.category)}
        </span>
        <span class="px-3 py-1 rounded-full bg-white/15 font-mono text-[11px] font-semibold">
          {event.organizer_name}
        </span>
      </div>

      <h1 class="text-3xl sm:text-5xl font-extrabold tracking-tight max-w-4xl leading-tight">
        {event.title}
      </h1>
      <p class="text-sm sm:text-base text-white/80 max-w-2xl leading-relaxed">
        {event.tagline}
      </p>

      <div class="grid sm:grid-cols-3 gap-3 max-w-3xl pt-2">
        <div class="rounded-2xl bg-white/[0.07] border border-white/12 p-3.5 flex items-start gap-2.5">
          <Calendar class="w-4 h-4 text-[#FF4D2D] shrink-0 mt-0.5" />
          <div class="text-xs">
            <div class="text-white/55 font-mono uppercase">Waktu Event</div>
            <div class="font-bold text-white mt-0.5">{formatDateTimeID(event.start_at)}</div>
          </div>
        </div>
        <div class="rounded-2xl bg-white/[0.07] border border-white/12 p-3.5 flex items-start gap-2.5">
          <MapPin class="w-4 h-4 text-[#C8F65E] shrink-0 mt-0.5" />
          <div class="text-xs">
            <div class="text-white/55 font-mono uppercase">Lokasi Venue</div>
            <div class="font-bold text-white mt-0.5">{event.venue_name}, {event.venue_city}</div>
          </div>
        </div>
        <div class="rounded-2xl bg-white/[0.07] border border-white/12 p-3.5 flex items-start gap-2.5">
          <DoorOpen class="w-4 h-4 text-[#FF4D2D] shrink-0 mt-0.5" />
          <div class="text-xs">
            <div class="text-white/55 font-mono uppercase">Akses Gate QR</div>
            <div class="font-bold text-white mt-0.5">{gates.length || 2} Gate Terintegrasi</div>
          </div>
        </div>
      </div>
    </div>
  </section>

  <!-- Main Content + Checkout Panel -->
  <section class="max-w-7xl mx-auto px-4 sm:px-6 py-10 grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
    <!-- Left Column: Description, Lineup, Interactive Tiers/Seats -->
    <div class="lg:col-span-7 min-w-0 space-y-8">
      <!-- Interactive Venue Map (Tribun / Kotak / Teater / Konferensi) -->
      {#if hasInteractiveMap}
        <VenueSeatMap
          seatMapJson={event.seat_map_json}
          hasSeatMap={event.has_seat_map}
          tiers={event.tiers || []}
          occupiedSeats={event.occupied_seats || []}
          selectedSeats={selectedSeats.map((s) => s.seat)}
          {qtyMap}
          onToggleSeat={toggleSeat}
          onChangeQty={changeQty}
        />
      {/if}

      <!-- Fallback / Non-Map Tier Cards -->
      {#if listFallbackTiers.length > 0}
        <div class="rounded-3xl bg-white border border-[#DFD8CA] p-5 sm:p-6 space-y-4">
          <div class="flex items-center justify-between gap-2 border-b border-[#EFECE4] pb-3">
            <div>
              <div class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D2D] font-bold">
                Kategori Tiket
              </div>
              <h2 class="text-xl font-extrabold text-[#0F1115]">Pilih Jumlah Tiket</h2>
            </div>
            <Ticket class="w-5 h-5 text-[#0F1115]/40" />
          </div>

          <div class="space-y-3">
            {#each listFallbackTiers as tier}
              {@const count = qtyMap[tier.id] || 0}
              {@const soldOut = tier.remaining <= 0}
              <div
                class="rounded-2xl border p-4 transition-all flex flex-col sm:flex-row sm:items-center justify-between gap-4 {count > 0
                  ? 'border-[#FF4D2D] bg-[#FFF8F6]'
                  : 'border-[#E6E1D6] bg-[#FAF8F4]/50'}"
              >
                <div class="space-y-1.5">
                  <div class="flex flex-wrap items-center gap-2">
                    <span
                      class="w-2.5 h-2.5 rounded-full"
                      style={`background-color:${tier.badge_color || '#FF4D2D'}`}
                    ></span>
                    <span class="font-bold text-base text-[#0F1115]">{tier.name}</span>
                    <span class="font-mono text-[10px] px-2 py-0.5 rounded-full bg-white border border-[#E6E1D6] text-[#0F1115]/70">
                      {tier.code}
                    </span>
                    {#if soldOut}
                      <span class="font-mono text-[10px] px-2 py-0.5 rounded-full bg-rose-100 text-rose-700 font-bold">
                        HABIS
                      </span>
                    {:else}
                      <span class="font-mono text-[10px] text-[#0F1115]/55">
                        Sisa {tier.remaining}
                      </span>
                    {/if}
                  </div>
                  {#if tier.perks}
                    <p class="text-xs text-[#0F1115]/65 leading-relaxed">{tier.perks}</p>
                  {/if}
                  <div class="font-mono text-base font-extrabold text-[#FF4D2D]">
                    {formatIDR(tier.price)}
                  </div>
                </div>

                <div class="flex items-center gap-2 shrink-0 self-end sm:self-center">
                  <button
                    type="button"
                    disabled={count === 0}
                    onclick={() => changeQty(tier, -1)}
                    class="w-9 h-9 rounded-full border border-[#DFD8CA] bg-white hover:border-[#0F1115] disabled:opacity-40 flex items-center justify-center cursor-pointer"
                    aria-label="Kurangi"
                  >
                    <Minus class="w-4 h-4" />
                  </button>
                  <span class="w-8 text-center font-mono font-bold text-sm">{count}</span>
                  <button
                    type="button"
                    disabled={soldOut || count >= Math.min(tier.remaining, tier.max_per_order || 10)}
                    onclick={() => changeQty(tier, 1)}
                    class="w-9 h-9 rounded-full bg-[#0F1115] hover:bg-[#FF4D2D] text-white disabled:opacity-35 flex items-center justify-center cursor-pointer transition-colors"
                    aria-label="Tambah"
                  >
                    <Plus class="w-4 h-4" />
                  </button>
                </div>
              </div>
            {/each}
          </div>
        </div>
      {/if}

      <!-- About & Lineup -->
      <div class="rounded-3xl bg-white border border-[#DFD8CA] p-5 sm:p-6 space-y-5">
        <div class="space-y-2">
          <div class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D2D] font-bold">Deskripsi Event</div>
          <p class="text-sm text-[#0F1115]/75 leading-relaxed">{event.description}</p>
        </div>

        {#if lineup.length > 0}
          <div class="space-y-3 pt-4 border-t border-[#EFECE4]">
            <div class="flex items-center gap-2 font-mono text-[11px] uppercase tracking-[0.14em] text-[#0F1115]/65 font-bold">
              <Sparkles class="w-3.5 h-3.5 text-[#FF4D2D]" />
              <span>Lineup & Rundown</span>
            </div>
            <div class="grid sm:grid-cols-2 gap-3">
              {#each lineup as item}
                <div class="rounded-2xl bg-[#FAF8F4] border border-[#E6E1D6] p-3.5 flex items-center justify-between gap-2">
                  <div>
                    <div class="font-bold text-sm text-[#0F1115]">{item.name}</div>
                    <div class="text-xs text-[#0F1115]/60">{item.role}</div>
                  </div>
                  <span class="inline-flex items-center gap-1 font-mono text-[11px] font-bold px-2.5 py-1 rounded-full bg-[#0F1115] text-[#C8F65E] shrink-0">
                    <Clock class="w-3 h-3" />
                    {item.time}
                  </span>
                </div>
              {/each}
            </div>
          </div>
        {/if}

        <div class="space-y-2 pt-4 border-t border-[#EFECE4]">
          <div class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#0F1115]/65 font-bold">Gate & Lokasi</div>
          <div class="text-sm font-bold text-[#0F1115]">{event.venue_name}</div>
          <div class="text-xs text-[#0F1115]/65">{event.venue_address}, {event.venue_city}</div>
          <div class="flex flex-wrap gap-1.5 pt-1">
            {#each gates as g}
              <span class="px-2.5 py-1 rounded-full bg-[#FAF8F4] border border-[#DFD8CA] text-xs font-medium">{g}</span>
            {/each}
          </div>
        </div>
      </div>
    </div>

    <!-- Right Column: Sticky Order Summary & Buyer Form -->
    <div id="checkout-panel" class="lg:col-span-5 min-w-0 lg:sticky lg:top-20 scroll-mt-20">
      <form
        onsubmit={handleCheckout}
        class="rounded-3xl bg-white border-2 border-[#0F1115] p-5 sm:p-6 shadow-xl space-y-5"
      >
        <div class="flex items-center justify-between border-b border-[#EFECE4] pb-3">
          <div>
            <div class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D2D] font-bold">
              Checkout Tiket
            </div>
            <h2 class="text-lg font-extrabold text-[#0F1115]">Ringkasan Pesanan ({totalQty})</h2>
          </div>
          <Users class="w-5 h-5 text-[#0F1115]/40" />
        </div>

        {#if cartItems.length === 0}
          <div class="rounded-2xl bg-[#FAF8F4] border border-dashed border-[#DFD8CA] p-5 text-center text-xs text-[#0F1115]/60">
            {event.has_seat_map
              ? 'Klik nomor kursi pada denah arena di sebelah kiri untuk menambahkan ke pesanan.'
              : 'Pilih minimal 1 kategori tiket di sebelah kiri untuk melanjutkan.'}
          </div>
        {:else}
          <div class="space-y-2.5">
            {#each cartItems as item}
              <div class="flex items-start justify-between gap-2 text-sm">
                <div>
                  <div class="font-bold text-[#0F1115]">
                    {item.quantity}x {item.tier.name}
                  </div>
                  {#if item.seats.length > 0}
                    <div class="font-mono text-[11px] text-[#FF4D2D]">
                      Kursi: {item.seats.join(', ')}
                    </div>
                  {/if}
                </div>
                <div class="font-mono font-bold text-[#0F1115]">
                  {formatIDR(item.tier.price * item.quantity)}
                </div>
              </div>
            {/each}
          </div>

          <!-- Promo Code Input -->
          <div class="pt-3 border-t border-[#EFECE4] space-y-2">
            <div class="flex gap-2">
              <div class="relative flex-1">
                <Tag class="w-3.5 h-3.5 text-[#0F1115]/45 absolute left-3 top-1/2 -translate-y-1/2" />
                <input
                  type="text"
                  bind:value={promoInput}
                  placeholder="Kode Promo (coba: SORAK20)"
                  class="w-full pl-8 pr-3 py-2 rounded-xl border border-[#DFD8CA] text-xs font-mono uppercase focus:outline-none focus:border-[#0F1115]"
                />
              </div>
              {#if appliedPromo}
                <button
                  type="button"
                  onclick={() => {
                    promoInput = '';
                    clearPromo();
                  }}
                  class="px-3.5 py-2 rounded-xl border border-rose-300 text-rose-600 text-xs font-bold cursor-pointer"
                >
                  Hapus
                </button>
              {:else}
                <button
                  type="button"
                  disabled={checkingPromo || !promoInput.trim()}
                  onclick={applyPromo}
                  class="px-4 py-2 rounded-xl bg-[#0F1115] text-[#C8F65E] text-xs font-bold disabled:opacity-40 cursor-pointer"
                >
                  {checkingPromo ? '...' : 'Pakai'}
                </button>
              {/if}
            </div>
            {#if promoMessage}
              <div class="flex items-center gap-1.5 text-xs text-emerald-700 font-semibold">
                <CheckCircle2 class="w-3.5 h-3.5" />
                <span>{promoMessage}</span>
              </div>
            {/if}
            {#if promoError}
              <div class="text-xs text-rose-600 font-medium">{promoError}</div>
            {/if}
          </div>

          <!-- Calculation Totals -->
          <div class="rounded-2xl bg-[#FAF8F4] p-3.5 space-y-1.5 text-xs">
            <div class="flex justify-between">
              <span class="text-[#0F1115]/65">Subtotal Tiket</span>
              <span class="font-mono font-semibold">{formatIDRStrict(subtotal)}</span>
            </div>
            {#if discountAmount > 0}
              <div class="flex justify-between text-emerald-700 font-semibold">
                <span>Diskon Promo ({appliedPromo?.code})</span>
                <span class="font-mono">-{formatIDRStrict(discountAmount)}</span>
              </div>
            {/if}
            <div class="flex justify-between">
              <span class="text-[#0F1115]/65">Biaya Platform ({afterDiscount > 0 ? feePct : 0}%)</span>
              <span class="font-mono font-semibold">{formatIDRStrict(serviceFee)}</span>
            </div>
            <div class="flex justify-between items-center pt-2 border-t border-[#E6E1D6] text-sm font-extrabold">
              <span>Total Pembayaran</span>
              <span class="font-mono text-base text-[#FF4D2D]">
                {grandTotal === 0 ? 'GRATIS' : formatIDRStrict(grandTotal)}
              </span>
            </div>
          </div>
        {/if}

        <!-- Buyer Details -->
        <div class="space-y-3 pt-2 border-t border-[#EFECE4]">
          <div class="font-mono text-[11px] uppercase tracking-[0.12em] text-[#0F1115]/60 font-bold">
            Data Pemesan & E-Ticket
          </div>
          <input
            type="text"
            required
            bind:value={buyerName}
            placeholder="Nama Lengkap sesuai KTP / Identitas *"
            class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] text-sm focus:outline-none focus:border-[#0F1115]"
          />
          <div class="grid sm:grid-cols-2 gap-2.5">
            <input
              type="email"
              required
              bind:value={buyerEmail}
              placeholder="Email E-Ticket *"
              class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] text-sm focus:outline-none focus:border-[#0F1115]"
            />
            <input
              type="tel"
              required
              bind:value={buyerPhone}
              placeholder="No. WhatsApp *"
              class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] text-sm focus:outline-none focus:border-[#0F1115]"
            />
          </div>
          <div class="grid sm:grid-cols-2 gap-2.5">
            <input
              type="text"
              bind:value={buyerCity}
              placeholder="Kota Domisili"
              class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] text-sm focus:outline-none focus:border-[#0F1115]"
            />
            <select
              bind:value={paymentMethod}
              class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] bg-white text-sm focus:outline-none focus:border-[#0F1115]"
            >
              <option value="transfer_bank">Transfer Bank</option>
              <option value="qris">QRIS Statis</option>
            </select>
          </div>
          <input
            type="text"
            bind:value={notes}
            placeholder="Catatan tambahan (opsional)"
            class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] text-sm focus:outline-none focus:border-[#0F1115]"
          />

          {#if totalQty > 1}
            <div class="rounded-2xl bg-[#FAF8F4] border border-[#E6E1D6] p-3 space-y-2.5">
              <label class="flex items-center gap-2 text-xs font-bold text-[#0F1115] cursor-pointer">
                <input type="checkbox" bind:checked={customizeHolders} />
                <span>Isi nama pemegang berbeda per tiket ({totalQty} pass)</span>
              </label>
              {#if customizeHolders}
                <div class="space-y-2 pt-1">
                  {#each ticketSlots as slot}
                    <input
                      type="text"
                      value={holderNamesMap[slot.key] || ''}
                      oninput={(ev) => {
                        holderNamesMap = { ...holderNamesMap, [slot.key]: ev.currentTarget.value };
                      }}
                      placeholder={`Nama untuk ${slot.label} (kosong = sama dgn pemesan)`}
                      class="w-full px-3 py-2 rounded-xl bg-white border border-[#DFD8CA] text-xs"
                    />
                  {/each}
                </div>
              {/if}
            </div>
          {/if}
        </div>

        {#if submitError}
          <div class="rounded-xl bg-rose-50 border border-rose-200 px-3.5 py-2.5 text-xs text-rose-700 flex items-center gap-2">
            <AlertCircle class="w-4 h-4 shrink-0" />
            <span>{submitError}</span>
          </div>
        {/if}

        <button
          type="submit"
          disabled={cartItems.length === 0 || submitting}
          class="w-full py-3.5 rounded-full bg-[#FF4D2D] hover:bg-[#E53E20] disabled:bg-slate-300 text-white font-bold text-sm shadow-lg transition-all cursor-pointer disabled:cursor-not-allowed"
        >
          {#if submitting}
            Memproses Pesanan...
          {:else if grandTotal === 0 && totalQty > 0}
            Terbitkan Free Pass Sekarang
          {:else}
            Buat Pesanan & Bayar ({totalQty} Tiket)
          {/if}
        </button>

        <p class="text-[11px] text-center text-[#0F1115]/55">
          {grandTotal === 0 && totalQty > 0
            ? 'Tiket gratis otomatis aktif dengan QR Gate Pass siap scan.'
            : 'QR E-Ticket aktif setelah unggah bukti pembayaran & dikonfirmasi admin.'}
        </p>
      </form>
    </div>
  </section>

  <!-- Native Mobile Sticky Checkout Action Pill (floats cleanly above bottom tab bar when tickets chosen) -->
  {#if totalQty > 0}
    <div class="lg:hidden fixed bottom-[72px] inset-x-3 z-30">
      <div class="rounded-2xl bg-[#0F1115] text-white px-4 py-3 shadow-2xl border border-white/15 flex items-center justify-between gap-3">
        <div class="min-w-0">
          <div class="font-mono text-[10px] uppercase text-[#C8F65E] font-bold">{totalQty} Tiket Dipilih</div>
          <div class="font-mono font-bold text-sm truncate">
            {grandTotal === 0 ? 'GRATIS' : formatIDRStrict(grandTotal)}
          </div>
        </div>
        <button
          type="button"
          onclick={() => document.getElementById('checkout-panel')?.scrollIntoView({ behavior: 'smooth' })}
          class="px-4 py-2 rounded-full bg-[#FF4D2D] text-white text-xs font-bold shrink-0 active:scale-95"
        >
          Checkout ↓
        </button>
      </div>
    </div>
  {/if}
{/if}
