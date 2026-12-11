<script lang="ts">
  import type { Snippet } from 'svelte';
  import { Ticket, Images, ShieldCheck, MapPin, Phone, Mail, QrCode, Compass } from '@lucide/svelte';
  import type { CompanySetting } from '../lib/api';
  import { navigate, router } from '../lib/router.svelte';
  import BrandLogo from './BrandLogo.svelte';

  let {
    profile,
    demo = false,
    children,
  }: {
    profile: CompanySetting | null;
    demo?: boolean;
    children: Snippet;
  } = $props();

  const navLinks = [
    { label: 'Event', path: '/', icon: Compass, match: (p: string) => p === '/' || p.startsWith('/event/') },
    { label: 'Cek Tiket', path: '/cek-tiket', icon: QrCode, match: (p: string) => p.startsWith('/cek-tiket') },
    { label: 'Galeri', path: '/galeri', icon: Images, match: (p: string) => p.startsWith('/galeri') },
  ];

  function go(path: string) {
    navigate(path);
  }
</script>

<div class="min-h-screen flex flex-col bg-[#FAF8F4] text-[#0F1115]">
  {#if demo}
    <div class="bg-[#0F1115] text-[#C8F65E] text-center text-[11px] sm:text-xs font-semibold px-4 py-1.5 border-b border-white/10">
      Mode Demo — Data direset otomatis setiap pukul 00:00 WIB. Jangan unggah dokumen atau data asli.
    </div>
  {/if}
  <!-- Sticky Header (Minimal App-Like Bar on Mobile, Full Nav on Desktop) -->
  <header class="sticky top-0 z-40 bg-[#FAF8F4]/92 backdrop-blur-md border-b border-[#E6E1D6]">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 h-14 sm:h-16 flex items-center justify-between gap-3">
      <button
        type="button"
        onclick={() => go('/')}
        class="flex items-center gap-2.5 text-left cursor-pointer group active:opacity-80"
      >
        <BrandLogo logoUrl={profile?.logo_url || ''} alt={profile?.company_name || 'SorakLive'} size={36} />
        <div class="leading-tight">
          <div class="font-display font-bold text-base sm:text-lg tracking-tight text-[#0F1115] group-hover:text-[#FF4D2D] transition-colors">
            {profile?.company_name || 'SorakLive'}
          </div>
          <div class="text-[10px] font-mono uppercase tracking-[0.12em] text-[#0F1115]/55 hidden sm:block">
            Event & Gate Pass
          </div>
        </div>
      </button>

      <!-- Desktop Pill Nav -->
      <nav class="hidden md:flex items-center gap-1 bg-white border border-[#E6E1D6] rounded-full p-1">
        {#each navLinks as item}
          {@const active = item.match(router.path)}
          <button
            type="button"
            onclick={() => go(item.path)}
            class="px-4 py-1.5 rounded-full text-xs font-bold transition-all cursor-pointer {active
              ? 'bg-[#0F1115] text-[#C8F65E]'
              : 'text-[#0F1115]/70 hover:text-[#0F1115]'}"
          >
            {item.label}
          </button>
        {/each}
      </nav>

      <!-- Actions -->
      <div class="flex items-center gap-2">
        <button
          type="button"
          onclick={() => go('/cek-tiket')}
          class="inline-flex items-center gap-1.5 px-3.5 sm:px-4 py-1.5 sm:py-2 rounded-full bg-[#0F1115] hover:bg-[#FF4D2D] text-white text-xs font-bold shadow-xs transition-all cursor-pointer active:scale-95"
        >
          <QrCode class="w-3.5 h-3.5 text-[#C8F65E]" />
          <span>Cek Tiket</span>
        </button>
        <button
          type="button"
          onclick={() => go('/admin/scanner')}
          class="hidden md:inline-flex items-center gap-1.5 px-3.5 py-2 rounded-full border border-[#0F1115]/15 bg-white hover:border-[#0F1115] text-[#0F1115]/75 hover:text-[#0F1115] text-xs font-semibold transition-colors cursor-pointer"
        >
          <ShieldCheck class="w-3.5 h-3.5 text-[#FF4D2D]" />
          <span>Portal Gate</span>
        </button>
      </div>
    </div>
  </header>

  <main class="flex-1">
    {@render children()}
  </main>

  <!-- Obsidian Editorial Footer (Extra bottom spacing on mobile for native bottom tab bar) -->
  <footer class="bg-[#0F1115] text-white border-t border-white/10 pb-20 md:pb-0">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 py-10 sm:py-12 grid md:grid-cols-12 gap-8">
      <div class="md:col-span-5 space-y-4">
        <div class="flex items-center gap-3">
          <BrandLogo logoUrl={profile?.logo_url || ''} alt={profile?.company_name || 'SorakLive'} size={42} variant="light" />
          <div>
            <div class="font-display font-bold text-xl tracking-tight">{profile?.company_name || 'SorakLive'}</div>
            <div class="text-xs font-mono text-[#C8F65E]">{profile?.tagline || 'Event Ticketing & Gate Platform'}</div>
          </div>
        </div>
        <p class="text-sm text-white/65 leading-relaxed max-w-md">
          {profile?.description ||
            'Platform penjualan tiket konser, konferensi, festival & check-in QR gate multi-pintu terpadu.'}
        </p>
      </div>

      <div class="md:col-span-3 space-y-3">
        <div class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D2D] font-bold">Navigasi</div>
        <ul class="space-y-2 text-sm text-white/75">
          <li><button type="button" onclick={() => go('/')} class="hover:text-[#C8F65E] cursor-pointer">Daftar Event Aktif</button></li>
          <li><button type="button" onclick={() => go('/cek-tiket')} class="hover:text-[#C8F65E] cursor-pointer">Cek Status & E-Ticket QR</button></li>
          <li><button type="button" onclick={() => go('/galeri')} class="hover:text-[#C8F65E] cursor-pointer">Galeri Dokumentasi</button></li>
          <li><button type="button" onclick={() => go('/admin/scanner')} class="hover:text-[#C8F65E] cursor-pointer">Petugas Gate Scanner</button></li>
        </ul>
      </div>

      <div class="md:col-span-4 space-y-3">
        <div class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D2D] font-bold">Box Office & Support</div>
        <div class="space-y-2 text-sm text-white/75">
          <div class="flex items-start gap-2">
            <MapPin class="w-4 h-4 text-[#C8F65E] shrink-0 mt-0.5" />
            <span>{profile?.address || 'SCBD Lot 14'}, {profile?.city || 'Jakarta Selatan'}</span>
          </div>
          <div class="flex items-center gap-2">
            <Phone class="w-4 h-4 text-[#C8F65E] shrink-0" />
            <span>{profile?.whatsapp || profile?.phone || '+62 811 9876 5400'}</span>
          </div>
          <div class="flex items-center gap-2">
            <Mail class="w-4 h-4 text-[#C8F65E] shrink-0" />
            <span>{profile?.email || 'halo@sorak.id'}</span>
          </div>
        </div>
      </div>
    </div>

    <div class="border-t border-white/10">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 py-4 flex flex-wrap items-center justify-between gap-2 text-xs text-white/50">
        <span>© {new Date().getFullYear()} {profile?.company_name || 'SorakLive'}.</span>
        <span class="font-mono">PREFIX: {profile?.order_prefix || 'SRK'} · ANTI DOUBLE-SCAN GATE</span>
      </div>
    </div>
  </footer>

  <!-- Mobile Native Bottom Tab Navigation -->
  <nav
    class="md:hidden fixed bottom-0 inset-x-0 z-40 bg-white/95 backdrop-blur-lg border-t border-[#DFD8CA] px-2 pt-1.5 pb-[max(0.5rem,env(safe-area-inset-bottom))] grid grid-cols-4 gap-1 shadow-[0_-4px_20px_rgba(0,0,0,0.06)]"
    aria-label="Navigasi Utama Mobile"
  >
    {#each navLinks as item}
      {@const active = item.match(router.path)}
      <button
        type="button"
        onclick={() => go(item.path)}
        class="flex flex-col items-center justify-center gap-1 py-1.5 rounded-2xl transition-all active:scale-95 {active
          ? 'text-[#FF4D2D]'
          : 'text-[#0F1115]/60'}"
      >
        <div class="px-3.5 py-1 rounded-full {active ? 'bg-[#FFF0EC]' : ''}">
          <item.icon class="w-4 h-4" />
        </div>
        <span class="text-[10px] font-bold leading-none">{item.label}</span>
      </button>
    {/each}
    <button
      type="button"
      onclick={() => go('/admin/scanner')}
      class="flex flex-col items-center justify-center gap-1 py-1.5 rounded-2xl text-[#0F1115]/60 active:scale-95"
    >
      <div class="px-3.5 py-1 rounded-full">
        <Ticket class="w-4 h-4" />
      </div>
      <span class="text-[10px] font-bold leading-none">Portal Gate</span>
    </button>
  </nav>
</div>
