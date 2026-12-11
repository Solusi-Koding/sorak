<script lang="ts">
  import { ArrowLeft, Clock, Zap } from '@lucide/svelte';
  import type { EventItem, QueueStatus } from '../lib/api';
  import { formatDateTimeID } from '../lib/format';

  let {
    event,
    status,
    demo = false,
    fastTracking = false,
    onFastTrack,
    onBack,
  }: {
    event: EventItem;
    status: QueueStatus;
    demo?: boolean;
    fastTracking?: boolean;
    onFastTrack?: () => void;
    onBack?: () => void;
  } = $props();

  const initialPos = $derived(Math.max(1, status.initial_position || status.position || 1));
  const currentPos = $derived(Math.max(1, status.position || 1));
  const progressPct = $derived(
    initialPos <= 1
      ? 92
      : Math.min(96, Math.max(12, Math.round(((initialPos - currentPos + 1) / initialPos) * 100)))
  );

  function formatETA(sec: number): string {
    if (sec <= 0) return 'Sesaat lagi';
    if (sec < 60) return `±${sec} detik`;
    return `±${Math.ceil(sec / 60)} menit`;
  }
</script>

<section class="fixed inset-0 z-[100] h-dvh w-screen overflow-hidden bg-[#0F1115] text-white flex flex-col justify-between px-6 sm:px-12 lg:px-16 py-6 sm:py-10">
  {#if event.cover_image_url}
    <img
      src={event.cover_image_url}
      alt={event.title}
      class="absolute inset-0 w-full h-full object-cover opacity-15 blur-xl scale-105 pointer-events-none"
    />
  {/if}
  <div class="absolute inset-0 bg-gradient-to-b from-[#0F1115]/80 via-[#0F1115]/90 to-[#0F1115] pointer-events-none"></div>

  <!-- Top Minimal Bar -->
  <div class="relative z-10 max-w-5xl w-full mx-auto flex items-center justify-between gap-4 shrink-0">
    {#if onBack}
      <button
        type="button"
        onclick={onBack}
        class="inline-flex items-center gap-1.5 text-sm font-medium text-white/65 hover:text-white transition-colors cursor-pointer"
      >
        <ArrowLeft class="w-4 h-4" />
        <span>Keluar</span>
      </button>
    {:else}
      <span></span>
    {/if}

    <div class="inline-flex items-center gap-3 text-xs font-mono">
      <span class="inline-flex items-center gap-2 text-[#C8F65E]">
        <span class="w-2 h-2 rounded-full bg-[#C8F65E] animate-pulse"></span>
        <span>Ruang Tunggu</span>
      </span>
      <span class="text-white/25">•</span>
      <span class="text-white/60">#{status.ticket_number || currentPos}</span>
    </div>
  </div>

  <!-- Center Full-Bleed Focus -->
  <div class="relative z-10 max-w-5xl w-full mx-auto flex-1 min-h-0 flex flex-col justify-center gap-7 sm:gap-10">
    <div class="space-y-2">
      <p class="text-xs sm:text-sm text-white/55 font-medium truncate">
        {event.venue_city} • {formatDateTimeID(event.start_at)}
      </p>
      <h1 class="text-2xl sm:text-4xl lg:text-5xl font-bold tracking-tight text-white leading-tight max-w-3xl">
        {event.title}
      </h1>
    </div>

    <div class="flex items-end justify-between gap-6">
      <div>
        <div class="text-[11px] sm:text-xs uppercase tracking-widest text-white/45 font-medium">
          Posisi Anda
        </div>
        <div class="font-mono text-6xl sm:text-8xl lg:text-[7.5rem] font-black text-[#C8F65E] tabular-nums leading-none mt-2">
          #{currentPos}
        </div>
      </div>

      <div class="text-right">
        <div class="text-[11px] sm:text-xs uppercase tracking-widest text-white/45 font-medium">
          Estimasi Masuk
        </div>
        <div class="inline-flex items-center gap-2 font-mono text-xl sm:text-3xl font-bold text-white mt-2">
          <Clock class="w-4 h-4 sm:w-5 sm:h-5 text-[#FF4D2D]" />
          <span>{formatETA(status.eta_seconds)}</span>
        </div>
      </div>
    </div>

    <div class="space-y-3">
      <div class="h-2 w-full rounded-full bg-white/10 overflow-hidden">
        <div
          class="h-full rounded-full bg-gradient-to-r from-[#FF4D2D] to-[#C8F65E] transition-all duration-700 ease-out"
          style={`width:${progressPct}%`}
        ></div>
      </div>

      <div class="flex items-center justify-between text-xs sm:text-sm text-white/55 font-mono">
        <span>{status.ahead > 0 ? `${status.ahead} di depan` : 'Giliran berikutnya'}</span>
        <span>{status.active_count}/{status.max_active} slot terisi</span>
      </div>
    </div>
  </div>

  <!-- Bottom Minimal Action -->
  <div class="relative z-10 max-w-5xl w-full mx-auto flex flex-col sm:flex-row sm:items-center justify-between gap-3 shrink-0 pt-2">
    <p class="text-xs sm:text-sm text-white/55">
      Halaman otomatis terbuka saat giliran tiba.
    </p>
    {#if (demo || status.simulated_rush) && onFastTrack}
      <button
        type="button"
        disabled={fastTracking}
        onclick={onFastTrack}
        class="inline-flex items-center justify-center gap-1.5 px-4 py-2.5 rounded-full bg-white/10 hover:bg-[#C8F65E] hover:text-[#0F1115] text-white font-semibold text-xs shrink-0 transition-colors disabled:opacity-50 cursor-pointer self-start sm:self-auto"
      >
        <Zap class="w-3.5 h-3.5" />
        <span>{fastTracking ? 'Membuka...' : 'Lewati (Demo)'}</span>
      </button>
    {/if}
  </div>
</section>
