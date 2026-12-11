<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type CompanySetting, type User } from './lib/api';
  import { navigate, router } from './lib/router.svelte';

  import PublicLayout from './components/PublicLayout.svelte';
  import AdminLayout from './components/AdminLayout.svelte';

  import HomePage from './pages/public/HomePage.svelte';
  import EventDetailPage from './pages/public/EventDetailPage.svelte';
  import CheckTicketPage from './pages/public/CheckTicketPage.svelte';
  import GalleryPage from './pages/public/GalleryPage.svelte';

  import LoginPage from './pages/admin/LoginPage.svelte';
  import DashboardPage from './pages/admin/DashboardPage.svelte';
  import ScannerPage from './pages/admin/ScannerPage.svelte';
  import OrdersPage from './pages/admin/OrdersPage.svelte';
  import EventsPage from './pages/admin/EventsPage.svelte';
  import VenuesPage from './pages/admin/VenuesPage.svelte';
  import VenueLayoutsPage from './pages/admin/VenueLayoutsPage.svelte';
  import PromosPage from './pages/admin/PromosPage.svelte';
  import AdminGalleryPage from './pages/admin/AdminGalleryPage.svelte';
  import FinancePage from './pages/admin/FinancePage.svelte';
  import SettingsPage from './pages/admin/SettingsPage.svelte';

  let profile = $state<CompanySetting | null>(null);
  let demoMode = $state(false);
  let user = $state<User | null>(null);
  let authChecked = $state(false);
  let checkingAuth = false;

  const isAdminRoute = $derived(router.path === '/admin' || router.path.startsWith('/admin/'));

  const eventSlug = $derived.by(() => {
    if (router.path.startsWith('/event/')) {
      return decodeURIComponent(router.path.slice('/event/'.length).replace(/\/+$/, ''));
    }
    return '';
  });

  $effect(() => {
    if (isAdminRoute && !authChecked && !checkingAuth) {
      checkingAuth = true;
      api
        .get<{ user: User }>('/api/auth/me')
        .then((res) => {
          user = res.user;
        })
        .catch(() => {
          user = null;
        })
        .finally(() => {
          checkingAuth = false;
          authChecked = true;
        });
    }
  });

  $effect(() => {
    if (typeof document !== 'undefined' && profile?.company_name) {
      document.title = isAdminRoute
        ? `${profile.company_name} — Gate & Box Office Admin`
        : `${profile.company_name} — Platform Tiket Konser, Event & Check-In Gate QR`;
    }
    if (typeof document !== 'undefined') {
      const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]');
      if (link) {
        link.href = profile?.logo_url ? profile.logo_url : '/favicon.svg';
      }
    }
  });

  onMount(async () => {
    const pRes = await api
      .get<{ profile: CompanySetting; demo?: boolean }>('/api/public/profile')
      .catch(() => ({ profile: null, demo: false }));
    profile = pRes.profile;
    demoMode = Boolean(pRes.demo);
  });

  async function handleLogout() {
    await api.post('/api/auth/logout').catch(() => {});
    user = null;
    navigate('/admin');
  }

  function canAccessAdminPath(role: string, path: string): boolean {
    if (path === '/admin' || path === '/admin/') return true;
    if (path.startsWith('/admin/scanner')) return ['owner', 'admin_event', 'petugas_gate'].includes(role);
    if (path.startsWith('/admin/orders')) return ['owner', 'admin_event', 'kasir'].includes(role);
    if (path.startsWith('/admin/finance')) return ['owner', 'admin_event', 'kasir'].includes(role);
    if (path.startsWith('/admin/events') || path.startsWith('/admin/venues') || path.startsWith('/admin/layouts') || path.startsWith('/admin/promos') || path.startsWith('/admin/gallery')) {
      return ['owner', 'admin_event'].includes(role);
    }
    if (path.startsWith('/admin/settings')) return role === 'owner';
    return true;
  }
</script>

{#if isAdminRoute}
  {#if !authChecked}
    <div class="min-h-screen bg-[#0F1115] text-white flex items-center justify-center font-mono text-xs">
      Memeriksa sesi admin...
    </div>
  {:else if !user}
    <LoginPage
      {profile}
      onLoginSuccess={(u) => {
        user = u;
        if (u.role === 'petugas_gate' && (router.path === '/admin' || router.path === '/admin/')) {
          navigate('/admin/scanner', true);
        }
      }}
    />
  {:else}
    <AdminLayout {user} {profile} demo={demoMode} onLogout={handleLogout}>
      {#if !canAccessAdminPath(user.role, router.path)}
        <div class="rounded-3xl bg-white border border-[#DFD8CA] p-8 text-center space-y-3">
          <div class="font-mono text-xs font-bold text-[#FF4D2D] uppercase">Akses Terbatas ({user.role})</div>
          <h2 class="text-xl font-bold">Peran Anda tidak memiliki akses ke menu ini.</h2>
          <button
            type="button"
            onclick={() => navigate(user?.role === 'petugas_gate' ? '/admin/scanner' : '/admin')}
            class="px-5 py-2 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-bold cursor-pointer"
          >
            Kembali ke Menu Utama
          </button>
        </div>
      {:else if router.path === '/admin' || router.path === '/admin/'}
        <DashboardPage {user} />
      {:else if router.path.startsWith('/admin/scanner')}
        <ScannerPage {user} />
      {:else if router.path.startsWith('/admin/orders')}
        <OrdersPage />
      {:else if router.path.startsWith('/admin/events')}
        <EventsPage />
      {:else if router.path.startsWith('/admin/venues')}
        <VenuesPage />
      {:else if router.path.startsWith('/admin/layouts')}
        <VenueLayoutsPage />
      {:else if router.path.startsWith('/admin/promos')}
        <PromosPage />
      {:else if router.path.startsWith('/admin/gallery')}
        <AdminGalleryPage />
      {:else if router.path.startsWith('/admin/finance')}
        <FinancePage />
      {:else if router.path.startsWith('/admin/settings')}
        <SettingsPage onProfileUpdated={(s) => (profile = s)} />
      {:else}
        <DashboardPage {user} />
      {/if}
    </AdminLayout>
  {/if}
{:else}
  <PublicLayout {profile} demo={demoMode}>
    {#if eventSlug}
      {#key eventSlug}
        <EventDetailPage slug={eventSlug} {profile} demo={demoMode} />
      {/key}
    {:else if router.path.startsWith('/cek-tiket')}
      <CheckTicketPage {profile} />
    {:else if router.path.startsWith('/galeri')}
      <GalleryPage />
    {:else}
      <HomePage {profile} />
    {/if}
  </PublicLayout>
{/if}
