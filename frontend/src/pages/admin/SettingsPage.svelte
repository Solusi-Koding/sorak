<script lang="ts">
  import { onMount } from 'svelte';
  import { Upload, RotateCcw, Save, Plus, Users, X, CheckCircle2 } from '@lucide/svelte';
  import { api, ApiError, type CompanySetting, type User } from '../../lib/api';
  import BrandLogo from '../../components/BrandLogo.svelte';

  let { onProfileUpdated }: { onProfileUpdated?: (s: CompanySetting) => void } = $props();

  let settings = $state<CompanySetting | null>(null);
  let users = $state<User[]>([]);
  let loading = $state(true);
  let saving = $state(false);
  let logoBusy = $state(false);
  let toast = $state('');
  let errMsg = $state('');

  // Team User Modal
  let showUserModal = $state(false);
  let editingUserId = $state<number | null>(null);
  let uName = $state('');
  let uEmail = $state('');
  let uRole = $state('petugas_gate');
  let uGate = $state('Gate Utama A');
  let uPassword = $state('');
  let uError = $state('');

  onMount(async () => {
    try {
      const [sRes, uRes] = await Promise.all([
        api.get<{ settings: CompanySetting }>('/api/admin/settings'),
        api.get<{ users: User[] }>('/api/admin/users').catch(() => ({ users: [] })),
      ]);
      settings = sRes.settings;
      users = uRes.users || [];
    } finally {
      loading = false;
    }
  });

  function buildPayload(s: CompanySetting) {
    return {
      company_name: s.company_name,
      tagline: s.tagline,
      description: s.description,
      address: s.address,
      city: s.city,
      phone: s.phone,
      whatsapp: s.whatsapp,
      email: s.email,
      website: s.website,
      npwp: s.npwp,
      bank_name: s.bank_name,
      bank_account_number: s.bank_account_number,
      bank_account_holder: s.bank_account_holder,
      qris_label: s.qris_label,
      logo_in_docs: s.logo_in_docs,
      order_prefix: s.order_prefix,
      ticket_prefix: s.ticket_prefix,
      invoice_prefix: s.invoice_prefix,
      service_fee_percent: Number(s.service_fee_percent),
      auto_approve_free: s.auto_approve_free,
    };
  }

  async function saveSettings(e?: Event) {
    if (e) e.preventDefault();
    if (!settings) return;
    saving = true;
    toast = '';
    errMsg = '';
    try {
      const res = await api.put<{ settings: CompanySetting }>('/api/admin/settings', buildPayload(settings));
      settings = res.settings;
      onProfileUpdated?.(res.settings);
      toast = 'Pengaturan brand & pembayaran tersimpan.';
    } catch (err: any) {
      errMsg = err instanceof ApiError ? err.message : 'Gagal menyimpan pengaturan.';
    } finally {
      saving = false;
    }
  }

  async function toggleLogoInDocs(checked: boolean) {
    if (!settings) return;
    settings.logo_in_docs = checked;
    await saveSettings();
  }

  async function uploadLogo(e: Event) {
    const file = (e.currentTarget as HTMLInputElement).files?.[0];
    if (!file) return;
    logoBusy = true;
    errMsg = '';
    try {
      const res = await api.upload<{ settings: CompanySetting }>('/api/admin/settings/logo', file);
      settings = res.settings;
      onProfileUpdated?.(res.settings);
      toast = 'Logo brand baru berhasil diterapkan.';
    } catch (err: any) {
      errMsg = err instanceof ApiError ? err.message : 'Gagal mengunggah logo.';
    } finally {
      logoBusy = false;
    }
  }

  async function restoreDefaultLogo() {
    logoBusy = true;
    errMsg = '';
    try {
      const res = await api.del<{ settings: CompanySetting }>('/api/admin/settings/logo');
      settings = res.settings;
      onProfileUpdated?.(res.settings);
      toast = 'Logo dikembalikan ke ikon bawaan SorakLive.';
    } finally {
      logoBusy = false;
    }
  }

  function openNewStaff() {
    editingUserId = null;
    uName = '';
    uEmail = '';
    uRole = 'petugas_gate';
    uGate = 'Gate Utama A';
    uPassword = '';
    uError = '';
    showUserModal = true;
  }

  function openEditStaff(u: User) {
    editingUserId = u.id;
    uName = u.name;
    uEmail = u.email;
    uRole = u.role;
    uGate = u.gate_assignment || 'Gate Utama A';
    uPassword = '';
    uError = '';
    showUserModal = true;
  }

  async function createStaff(e: Event) {
    e.preventDefault();
    uError = '';
    try {
      if (editingUserId) {
        await api.put(`/api/admin/users/${editingUserId}`, {
          name: uName,
          role: uRole,
          gate_assignment: uGate,
          password: uPassword,
        });
      } else {
        await api.post('/api/admin/users', {
          name: uName,
          email: uEmail,
          role: uRole,
          gate_assignment: uGate,
          password: uPassword,
        });
      }
      showUserModal = false;
      uName = '';
      uEmail = '';
      uPassword = '';
      editingUserId = null;
      const uRes = await api.get<{ users: User[] }>('/api/admin/users');
      users = uRes.users || [];
    } catch (err: any) {
      uError = err instanceof ApiError ? err.message : 'Gagal menyimpan data staf.';
    }
  }
