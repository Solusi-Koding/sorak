<script lang="ts">
  import { Check, Lock, Minus, Plus, Sparkles, Compass } from '@lucide/svelte';
  import type { TicketTier } from '../lib/api';
  import { formatIDR } from '../lib/format';
  import { parseVenueLayout, type SeatSection } from '../lib/venuePresets';

  let {
    seatMapJson,
    hasSeatMap = false,
    tiers = [],
    occupiedSeats = [],
    selectedSeats = [],
    qtyMap = {},
    onToggleSeat,
    onChangeQty,
  }: {
    seatMapJson: string;
    hasSeatMap?: boolean;
    tiers?: TicketTier[];
    occupiedSeats?: string[];
    selectedSeats?: string[];
    qtyMap?: Record<number, number>;
    onToggleSeat?: (seatCode: string, tier: TicketTier) => void;
    onChangeQty?: (tier: TicketTier, delta: number) => void;
  } = $props();

  const layout = $derived(parseVenueLayout(seatMapJson, hasSeatMap));
  const occupiedSet = $derived(new Set(occupiedSeats.map((s) => s.toUpperCase())));
  const selectedSet = $derived(new Set(selectedSeats.map((s) => s.toUpperCase())));

  const tierByCode = $derived.by(() => {
    const m: Record<string, TicketTier> = {};
    for (const t of tiers) {
      m[t.code.toUpperCase()] = t;
    }
    return m;
  });

  const frontSections = $derived(
    layout.sections.filter((s) => s.zone_shape === 'stage_front')
  );
  const leftWings = $derived(
    layout.sections.filter((s) => s.zone_shape === 'tribune_left')
  );
  const rightWings = $derived(
    layout.sections.filter((s) => s.zone_shape === 'tribune_right')
  );
  const centerSections = $derived(
    layout.sections.filter(
      (s) => !s.zone_shape || s.zone_shape === 'grid' || s.zone_shape === 'box'
    )
  );
  const arcSections = $derived(
    layout.sections.filter((s) => s.zone_shape === 'tribune_arc')
  );

  const hasSeatedSections = $derived(
    layout.sections.some((s) => s.mode !== 'zone' && (s.rows?.length || 0) > 0)
  );

  function getTier(sec: SeatSection): TicketTier | undefined {
    return tierByCode[(sec.tier_code || '').toUpperCase()];
  }

  function isZoneSection(sec: SeatSection): boolean {
    return sec.mode === 'zone' || !sec.rows || sec.rows.length === 0;
  }

  function layoutSubtitle(type: string): string {
    switch (type) {
      case 'festival_blocks':
        return 'Klik area kotak festival & atur jumlah tiket';
      case 'theater_arc':
        return 'Pilih baris kursi pada denah teater melengkung';
      case 'conference_hall':
        return 'Pilih zona auditorium atau pavilion peserta';
      default:
        return hasSeatedSections
          ? 'Klik kursi atau blok tribun sesuai zona arena'
          : 'Pilih zona tiket langsung pada denah venue';
    }
  }
</script>

