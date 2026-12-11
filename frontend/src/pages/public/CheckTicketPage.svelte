<script lang="ts">
  import { onMount } from 'svelte';
  import {
    Search,
    Upload,
    FileDown,
    QrCode,
    CheckCircle2,
    Clock,
    AlertTriangle,
    CreditCard,
    Ticket,
    Copy,
    Check,
  } from '@lucide/svelte';
  import { api, ApiError, type CompanySetting, type Order } from '../../lib/api';
  import {
    formatDateTimeID,
    formatIDRStrict,
    orderStatusLabel,
    ticketStatusLabel,
  } from '../../lib/format';
  import { router } from '../../lib/router.svelte';
  import TicketQrSvg from '../../components/TicketQrSvg.svelte';
  import BarcodeSvg from '../../components/BarcodeSvg.svelte';

  let { profile }: { profile: CompanySetting | null } = $props();

  let query = $state('');
  let loading = $state(false);
  let errorMsg = $state('');
  let order = $state<Order | null>(null);
  let matches = $state<Order[]>([]);
  let setting = $state<CompanySetting | null>(null);
  let sampleCodes = $state<{ code: string; status: string }[]>([]);

  let proofFile = $state<File | null>(null);
  let paymentNote = $state('');
  let uploading = $state(false);
  let uploadSuccess = $state('');
  let uploadError = $state('');
  let copiedCode = $state('');

  const activePaymentInfo = $derived(setting || profile);

  let lastLoadedKey = '';
  $effect(() => {
    const params = new URLSearchParams(router.search);
    const qCode = params.get('code');
    const pathCode = router.path.startsWith('/cek-tiket/')
      ? decodeURIComponent(router.path.slice('/cek-tiket/'.length)).replace(/\/+$/, '')
      : '';
    const code = qCode || pathCode;
    const key = `${router.path}${router.search}`;
    if (code && key !== lastLoadedKey) {
      lastLoadedKey = key;
      query = code;
      fetchOrderByCode(code);
    }
  });

  onMount(async () => {
    try {
      const prof = await api.get<{ sample_codes?: { code: string; status: string }[] }>('/api/public/profile');
      sampleCodes = prof.sample_codes || [];
    } catch {
      // ignore
    }
  });

  async function fetchOrderByCode(code: string) {
    loading = true;
    errorMsg = '';
    matches = [];
    try {
      const res = await api.get<{ order: Order; payment?: CompanySetting }>(
        `/api/public/orders/${encodeURIComponent(code.trim())}`
      );
      order = res.order;
      if (res.payment) setting = res.payment;
    } catch (e: any) {
      order = null;
      errorMsg = e instanceof ApiError ? e.message : 'Kode pesanan tidak ditemukan.';
    } finally {
      loading = false;
    }
  }

  async function runLookup(raw: string) {
    const q = raw.trim();
    if (!q) return;
    query = q;
    uploadSuccess = '';
    uploadError = '';
    loading = true;
    errorMsg = '';
    try {
      const res = await api.get<{ orders: Order[] }>(`/api/public/orders?q=${encodeURIComponent(q)}`);
      matches = res.orders || [];
      order = matches[0] || null;
    } catch (err: any) {
      order = null;
      matches = [];
      errorMsg = err instanceof ApiError ? err.message : 'Pesanan tidak ditemukan.';
    } finally {
      loading = false;
    }
  }

  async function handleSearch(e: Event) {
    e.preventDefault();
    await runLookup(query);
  }

  async function handleUploadPayment(e: Event) {
    e.preventDefault();
    if (!order) return;
    if (!proofFile && !paymentNote.trim()) {
      uploadError = 'Pilih file bukti transfer atau isi catatan referensi transfer.';
      return;
    }
    uploading = true;
    uploadError = '';
    uploadSuccess = '';
    try {
      let res: { order: Order; message: string };
      if (proofFile) {
        res = await api.upload<{ order: Order; message: string }>(
          `/api/public/orders/${encodeURIComponent(order.order_code)}/payment`,
          proofFile,
          { payment_note: paymentNote.trim() }
        );
      } else {
        const fd = new FormData();
        fd.append('payment_note', paymentNote.trim());
        const r = await fetch(`/api/public/orders/${encodeURIComponent(order.order_code)}/payment`, {
          method: 'POST',
          credentials: 'same-origin',
          body: fd,
        });
        const data = await r.json();
        if (!r.ok) throw new ApiError(r.status, data?.message || 'Gagal mengirim konfirmasi.');
        res = data;
      }
      order = res.order;
      uploadSuccess = res.message;
      proofFile = null;
      paymentNote = '';
    } catch (err: any) {
      uploadError = err instanceof ApiError ? err.message : 'Gagal mengunggah bukti pembayaran.';
    } finally {
      uploading = false;
    }
  }

  function copyToken(tok: string) {
    navigator.clipboard?.writeText(tok);
    copiedCode = tok;
    setTimeout(() => (copiedCode = ''), 1600);
  }
