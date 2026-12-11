<script lang="ts">
  import type { Snippet } from 'svelte';
  import {
    LayoutDashboard,
    ScanLine,
    ReceiptText,
    CalendarRange,
    MapPinned,
    LayoutGrid,
    Tag,
    Images,
    Wallet,
    Settings,
    LogOut,
    ExternalLink,
    MoreHorizontal,
    X,
  } from '@lucide/svelte';
  import type { CompanySetting, User } from '../lib/api';
  import { navigate, router } from '../lib/router.svelte';
  import BrandLogo from './BrandLogo.svelte';

  let {
    user,
    profile,
    demo = false,
    onLogout,
    children,
  }: {
    user: User;
    profile: CompanySetting | null;
    demo?: boolean;
    onLogout: () => Promise<void>;
    children: Snippet;
  } = $props();

  let sheetOpen = $state(false);

  const allNavGroups = [
    {
      title: 'Operasional & Gate',
      items: [
        { label: 'Ringkasan', path: '/admin', icon: LayoutDashboard, roles: ['owner', 'admin_event', 'kasir', 'petugas_gate'] },
        { label: 'Gate Scanner QR', path: '/admin/scanner', icon: ScanLine, roles: ['owner', 'admin_event', 'petugas_gate'] },
        { label: 'Pesanan & Verifikasi', path: '/admin/orders', icon: ReceiptText, roles: ['owner', 'admin_event', 'kasir'] },
      ],
    },
    {
      title: 'Katalog Event',
      items: [
        { label: 'Event & Tiket Tier', path: '/admin/events', icon: CalendarRange, roles: ['owner', 'admin_event'] },
        { label: 'Venue & Arena', path: '/admin/venues', icon: MapPinned, roles: ['owner', 'admin_event'] },
        { label: 'Master Denah Tiket', path: '/admin/layouts', icon: LayoutGrid, roles: ['owner', 'admin_event'] },
        { label: 'Kode Promo', path: '/admin/promos', icon: Tag, roles: ['owner', 'admin_event'] },
        { label: 'Galeri Momen', path: '/admin/gallery', icon: Images, roles: ['owner', 'admin_event'] },
      ],
    },
    {
      title: 'Keuangan & Sistem',
      items: [
        { label: 'Laporan Keuangan', path: '/admin/finance', icon: Wallet, roles: ['owner', 'admin_event', 'kasir'] },
        { label: 'Pengaturan & Logo', path: '/admin/settings', icon: Settings, roles: ['owner'] },
      ],
    },
  ];

  const navGroups = $derived(
    allNavGroups
      .map((g) => ({
        title: g.title,
        items: g.items.filter((it) => it.roles.includes(user.role)),
      }))
      .filter((g) => g.items.length > 0)
  );

  const allMobileTabs = [
    { label: 'Ringkas', path: '/admin', icon: LayoutDashboard, roles: ['owner', 'admin_event', 'kasir', 'petugas_gate'] },
    { label: 'Scan QR', path: '/admin/scanner', icon: ScanLine, roles: ['owner', 'admin_event', 'petugas_gate'] },
    { label: 'Pesanan', path: '/admin/orders', icon: ReceiptText, roles: ['owner', 'admin_event', 'kasir'] },
    { label: 'Event', path: '/admin/events', icon: CalendarRange, roles: ['owner', 'admin_event'] },
    { label: 'Keuangan', path: '/admin/finance', icon: Wallet, roles: ['kasir'] },
  ];

  const mobileTabs = $derived(allMobileTabs.filter((t) => t.roles.includes(user.role)).slice(0, 4));
  const canScanGate = $derived(['owner', 'admin_event', 'petugas_gate'].includes(user.role));

  const currentTitle = $derived.by(() => {
    for (const g of navGroups) {
      for (const it of g.items) {
        if (isActive(it.path)) return it.label;
      }
    }
    return 'Admin SorakLive';
  });

  function isActive(path: string): boolean {
    if (path === '/admin') return router.path === '/admin' || router.path === '/admin/';
    return router.path.startsWith(path);
  }

  function go(path: string) {
    sheetOpen = false;
    navigate(path);
  }
</script>