{#snippet sectionHeader(sec: SeatSection, tier: TicketTier | undefined, compact: boolean)}
  <div class="flex flex-wrap items-center justify-between gap-2 {compact ? 'mb-2' : 'mb-3'}">
    <div class="flex items-center gap-2 min-w-0">
      <span
        class="w-2.5 h-2.5 rounded-full shrink-0"
        style={`background-color:${tier?.badge_color || '#FF4D2D'}`}
      ></span>
      <span class="font-extrabold text-[#0F1115] leading-tight {compact ? 'text-[11px]' : 'text-xs sm:text-sm'}">
        {sec.label || tier?.name}
      </span>
    </div>
    {#if tier}
      <span class="font-mono text-[11px] sm:text-xs font-bold text-[#0F1115] shrink-0">
        {tier.price === 0 ? 'Gratis' : formatIDR(tier.price)}
      </span>
    {/if}
  </div>
{/snippet}

{#snippet seatRowsView(sec: SeatSection, tier: TicketTier | undefined, compact: boolean)}
  <div class="space-y-1.5 overflow-x-auto pb-1">
    {#each sec.rows || [] as row}
      <div class="flex flex-wrap items-center justify-center gap-1 mx-auto">
        {#each row as rawCell}
          {@const code = (rawCell || '').trim().toUpperCase()}
          {#if code === ''}
            <div class="{compact ? 'w-1.5 sm:w-2.5' : 'w-2.5 sm:w-4'} shrink-0"></div>
          {:else}
            {@const isOcc = occupiedSet.has(code)}
            {@const isSel = selectedSet.has(code)}
            <button
              type="button"
              disabled={isOcc || !tier || !onToggleSeat}
              onclick={() => tier && onToggleSeat?.(code, tier)}
              title={isOcc ? `Kursi ${code} sudah terisi` : `Pilih kursi ${code} (${tier?.name || sec.tier_code})`}
              class="{compact
                ? 'h-7 min-w-[32px] px-1 text-[9.5px]'
                : 'h-7 sm:h-8 min-w-[36px] sm:min-w-[44px] px-1 sm:px-1.5 text-[10px] sm:text-[11px]'} rounded-lg font-mono font-bold transition-all flex items-center justify-center gap-0.5 border {isOcc
                ? 'bg-slate-200 border-slate-300 text-slate-400 cursor-not-allowed'
                : isSel
                  ? 'bg-[#FF4D2D] border-[#FF4D2D] text-white shadow-sm scale-[1.03] cursor-pointer'
                  : 'bg-white border-[#0F1115]/25 text-[#0F1115] hover:border-[#FF4D2D] hover:bg-[#FFF3F0] cursor-pointer'}"
            >
              {#if isOcc}
                <Lock class="w-2.5 h-2.5 opacity-60 shrink-0" />
              {:else if isSel}
                <Check class="w-2.5 h-2.5 shrink-0" />
              {/if}
              <span>{code}</span>
            </button>
          {/if}
        {/each}
      </div>
    {/each}
  </div>
{/snippet}

{#snippet zoneBlockView(sec: SeatSection, tier: TicketTier | undefined, tall: boolean)}
  {@const qty = tier ? qtyMap[tier.id] || 0 : 0}
  {@const soldOut = !tier || tier.remaining <= 0}
  {@const maxAllowed = tier ? Math.min(tier.remaining, tier.max_per_order || 10) : 0}
  <div
    class="h-full rounded-2xl border-2 p-4 transition-all flex flex-col justify-between gap-3 {tall ? 'min-h-[155px]' : 'min-h-[108px]'} {qty > 0
      ? 'border-[#FF4D2D] bg-[#FFF5F2] shadow-sm'
      : 'border-[#E6E1D6] bg-white hover:border-[#0F1115]/40'}"
    style={`border-top: 4px solid ${tier?.badge_color || '#0F1115'}`}
  >
    <div class="flex items-start justify-between gap-2">
      <div class="space-y-1">
        <div class="flex flex-wrap items-center gap-1.5">
          <span class="font-bold text-sm text-[#0F1115]">{sec.label || tier?.name}</span>
          {#if tier}
            <span class="font-mono text-[10px] px-1.5 py-0.5 rounded bg-[#FAF8F4] border border-[#E6E1D6] text-[#0F1115]/65">
              {tier.code}
            </span>
          {/if}
        </div>
        {#if sec.subtitle}
          <p class="text-[11px] text-[#0F1115]/60 leading-snug">{sec.subtitle}</p>
        {/if}
      </div>
      {#if tier}
        <div class="text-right shrink-0">
          <div class="font-mono text-xs sm:text-sm font-extrabold text-[#FF4D2D]">
            {tier.price === 0 ? 'GRATIS' : formatIDR(tier.price)}
          </div>
          <div class="font-mono text-[10px] text-[#0F1115]/50">
            {soldOut ? 'Habis' : `Sisa ${tier.remaining}`}
          </div>
        </div>
      {/if}
    </div>

    <div class="flex items-center justify-between gap-2 pt-2 border-t border-[#EFECE4]">
      <span class="text-[11px] font-mono text-[#0F1115]/55">
        {qty > 0 ? `${qty} tiket dipilih` : 'Zona bebas / standing'}
      </span>
      {#if tier && onChangeQty}
        <div class="flex items-center gap-1.5">
          <button
            type="button"
            disabled={qty === 0}
            onclick={() => onChangeQty(tier, -1)}
            aria-label={`Kurangi ${sec.label}`}
            class="w-7 h-7 rounded-lg border border-[#DFD8CA] bg-white hover:border-[#0F1115] disabled:opacity-35 flex items-center justify-center cursor-pointer"
          >
            <Minus class="w-3.5 h-3.5" />
          </button>
          <span class="w-6 text-center font-mono text-xs font-bold tabular-nums">{qty}</span>
          <button
            type="button"
            disabled={soldOut || qty >= maxAllowed}
            onclick={() => onChangeQty(tier, 1)}
            aria-label={`Tambah ${sec.label}`}
            class="w-7 h-7 rounded-lg bg-[#0F1115] hover:bg-[#FF4D2D] text-white disabled:opacity-35 flex items-center justify-center cursor-pointer transition-colors"
          >
            <Plus class="w-3.5 h-3.5" />
          </button>
        </div>
      {/if}
    </div>
  </div>
{/snippet}

{#snippet sectionBlock(sec: SeatSection, compact: boolean, curvedClass: string, tallBox: boolean)}
  {@const tier = getTier(sec)}
  {#if isZoneSection(sec)}
    {@render zoneBlockView(sec, tier, tallBox)}
  {:else}
    <div
      class="border border-[#DFD8CA] bg-white/90 p-3 sm:p-4 {curvedClass}"
      style={`border-top: 3px solid ${tier?.badge_color || '#FF4D2D'}`}
    >
      {@render sectionHeader(sec, tier, compact)}
      {@render seatRowsView(sec, tier, compact)}
    </div>
  {/if}
{/snippet}

<div class="rounded-3xl border border-[#DFD8CA] bg-white p-4 sm:p-6 shadow-xs space-y-5 min-w-0 overflow-hidden">
  <!-- Map Header -->
  <div class="flex flex-wrap items-center justify-between gap-3 border-b border-[#EFECE4] pb-3.5">
    <div>
      <div class="inline-flex items-center gap-1.5 font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D2D] font-bold">
        <Compass class="w-3.5 h-3.5" />
        <span>Denah Venue Interaktif</span>
      </div>
      <div class="text-sm font-bold text-[#0F1115] mt-0.5">
        {layoutSubtitle(layout.layout_type)}
      </div>
    </div>

    {#if hasSeatedSections}
      <div class="flex items-center gap-3 text-xs font-semibold">
        <span class="inline-flex items-center gap-1.5 text-[#0F1115]">
          <span class="w-3.5 h-3.5 rounded border-2 border-[#0F1115]/30 bg-white"></span>
          Kosong
        </span>
        <span class="inline-flex items-center gap-1.5 text-[#FF4D2D]">
          <span class="w-3.5 h-3.5 rounded bg-[#FF4D2D]"></span>
          Dipilih
        </span>
        <span class="inline-flex items-center gap-1.5 text-slate-400">
          <span class="w-3.5 h-3.5 rounded bg-slate-200"></span>
          Terisi
        </span>
      </div>
    {/if}
  </div>

  <!-- Arena Canvas -->
  <div class="rounded-3xl bg-[#FAF8F4] border border-[#E6E1D6] p-3.5 sm:p-5 space-y-4">
    {#if layout.layout_type === 'festival_blocks'}
      <!-- Multi-stage header -->
      <div class="grid grid-cols-1 sm:grid-cols-12 gap-3 items-stretch">
        <div class="{layout.sub_stage_label ? 'sm:col-span-8' : 'sm:col-span-12'} rounded-2xl bg-[#0F1115] text-white py-3.5 px-4 text-center border-b-4 border-[#FF4D2D] shadow-sm flex flex-col justify-center">
          <div class="inline-flex items-center justify-center gap-1.5 font-mono text-[11px] tracking-[0.18em] text-[#C8F65E] font-bold uppercase">
            <Sparkles class="w-3.5 h-3.5" />
            <span>{layout.stage_label}</span>
          </div>
        </div>
        {#if layout.sub_stage_label}
          <div class="sm:col-span-4 rounded-2xl bg-[#1E222D] text-white py-3.5 px-4 text-center border-b-4 border-[#C8F65E] flex flex-col justify-center">
            <div class="font-mono text-[11px] tracking-[0.14em] text-white/90 font-bold uppercase">
              {layout.sub_stage_label}
            </div>
          </div>
        {/if}
      </div>

      <!-- Festival Spatial Zone Boxes -->
      <div class="grid grid-cols-1 md:grid-cols-12 gap-3">
        {#each layout.sections as sec}
          {@const colSpan =
            sec.zone_shape === 'stage_front'
              ? 'md:col-span-8'
              : sec.zone_shape === 'tribune_right' || sec.zone_shape === 'tribune_left'
                ? 'md:col-span-4'
                : 'md:col-span-12'}
          <div class={colSpan}>
            {@render sectionBlock(sec, false, 'rounded-2xl', sec.zone_shape === 'box')}
          </div>
        {/each}
      </div>

      <div class="flex flex-wrap items-center justify-center gap-4 pt-1 text-[10px] font-mono uppercase tracking-wider text-[#0F1115]/45">
        <span>▪ Gate Masuk QR</span>
        <span>▪ Zona Kuliner &amp; Lounge</span>
        <span>▪ Pos Medis &amp; Merchandise</span>
      </div>
    {:else if layout.layout_type === 'theater_arc'}
      <!-- Curved Theater Proscenium Stage -->
      <div class="max-w-md mx-auto">
        <div class="rounded-b-[36px] bg-[#0F1115] text-white py-3 px-6 text-center border-b-4 border-[#FF4D2D] shadow-md">
          <div class="inline-flex items-center gap-1.5 font-mono text-[11px] tracking-[0.18em] text-[#C8F65E] font-bold uppercase">
            <Sparkles class="w-3.5 h-3.5" />
            <span>{layout.stage_label}</span>
          </div>
        </div>
      </div>

      <div class="space-y-4">
        {#each layout.sections as sec, idx}
          {@const arcWidth = idx === 0 ? 'max-w-lg mx-auto' : idx === 1 ? 'max-w-2xl mx-auto' : 'max-w-full'}
          {@const arcShape = sec.zone_shape === 'tribune_arc' ? 'rounded-t-2xl rounded-b-[34px] border-b-4' : 'rounded-2xl'}
          <div class={arcWidth}>
            {@render sectionBlock(sec, false, arcShape, false)}
          </div>
        {/each}
      </div>
    {:else if layout.layout_type === 'conference_hall'}
      <!-- Keynote Hall & Expo Spatial Floorplan -->
      <div class="rounded-2xl bg-[#0F1115] text-white py-3 px-4 text-center border-b-4 border-[#C8F65E]">
        <div class="inline-flex items-center gap-1.5 font-mono text-[11px] tracking-[0.18em] text-[#C8F65E] font-bold uppercase">
          <Sparkles class="w-3.5 h-3.5" />
          <span>{layout.stage_label}</span>
        </div>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-12 gap-3">
        {#each layout.sections as sec, idx}
          <div class={idx === 0 ? 'md:col-span-7' : 'md:col-span-5'}>
            {@render sectionBlock(sec, false, 'rounded-2xl', true)}
          </div>
        {/each}
      </div>
    {:else}
      <!-- Stadium & Tribun Bowl (Default architectural layout) -->
      <div class="max-w-md mx-auto">
        <div class="rounded-b-[32px] bg-[#0F1115] text-white py-3 px-6 text-center border-b-4 border-[#FF4D2D] shadow-md">
          <div class="inline-flex items-center gap-1.5 font-mono text-[11px] tracking-[0.18em] text-[#C8F65E] font-bold uppercase">
            <Sparkles class="w-3.5 h-3.5" />
            <span>{layout.stage_label}</span>
          </div>
        </div>
      </div>

      <!-- Front Stage Box(es) -->
      {#if frontSections.length > 0}
        <div class="max-w-xl mx-auto space-y-3">
          {#each frontSections as sec}
            {@render sectionBlock(sec, false, 'rounded-2xl', false)}
          {/each}
        </div>
      {/if}

      <!-- 3-Column Bowl: Left Wing Tribune | Center Arena | Right Wing Tribune -->
      {#if leftWings.length > 0 || centerSections.length > 0 || rightWings.length > 0}
        <div
          class="grid grid-cols-1 gap-3 items-stretch {leftWings.length > 0 && rightWings.length > 0
            ? 'md:grid-cols-[120px_minmax(0,1fr)_120px]'
            : leftWings.length > 0
              ? 'md:grid-cols-[120px_minmax(0,1fr)]'
              : rightWings.length > 0
                ? 'md:grid-cols-[minmax(0,1fr)_120px]'
                : 'md:grid-cols-1'}"
        >
          {#if leftWings.length > 0}
            <div class="space-y-3 flex flex-col justify-center">
              {#each leftWings as sec}
                {@render sectionBlock(sec, true, 'rounded-2xl md:rounded-l-[28px] md:border-l-4', false)}
              {/each}
            </div>
          {/if}

          {#if centerSections.length > 0}
            <div class="space-y-3 min-w-0">
              {#each centerSections as sec}
                {@render sectionBlock(sec, leftWings.length > 0 || rightWings.length > 0, 'rounded-2xl', false)}
              {/each}
            </div>
          {/if}

          {#if rightWings.length > 0}
            <div class="space-y-3 flex flex-col justify-center">
              {#each rightWings as sec}
                {@render sectionBlock(sec, true, 'rounded-2xl md:rounded-r-[28px] md:border-r-4', false)}
              {/each}
            </div>
          {/if}
        </div>
      {/if}

      <!-- Curved Back Tribune Arc -->
      {#if arcSections.length > 0}
        <div class="space-y-3">
          {#each arcSections as sec}
            {@render sectionBlock(sec, false, 'rounded-t-2xl rounded-b-[36px] border-b-4', false)}
          {/each}
        </div>
      {/if}
    {/if}
  </div>
</div>