</script>

<div class="space-y-6">
  <div>
    <div class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D2D] font-bold">
      Identitas Promotor & Pembayaran
    </div>
    <h1 class="text-2xl sm:text-3xl font-extrabold tracking-tight">Pengaturan Platform & Logo</h1>
  </div>

  {#if toast}
    <div class="rounded-2xl bg-emerald-50 border border-emerald-200 px-4 py-3 text-xs font-bold text-emerald-800 flex items-center gap-2">
      <CheckCircle2 class="w-4 h-4" />
      <span>{toast}</span>
    </div>
  {/if}
  {#if errMsg}
    <div class="rounded-2xl bg-rose-50 border border-rose-200 px-4 py-3 text-xs font-bold text-rose-700">{errMsg}</div>
  {/if}

  {#if loading || !settings}
    <div class="h-64 rounded-3xl bg-[#EFEBE2] animate-pulse"></div>
  {:else}
    <!-- Brand Logo & PDF Toggle Card -->
    <div class="rounded-3xl bg-white border border-[#DFD8CA] p-6 space-y-5">
      <div class="flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div class="flex items-center gap-4">
          <BrandLogo logoUrl={settings.logo_url} alt={settings.company_name} size={64} />
          <div>
            <div class="font-bold text-base">Logo Brand & Header PDF</div>
            <p class="text-xs text-[#0F1115]/60 mt-0.5">
              {settings.logo_url
                ? 'Menggunakan logo kustom yang diunggah.'
                : 'Menggunakan ikon tiket & soundwave bawaan SorakLive.'}
            </p>
          </div>
        </div>

        <div class="flex flex-wrap gap-2">
          <label class="inline-flex items-center gap-1.5 px-4 py-2 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-bold cursor-pointer">
            <Upload class="w-3.5 h-3.5" />
            <span>{logoBusy ? 'Mengunggah...' : 'Ganti Logo'}</span>
            <input type="file" accept=".png,.jpg,.jpeg,.webp,.svg" class="hidden" onchange={uploadLogo} />
          </label>
          {#if settings.logo_url}
            <button
              type="button"
              disabled={logoBusy}
              onclick={restoreDefaultLogo}
              class="inline-flex items-center gap-1.5 px-4 py-2 rounded-full border border-[#DFD8CA] text-xs font-bold cursor-pointer"
            >
              <RotateCcw class="w-3.5 h-3.5" />
              <span>Hapus & Pakai Default</span>
            </button>
          {/if}
        </div>
      </div>

      <label class="flex items-center gap-2.5 rounded-2xl bg-[#FAF8F4] border border-[#E6E1D6] p-3.5 text-xs font-bold cursor-pointer">
        <input
          type="checkbox"
          checked={settings.logo_in_docs}
          onchange={(e) => toggleLogoInDocs(e.currentTarget.checked)}
        />
        <span>Tampilkan logo di semua dokumen cetak & PDF (Invoice, E-Ticket Pass, Manifest Gate & Laporan Keuangan)</span>
      </label>
    </div>

    <!-- Main Settings Form -->
    <form onsubmit={saveSettings} class="rounded-3xl bg-white border border-[#DFD8CA] p-6 space-y-6">
      <div class="grid md:grid-cols-2 gap-4 text-xs">
        <div>
          <label class="block font-bold mb-1" for="s-name">Nama Platform / Promotor</label>
          <input id="s-name" type="text" required bind:value={settings.company_name} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        </div>
        <div>
          <label class="block font-bold mb-1" for="s-tag">Tagline</label>
          <input id="s-tag" type="text" bind:value={settings.tagline} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        </div>
        <div class="md:col-span-2">
          <label class="block font-bold mb-1" for="s-desc">Deskripsi Singkat</label>
          <textarea id="s-desc" rows="2" bind:value={settings.description} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]"></textarea>
        </div>
        <div>
          <label class="block font-bold mb-1" for="s-city">Kota Pusat</label>
          <input id="s-city" type="text" bind:value={settings.city} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        </div>
        <div>
          <label class="block font-bold mb-1" for="s-addr">Alamat Kantor</label>
          <input id="s-addr" type="text" bind:value={settings.address} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        </div>
        <div>
          <label class="block font-bold mb-1" for="s-wa">WhatsApp Box Office</label>
          <input id="s-wa" type="text" bind:value={settings.whatsapp} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        </div>
        <div>
          <label class="block font-bold mb-1" for="s-em">Email Support</label>
          <input id="s-em" type="email" bind:value={settings.email} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        </div>
      </div>

      <div class="pt-4 border-t border-[#EFECE4] grid md:grid-cols-3 gap-4 text-xs">
        <div>
          <label class="block font-bold mb-1" for="s-bank">Nama Bank Penerima</label>
          <input id="s-bank" type="text" bind:value={settings.bank_name} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        </div>
        <div>
          <label class="block font-bold mb-1" for="s-rek">Nomor Rekening</label>
          <input id="s-rek" type="text" bind:value={settings.bank_account_number} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] font-mono" />
        </div>
        <div>
          <label class="block font-bold mb-1" for="s-hold">Atas Nama Rekening</label>
          <input id="s-hold" type="text" bind:value={settings.bank_account_holder} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        </div>
      </div>

      <div class="pt-4 border-t border-[#EFECE4] grid sm:grid-cols-2 md:grid-cols-4 gap-4 text-xs">
        <div>
          <label class="block font-bold mb-1" for="s-opref">Prefix Order</label>
          <input id="s-opref" type="text" bind:value={settings.order_prefix} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] font-mono uppercase" />
        </div>
        <div>
          <label class="block font-bold mb-1" for="s-tpref">Prefix Tiket</label>
          <input id="s-tpref" type="text" bind:value={settings.ticket_prefix} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] font-mono uppercase" />
        </div>
        <div>
          <label class="block font-bold mb-1" for="s-fee">Fee Layanan (%)</label>
          <input id="s-fee" type="number" min="0" max="25" bind:value={settings.service_fee_percent} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        </div>
        <div class="flex items-end pb-2">
          <label class="flex items-center gap-2 font-bold">
            <input type="checkbox" bind:checked={settings.auto_approve_free} />
            <span>Auto-Approve Tiket Gratis</span>
          </label>
        </div>
      </div>

      <div class="flex justify-end">
        <button
          type="submit"
          disabled={saving}
          class="inline-flex items-center gap-2 px-6 py-2.5 rounded-full bg-[#FF4D2D] hover:bg-[#E53E20] text-white text-xs font-bold cursor-pointer"
        >
          <Save class="w-4 h-4" />
          <span>{saving ? 'Menyimpan...' : 'Simpan Pengaturan'}</span>
        </button>
      </div>
    </form>

    <!-- Staff & Gate Officers -->
    {#if users.length > 0}
      <div class="rounded-3xl bg-white border border-[#DFD8CA] p-6 space-y-4">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2 font-bold text-base">
            <Users class="w-4 h-4 text-[#FF4D2D]" />
            <span>Tim Box Office & Petugas Gate</span>
          </div>
          <button
            type="button"
            onclick={openNewStaff}
            class="inline-flex items-center gap-1 px-3.5 py-1.5 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-bold cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>Tambah Staf</span>
          </button>
        </div>

        <div class="grid sm:grid-cols-2 lg:grid-cols-3 gap-3 text-xs">
          {#each users as u}
            <div class="rounded-2xl bg-[#FAF8F4] border border-[#E6E1D6] p-3.5 space-y-1">
              <div class="flex items-start justify-between gap-2">
                <div class="font-bold truncate">{u.name}</div>
                <button
                  type="button"
                  onclick={() => openEditStaff(u)}
                  class="text-[11px] font-bold text-[#FF4D2D] shrink-0 cursor-pointer"
                >
                  Edit
                </button>
              </div>
              <div class="font-mono text-[11px] text-[#0F1115]/65">{u.email}</div>
              <div class="flex items-center justify-between pt-1">
                <span class="px-2 py-0.5 rounded-full bg-[#0F1115] text-[#C8F65E] font-mono text-[10px] font-bold uppercase">{u.role}</span>
                <span class="text-[#0F1115]/60">{u.gate_assignment || '-'}</span>
              </div>
            </div>
          {/each}
        </div>
      </div>
    {/if}
  {/if}
</div>

{#if showUserModal}
  <div class="fixed inset-0 z-50 bg-black/65 backdrop-blur-xs flex items-end sm:items-center justify-center p-0 sm:p-4">
    <form onsubmit={createStaff} class="max-w-md w-full rounded-t-3xl sm:rounded-3xl bg-white p-5 sm:p-6 pb-[max(1.5rem,env(safe-area-inset-bottom))] space-y-4 shadow-2xl text-xs">
      <div class="w-10 h-1 rounded-full bg-slate-300 mx-auto sm:hidden"></div>
      <div class="flex items-center justify-between border-b border-[#EFECE4] pb-3">
        <h2 class="text-base font-extrabold">{editingUserId ? 'Edit Staf & Penugasan Gate' : 'Tambah Petugas Gate / Admin'}</h2>
        <button type="button" onclick={() => (showUserModal = false)} class="p-1 cursor-pointer"><X class="w-5 h-5" /></button>
      </div>
      <input type="text" required bind:value={uName} placeholder="Nama Lengkap" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
      <input type="email" required disabled={Boolean(editingUserId)} bind:value={uEmail} placeholder="Email" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] disabled:bg-slate-100" />
      <select bind:value={uRole} class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] bg-white">
        <option value="petugas_gate">Petugas Gate Scanner</option>
        <option value="admin_event">Admin Event</option>
        <option value="kasir">Kasir & Verifikasi Bayar</option>
        <option value="owner">Owner</option>
      </select>
      <input type="text" bind:value={uGate} placeholder="Tugas Gate (mis: Gate VIP Barat)" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
      <input
        type="password"
        required={!editingUserId}
        minlength={editingUserId ? undefined : 6}
        bind:value={uPassword}
        placeholder={editingUserId ? 'Kata sandi baru (kosongkan jika tetap)' : 'Kata Sandi (min. 6 karakter)'}
        class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]"
      />
      {#if uError}<div class="text-rose-600 font-semibold">{uError}</div>{/if}
      <div class="flex justify-end gap-2">
        <button type="button" onclick={() => (showUserModal = false)} class="px-4 py-2 rounded-full border border-[#DFD8CA] font-bold">Batal</button>
        <button type="submit" class="px-5 py-2 rounded-full bg-[#FF4D2D] text-white font-bold">Simpan Staf</button>
      </div>
    </form>
  </div>
{/if}