<div class="min-h-screen flex bg-[#FAF8F4] text-[#0F1115]">
  <!-- Desktop Obsidian Sidebar -->
  <aside class="hidden lg:flex lg:flex-col lg:sticky lg:top-0 lg:h-screen w-64 shrink-0 bg-[#0F1115] text-white border-r border-white/10">
    <div class="p-5 border-b border-white/10 flex items-center gap-3 shrink-0">
      <BrandLogo logoUrl={profile?.logo_url || ''} alt={profile?.company_name || 'SorakLive'} size={38} variant="light" />
      <div class="min-w-0">
        <div class="font-display font-bold text-base truncate">{profile?.company_name || 'SorakLive'}</div>
        <div class="font-mono text-[10px] text-[#C8F65E] uppercase tracking-wider truncate">Backoffice & Gate</div>
      </div>
    </div>

    <nav class="flex-1 p-3.5 space-y-5 overflow-y-auto no-scrollbar">
      {#each navGroups as group}
        <div class="space-y-1">
          <div class="px-3 text-[10px] font-mono uppercase tracking-[0.14em] text-white/40 font-bold">
            {group.title}
          </div>
          {#each group.items as item}
            {@const active = isActive(item.path)}
            <button
              type="button"
              onclick={() => go(item.path)}
              class="w-full flex items-center gap-2.5 px-3 py-2.5 rounded-xl text-xs font-bold transition-all cursor-pointer text-left {active
                ? 'bg-[#FF4D2D] text-white shadow-sm'
                : 'text-white/75 hover:bg-white/[0.07] hover:text-white'}"
            >
              <item.icon class="w-4 h-4 shrink-0 {active ? 'text-[#C8F65E]' : ''}" />
              <span>{item.label}</span>
            </button>
          {/each}
        </div>
      {/each}
    </nav>

    <div class="p-4 border-t border-white/10 space-y-3 shrink-0">
      <div class="rounded-xl bg-white/[0.05] p-3 text-xs">
        <div class="font-bold truncate text-white">{user.name}</div>
        <div class="font-mono text-[10px] text-[#C8F65E] uppercase mt-0.5">{user.role}</div>
      </div>
      <div class="flex gap-2">
        <button
          type="button"
          onclick={() => go('/')}
          class="flex-1 inline-flex items-center justify-center gap-1.5 py-2 rounded-xl bg-white/10 hover:bg-white/15 text-xs font-bold cursor-pointer"
        >
          <ExternalLink class="w-3.5 h-3.5" />
          <span>Web</span>
        </button>
        <button
          type="button"
          onclick={onLogout}
          class="flex-1 inline-flex items-center justify-center gap-1.5 py-2 rounded-xl bg-rose-500/20 hover:bg-rose-500/35 text-rose-300 text-xs font-bold cursor-pointer"
        >
          <LogOut class="w-3.5 h-3.5" />
          <span>Keluar</span>
        </button>
      </div>
    </div>
  </aside>

  <!-- Main Workspace -->
  <div class="flex-1 min-w-0 flex flex-col">
    <!-- Native Mobile App Top Bar + Desktop Utility Strip -->
    <header class="h-14 bg-white/95 backdrop-blur-md border-b border-[#E6E1D6] px-4 sm:px-6 flex items-center justify-between gap-3 sticky top-0 z-30">
      <div class="flex items-center gap-2.5 lg:hidden min-w-0">
        <BrandLogo logoUrl={profile?.logo_url || ''} alt={profile?.company_name || 'SorakLive'} size={30} />
        <div class="min-w-0 leading-tight">
          <div class="font-display font-bold text-sm truncate">{currentTitle}</div>
          <div class="text-[10px] font-mono text-[#0F1115]/55 truncate">{user.role}</div>
        </div>
      </div>

      <div class="hidden lg:flex items-center gap-2 text-xs text-[#0F1115]/60 font-mono">
        <span>PORTAL PROMOTOR & GATE CHECK-IN</span>
        {#if demo}
          <span class="px-2 py-0.5 rounded-full bg-amber-100 text-amber-900 border border-amber-300 text-[10px] font-bold">
            DEMO • RESET 00:00 WIB
          </span>
        {/if}
      </div>

      <div class="flex items-center gap-2 shrink-0">
        {#if canScanGate}
          <button
            type="button"
            onclick={() => go('/admin/scanner')}
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-bold cursor-pointer active:scale-95"
          >
            <ScanLine class="w-3.5 h-3.5" />
            <span class="hidden sm:inline">Scanner Gate</span>
            <span class="sm:hidden">Scan</span>
          </button>
        {:else}
          <button
            type="button"
            onclick={() => go('/admin/orders')}
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-bold cursor-pointer active:scale-95"
          >
            <ReceiptText class="w-3.5 h-3.5" />
            <span>Verifikasi</span>
          </button>
        {/if}
        <button
          type="button"
          onclick={() => go('/')}
          class="inline-flex items-center gap-1 px-3 py-1.5 rounded-full border border-[#DFD8CA] bg-[#FAF8F4] text-xs font-bold cursor-pointer active:scale-95"
        >
          <span>Situs</span>
          <ExternalLink class="w-3 h-3" />
        </button>
      </div>
    </header>

    <main class="flex-1 p-4 sm:p-6 lg:p-8 pb-24 lg:pb-8 max-w-7xl w-full mx-auto">
      {@render children()}
    </main>
  </div>

  <!-- Mobile Admin Native Bottom Tab Dock -->
  <nav
    class="lg:hidden fixed bottom-0 inset-x-0 z-40 bg-white/95 backdrop-blur-lg border-t border-[#DFD8CA] px-1.5 pt-1.5 pb-[max(0.5rem,env(safe-area-inset-bottom))] grid gap-1 shadow-[0_-4px_20px_rgba(0,0,0,0.06)]"
    style={`grid-template-columns: repeat(${mobileTabs.length + 1}, minmax(0, 1fr));`}
    aria-label="Navigasi Admin Mobile"
  >
    {#each mobileTabs as tab}
      {@const active = isActive(tab.path)}
      <button
        type="button"
        onclick={() => go(tab.path)}
        class="flex flex-col items-center justify-center gap-1 py-1.5 rounded-2xl transition-all active:scale-95 {active
          ? 'text-[#FF4D2D]'
          : 'text-[#0F1115]/60'}"
      >
        <div class="px-3 py-1 rounded-full {active ? 'bg-[#FFF0EC]' : ''}">
          <tab.icon class="w-4 h-4" />
        </div>
        <span class="text-[10px] font-bold leading-none truncate max-w-full">{tab.label}</span>
      </button>
    {/each}
    <button
      type="button"
      onclick={() => (sheetOpen = true)}
      class="flex flex-col items-center justify-center gap-1 py-1.5 rounded-2xl transition-all active:scale-95 {sheetOpen
        ? 'text-[#FF4D2D]'
        : 'text-[#0F1115]/60'}"
    >
      <div class="px-3 py-1 rounded-full {sheetOpen ? 'bg-[#FFF0EC]' : ''}">
        <MoreHorizontal class="w-4 h-4" />
      </div>
      <span class="text-[10px] font-bold leading-none">Menu</span>
    </button>
  </nav>

  <!-- Native Bottom Sheet Menu Drawer (Mobile Admin) -->
  {#if sheetOpen}
    <div
      class="lg:hidden fixed inset-0 z-50 bg-black/60 backdrop-blur-xs flex items-end"
      onclick={() => (sheetOpen = false)}
      onkeydown={(e) => e.key === 'Escape' && (sheetOpen = false)}
      role="button"
      tabindex="0"
    >
      <div
        class="w-full rounded-t-3xl bg-[#FAF8F4] p-5 pb-[max(1.5rem,env(safe-area-inset-bottom))] space-y-5 max-h-[85dvh] overflow-y-auto shadow-2xl"
        onclick={(e) => e.stopPropagation()}
        role="presentation"
      >
        <div class="w-10 h-1 rounded-full bg-[#0F1115]/20 mx-auto"></div>
        <div class="flex items-center justify-between">
          <div>
            <div class="font-display font-bold text-base">{user.name}</div>
            <div class="font-mono text-[10px] uppercase text-[#FF4D2D] font-bold">{user.role} · {user.gate_assignment || 'Staff'}</div>
          </div>
          <button type="button" onclick={() => (sheetOpen = false)} class="p-2 rounded-full bg-white border border-[#DFD8CA]">
            <X class="w-4 h-4" />
          </button>
        </div>

        {#each navGroups as group}
          <div class="space-y-2">
            <div class="font-mono text-[10px] uppercase tracking-wider text-[#0F1115]/50 font-bold">{group.title}</div>
            <div class="grid grid-cols-2 gap-2">
              {#each group.items as item}
                {@const active = isActive(item.path)}
                <button
                  type="button"
                  onclick={() => go(item.path)}
                  class="flex items-center gap-2.5 p-3 rounded-2xl border text-xs font-bold text-left active:scale-[0.98] {active
                    ? 'bg-[#0F1115] border-[#0F1115] text-[#C8F65E]'
                    : 'bg-white border-[#E6E1D6] text-[#0F1115]'}"
                >
                  <item.icon class="w-4 h-4 shrink-0" />
                  <span class="truncate">{item.label}</span>
                </button>
              {/each}
            </div>
          </div>
        {/each}

        <div class="grid grid-cols-2 gap-2 pt-2 border-t border-[#E6E1D6]">
          <button
            type="button"
            onclick={() => go('/')}
            class="py-3 rounded-2xl bg-white border border-[#DFD8CA] text-xs font-bold flex items-center justify-center gap-1.5"
          >
            <ExternalLink class="w-3.5 h-3.5" />
            <span>Halaman Publik</span>
          </button>
          <button
            type="button"
            onclick={onLogout}
            class="py-3 rounded-2xl bg-rose-600 text-white text-xs font-bold flex items-center justify-center gap-1.5"
          >
            <LogOut class="w-3.5 h-3.5" />
            <span>Keluar Akun</span>
          </button>
        </div>
      </div>
    </div>
  {/if}
</div>
