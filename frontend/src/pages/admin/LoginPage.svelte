<script lang="ts">
  import { Lock, ArrowLeft, ShieldCheck } from '@lucide/svelte';
  import { api, ApiError, type CompanySetting, type User } from '../../lib/api';
  import { navigate } from '../../lib/router.svelte';
  import BrandLogo from '../../components/BrandLogo.svelte';

  let {
    profile,
    onLoginSuccess,
  }: {
    profile: CompanySetting | null;
    onLoginSuccess: (u: User) => void;
  } = $props();

  let email = $state('');
  let password = $state('');
  let remember = $state(true);
  let loading = $state(false);
  let errorMsg = $state('');

  const demoAccounts = [
    { label: 'Promotor Owner', email: 'owner@sorak.id', pw: 'sorak2026' },
    { label: 'Admin Event', email: 'admin@sorak.id', pw: 'sorak2026' },
    { label: 'Petugas Gate A', email: 'gate@sorak.id', pw: 'sorak2026' },
    { label: 'Kasir & Verifikasi', email: 'kasir@sorak.id', pw: 'sorak2026' },
  ];

  async function submitLogin(e?: Event) {
    if (e) e.preventDefault();
    loading = true;
    errorMsg = '';
    try {
      const res = await api.post<{ user: User }>('/api/auth/login', { email, password, remember });
      onLoginSuccess(res.user);
    } catch (err: any) {
      errorMsg = err instanceof ApiError ? err.message : 'Email atau kata sandi salah.';
    } finally {
      loading = false;
    }
  }

  function fillDemo(em: string, pw: string) {
    email = em;
    password = pw;
    submitLogin();
  }
</script>

<div class="min-h-screen bg-[#0F1115] text-white flex items-center justify-center p-4">
  <div class="max-w-md w-full rounded-3xl bg-[#181B22] border border-white/12 p-6 sm:p-8 shadow-2xl space-y-6">
    <div class="flex items-center justify-between">
      <div class="flex items-center gap-3">
        <BrandLogo logoUrl={profile?.logo_url || ''} alt={profile?.company_name || 'SorakLive'} size={42} variant="light" />
        <div>
          <div class="font-display font-extrabold text-xl">{profile?.company_name || 'SorakLive'}</div>
          <div class="font-mono text-[10px] text-[#C8F65E] uppercase">Gate & Box Office Portal</div>
        </div>
      </div>
      <button
        type="button"
        onclick={() => navigate('/')}
        class="inline-flex items-center gap-1 text-xs text-white/60 hover:text-white cursor-pointer"
      >
        <ArrowLeft class="w-3.5 h-3.5" />
        <span>Web</span>
      </button>
    </div>

    <form onsubmit={submitLogin} class="space-y-4">
      <div class="space-y-1.5">
        <label class="block text-xs font-bold text-white/75" for="login-email">Email Staf</label>
        <input
          id="login-email"
          type="email"
          required
          bind:value={email}
          placeholder="owner@sorak.id"
          class="w-full px-4 py-2.5 rounded-xl bg-[#0F1115] border border-white/15 text-sm text-white focus:outline-none focus:border-[#FF4D2D]"
        />
      </div>

      <div class="space-y-1.5">
        <label class="block text-xs font-bold text-white/75" for="login-pw">Kata Sandi</label>
        <input
          id="login-pw"
          type="password"
          required
          bind:value={password}
          placeholder="••••••••"
          class="w-full px-4 py-2.5 rounded-xl bg-[#0F1115] border border-white/15 text-sm text-white focus:outline-none focus:border-[#FF4D2D]"
        />
      </div>

      {#if errorMsg}
        <div class="rounded-xl bg-rose-500/15 border border-rose-500/35 px-3.5 py-2.5 text-xs text-rose-200">
          {errorMsg}
        </div>
      {/if}

      <button
        type="submit"
        disabled={loading}
        class="w-full py-3 rounded-full bg-[#FF4D2D] hover:bg-[#E53E20] text-white text-sm font-bold flex items-center justify-center gap-2 cursor-pointer"
      >
        <Lock class="w-4 h-4" />
        <span>{loading ? 'Memeriksa...' : 'Masuk ke Portal'}</span>
      </button>
    </form>

    <div class="pt-4 border-t border-white/10 space-y-2.5">
      <div class="flex items-center gap-1.5 font-mono text-[10px] uppercase tracking-wider text-[#C8F65E]">
        <ShieldCheck class="w-3.5 h-3.5" />
        <span>Login Demo Cepat (Password: sorak2026)</span>
      </div>
      <div class="grid grid-cols-1 gap-1.5">
        {#each demoAccounts as acc}
          <button
            type="button"
            onclick={() => fillDemo(acc.email, acc.pw)}
            class="px-3.5 py-2 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-left flex items-center justify-between text-xs cursor-pointer"
          >
            <span class="font-bold">{acc.label}</span>
            <span class="font-mono text-[11px] text-white/60">{acc.email}</span>
          </button>
        {/each}
      </div>
    </div>
  </div>
</div>