</script>

<section class="max-w-5xl mx-auto px-4 sm:px-6 py-10 sm:py-14 space-y-8">
  <div class="space-y-3 text-center max-w-2xl mx-auto">
    <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-[#0F1115] text-[#C8F65E] font-mono text-[11px] font-bold uppercase">
      <QrCode class="w-3.5 h-3.5" />
      <span>Portal E-Ticket & Pembayaran</span>
    </div>
    <h1 class="text-3xl sm:text-4xl font-extrabold tracking-tight text-[#0F1115]">
      Cek Status Tiket & Konfirmasi Transfer
    </h1>
    <p class="text-sm text-[#0F1115]/65">
      Masukkan kode booking (contoh: <span class="font-mono font-bold text-[#0F1115]">{sampleCodes[0]?.code || 'SRK-260101'}</span>), kode tiket, email, atau nomor HP Anda.
    </p>
  </div>

  <form onsubmit={handleSearch} class="max-w-xl mx-auto space-y-3">
    <div class="flex gap-2">
      <div class="relative flex-1">
        <Search class="w-4 h-4 text-[#0F1115]/45 absolute left-4 top-1/2 -translate-y-1/2" />
        <input
          type="text"
          bind:value={query}
          placeholder="Kode Booking / Kode Tiket / Email / No. HP..."
          class="w-full pl-11 pr-4 py-3 rounded-full bg-white border border-[#DFD8CA] text-sm font-medium focus:outline-none focus:border-[#0F1115]"
        />
      </div>
      <button
        type="submit"
        disabled={loading}
        class="px-6 py-3 rounded-full bg-[#FF4D2D] hover:bg-[#E53E20] text-white text-sm font-bold cursor-pointer shrink-0"
      >
        {loading ? 'Mencari...' : 'Lacak'}
      </button>
    </div>

    {#if sampleCodes.length > 0}
      <div class="flex flex-wrap items-center justify-center gap-2 text-xs text-[#0F1115]/60">
        <span>Coba kode demo:</span>
        {#each sampleCodes as s}
          <button
            type="button"
            onclick={() => runLookup(s.code)}
            class="px-3 py-1 rounded-full bg-white hover:bg-[#0F1115] hover:text-[#C8F65E] border border-[#DFD8CA] font-mono text-[11px] font-bold text-[#0F1115] cursor-pointer transition-colors"
          >
            {s.code}
          </button>
        {/each}
      </div>
    {/if}
  </form>

  {#if matches.length > 1}
    <div class="flex flex-wrap items-center justify-center gap-2">
      {#each matches as m}
        <button
          type="button"
          onclick={() => (order = m)}
          class="px-3.5 py-1.5 rounded-full text-xs font-mono font-bold border cursor-pointer {order?.id === m.id
            ? 'bg-[#0F1115] border-[#0F1115] text-[#C8F65E]'
            : 'bg-white border-[#DFD8CA] text-[#0F1115]'}"
        >
          {m.order_code} · {m.event_title}
        </button>
      {/each}
    </div>
  {/if}

  {#if errorMsg}
    <div class="max-w-xl mx-auto rounded-2xl bg-rose-50 border border-rose-200 p-4 text-sm text-rose-700 text-center">
      {errorMsg}
    </div>
  {/if}

  {#if order}
    {@const st = orderStatusLabel(order.status)}
    <div class="rounded-3xl bg-white border border-[#DFD8CA] overflow-hidden shadow-md">
      <!-- Top Bar -->
      <div class="bg-[#0F1115] text-white p-5 sm:p-6 flex flex-wrap items-center justify-between gap-4">
        <div class="space-y-1">
          <div class="flex items-center gap-2.5 flex-wrap">
            <span class="font-mono text-sm font-bold text-[#C8F65E]">{order.order_code}</span>
            <span class={`px-2.5 py-0.5 rounded-full text-[11px] font-bold border ${st.tone}`}>
              {st.text}
            </span>
          </div>
          <h2 class="text-xl sm:text-2xl font-extrabold">{order.event_title}</h2>
          <div class="text-xs text-white/70">
            {formatDateTimeID(order.event_start_at)} · {order.venue_name}
          </div>
        </div>

        <div class="flex flex-wrap gap-2">
          <a
            href={`/api/public/orders/${encodeURIComponent(order.order_code)}/invoice.pdf`}
            target="_blank"
            class="inline-flex items-center gap-1.5 px-4 py-2 rounded-full bg-white/10 hover:bg-white/20 text-white text-xs font-bold"
          >
            <FileDown class="w-3.5 h-3.5" />
            <span>Invoice PDF</span>
          </a>
          {#if order.status === 'paid'}
            <a
              href={`/api/public/orders/${encodeURIComponent(order.order_code)}/eticket.pdf`}
              target="_blank"
              class="inline-flex items-center gap-1.5 px-4 py-2 rounded-full bg-[#C8F65E] hover:bg-white text-[#0F1115] text-xs font-bold"
            >
              <FileDown class="w-3.5 h-3.5" />
              <span>Download E-Ticket PDF</span>
            </a>
          {/if}
        </div>
      </div>

      <div class="p-5 sm:p-6 space-y-6">
        <!-- Payment Section if not yet paid -->
        {#if order.status === 'pending_payment'}
          <div class="rounded-2xl bg-[#FFF6F3] border border-[#FF4D2D]/35 p-5 grid md:grid-cols-12 gap-6">
            <div class="md:col-span-5 space-y-3">
              <div class="inline-flex items-center gap-1.5 font-mono text-[11px] uppercase tracking-wider text-[#FF4D2D] font-bold">
                <CreditCard class="w-3.5 h-3.5" />
                <span>Instruksi Pembayaran</span>
              </div>
              <div class="text-2xl font-mono font-extrabold text-[#0F1115]">
                {formatIDRStrict(order.total_amount)}
              </div>
              <div class="rounded-xl bg-white border border-[#E6E1D6] p-3.5 text-xs space-y-1">
                <div class="font-bold text-[#0F1115]">{activePaymentInfo?.bank_name || 'Bank Mandiri'}</div>
                <div class="font-mono text-sm font-extrabold text-[#FF4D2D]">
                  {activePaymentInfo?.bank_account_number || '122-00-9881726-4'}
                </div>
                <div class="text-[#0F1115]/70">
                  a.n. {activePaymentInfo?.bank_account_holder || 'PT Sorak Kreasi Nusantara'}
                </div>
              </div>
              <p class="text-xs text-[#0F1115]/65">
                E-Ticket QR terkunci sampai Anda mengunggah bukti transfer dan dikonfirmasi oleh admin box office.
              </p>
            </div>

            <form onsubmit={handleUploadPayment} class="md:col-span-7 space-y-3">
              <div class="font-bold text-sm text-[#0F1115]">Unggah Bukti Pembayaran</div>
              <label class="block rounded-2xl border-2 border-dashed border-[#DFD8CA] bg-white hover:border-[#FF4D2D] p-4 text-center cursor-pointer transition-colors">
                <Upload class="w-5 h-5 mx-auto text-[#FF4D2D] mb-1" />
                <div class="text-xs font-bold text-[#0F1115]">
                  {proofFile ? proofFile.name : 'Pilih foto struk / screenshot m-banking (JPG/PNG)'}
                </div>
                <input
                  type="file"
                  accept=".jpg,.jpeg,.png,.webp"
                  class="hidden"
                  onchange={(ev) => {
                    const input = ev.currentTarget as HTMLInputElement;
                    proofFile = input.files?.[0] || null;
                  }}
                />
              </label>
              <input
                type="text"
                bind:value={paymentNote}
                placeholder="Nama pengirim / referensi transfer (mis: BCA An. Kevin)"
                class="w-full px-3.5 py-2.5 rounded-xl bg-white border border-[#DFD8CA] text-sm"
              />
              {#if uploadError}
                <div class="text-xs text-rose-600 font-medium">{uploadError}</div>
              {/if}
              <button
                type="submit"
                disabled={uploading}
                class="w-full py-2.5 rounded-full bg-[#0F1115] hover:bg-[#FF4D2D] text-white text-xs font-bold cursor-pointer transition-colors"
              >
                {uploading ? 'Mengunggah...' : 'Kirim Konfirmasi Pembayaran'}
              </button>
            </form>
          </div>
        {:else if order.status === 'awaiting_verification'}
          <div class="rounded-2xl bg-amber-50 border border-amber-200 p-5 flex flex-wrap items-center justify-between gap-4">
            <div class="flex items-start gap-3">
              <Clock class="w-5 h-5 text-amber-600 shrink-0 mt-0.5" />
              <div>
                <div class="font-bold text-sm text-amber-900">
                  Bukti Pembayaran Diterima — Menunggu Verifikasi Admin
                </div>
                <p class="text-xs text-amber-800/85 mt-0.5">
                  Catatan: {order.payment_note || 'Sedang dalam antrean pengecekan kasir.'} E-Ticket QR akan terbuka otomatis begitu pembayaran dikonfirmasi.
                </p>
              </div>
            </div>
            {#if order.payment_proof_url}
              <a
                href={order.payment_proof_url}
                target="_blank"
                class="px-3.5 py-1.5 rounded-full bg-white border border-amber-300 text-amber-900 text-xs font-bold"
              >
                Lihat Bukti
              </a>
            {/if}
          </div>
        {:else if order.status === 'cancelled'}
          <div class="rounded-2xl bg-rose-50 border border-rose-200 p-4 flex items-center gap-3 text-rose-700 text-sm">
            <AlertTriangle class="w-5 h-5 shrink-0" />
            <span>Pesanan ini telah dibatalkan: {order.notes || 'Tidak berlaku lagi'}.</span>
          </div>
        {:else if order.status === 'paid'}
          <div class="rounded-2xl bg-emerald-50 border border-emerald-200 p-4 flex flex-wrap items-center justify-between gap-3">
            <div class="flex items-center gap-2.5 text-emerald-800 text-sm font-bold">
              <CheckCircle2 class="w-5 h-5 text-emerald-600" />
              <span>Pembayaran Terkonfirmasi Lunas! Tunjukkan QR Code pass di bawah saat masuk gate.</span>
            </div>
            {#if uploadSuccess}
              <span class="text-xs font-semibold text-emerald-700">{uploadSuccess}</span>
            {/if}
          </div>
        {/if}

        <!-- Individual Tickets / Passes -->
        <div class="space-y-3">
          <div class="flex items-center justify-between">
            <h3 class="font-bold text-base text-[#0F1115] flex items-center gap-2">
              <Ticket class="w-4 h-4 text-[#FF4D2D]" />
              <span>Daftar Pass & QR Gate ({(order.tickets || []).length} Tiket)</span>
            </h3>
            <span class="text-xs text-[#0F1115]/60">Pembeli: {order.buyer_name}</span>
          </div>

          <div class="grid md:grid-cols-2 gap-4">
            {#each order.tickets || [] as t}
              {@const tst = ticketStatusLabel(t.status)}
              <div class="rounded-2xl border border-[#DFD8CA] bg-[#FAF8F4] p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
                <div class="space-y-2 min-w-0 flex-1 w-full">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span class={`px-2 py-0.5 rounded-full text-[10px] font-bold border ${tst.tone}`}>
                      {tst.text}
                    </span>
                    {#if t.seat_code}
                      <span class="px-2 py-0.5 rounded-full bg-[#0F1115] text-[#C8F65E] font-mono text-[10px] font-bold">
                        KURSI {t.seat_code}
                      </span>
                    {/if}
                  </div>
                  <div>
                    <div class="font-bold text-sm text-[#0F1115] truncate">{t.holder_name}</div>
                    <div class="text-xs font-semibold text-[#FF4D2D]">{t.tier_name}</div>
                  </div>
                  <div class="font-mono text-xs text-[#0F1115]/75">{t.ticket_code}</div>

                  {#if order.status === 'paid'}
                    <div class="pt-1">
                      <BarcodeSvg value={t.ticket_code} height={28} />
                    </div>
                    <button
                      type="button"
                      onclick={() => copyToken(t.qr_token)}
                      class="inline-flex items-center gap-1 text-[11px] font-mono text-[#0F1115]/65 hover:text-[#FF4D2D] cursor-pointer"
                    >
                      {#if copiedCode === t.qr_token}
                        <Check class="w-3 h-3 text-emerald-600" />
                        <span>Token disalin</span>
                      {:else}
                        <Copy class="w-3 h-3" />
                        <span>{t.qr_token}</span>
                      {/if}
                    </button>
                  {:else}
                    <div class="text-[11px] text-[#0F1115]/55 italic">
                      Barcode & QR Gate terbit setelah lunas
                    </div>
                  {/if}

                  {#if t.checked_in_at}
                    <div class="text-[11px] font-mono text-emerald-800 bg-emerald-100 px-2 py-1 rounded-lg">
                      Masuk via {t.checked_in_gate} · {formatDateTimeID(t.checked_in_at)}
                    </div>
                  {/if}
                </div>

                {#if order.status === 'paid'}
                  <div class="shrink-0">
                    <TicketQrSvg value={t.qr_token} size={114} />
                  </div>
                {:else}
                  <div class="w-24 h-24 rounded-xl border-2 border-dashed border-[#DFD8CA] bg-white/60 flex items-center justify-center text-center p-2 text-[10px] font-mono text-[#0F1115]/45 shrink-0">
                    QR TERKUNCI
                  </div>
                {/if}
              </div>
            {/each}
          </div>
        </div>
      </div>
    </div>
  {/if}
</section>
