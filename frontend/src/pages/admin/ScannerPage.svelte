<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { Html5Qrcode } from 'html5-qrcode';
  import {
    Camera,
    CameraOff,
    ScanLine,
    CheckCircle2,
    ShieldAlert,
    XCircle,
    FileDown,
    Search,
    RefreshCw,
    Ticket,
    Sparkles,
  } from '@lucide/svelte';
  import {
    api,
    type EventItem,
    type GateScanLog,
    type GateScanResponse,
    type TicketPass,
    type User,
  } from '../../lib/api';
  import { formatDateTimeID, ticketStatusLabel } from '../../lib/format';

  let { user }: { user?: User | null } = $props();

  let events = $state<EventItem[]>([]);
  let selectedEventId = $state<number>(0);
  let gateName = $state('Gate Utama A');
  let manualCode = $state('');
  let scanning = $state(false);
  let cameraActive = $state(false);
  let cameraError = $state('');

  let lastResult = $state<GateScanResponse | null>(null);
  let logs = $state<GateScanLog[]>([]);
  let tickets = $state<TicketPass[]>([]);
  let ticketSearch = $state('');
  let activeTab = $state<'logs' | 'tickets'>('logs');

  let scannerInstance: Html5Qrcode | null = null;
  let lastScannedKey = '';
  let lastScannedAt = 0;

  const selectedEvent = $derived(events.find((e) => e.id === selectedEventId) || null);
  const gateChoices = $derived.by(() => {
    const base = new Set<string>(['Gate Utama A', 'Gate VIP Barat', 'Gate Timur B', 'Main Hall Registration']);
    if (user?.gate_assignment && user.gate_assignment !== 'Semua Gate') {
      base.add(user.gate_assignment);
    }
    if (selectedEvent?.gates_json) {
      try {
        const parsed = JSON.parse(selectedEvent.gates_json);
        if (Array.isArray(parsed)) {
          for (const g of parsed) {
            if (typeof g === 'string' && g.trim()) base.add(g.trim());
          }
        }
      } catch {
        // ignore
      }
    }
    return Array.from(base);
  });

  onMount(async () => {
    if (user?.gate_assignment && user.gate_assignment !== 'Semua Gate') {
      gateName = user.gate_assignment;
    }
    const evRes = await api.get<{ events: EventItem[] }>('/api/admin/events');
    events = evRes.events || [];
    await refreshScannerData();
  });

  onDestroy(() => {
    stopCamera();
  });

  async function refreshScannerData() {
    const q = selectedEventId > 0 ? `?event_id=${selectedEventId}` : '';
    const [lRes, tRes] = await Promise.all([
      api.get<{ logs: GateScanLog[] }>(`/api/admin/scanner/logs${q}`),
      api.get<{ tickets: TicketPass[] }>(`/api/admin/scanner/tickets${q}`),
    ]);
    logs = lRes.logs || [];
    tickets = tRes.tickets || [];
  }

  function playBeep(good: boolean) {
    try {
      const ctx = new (window.AudioContext || (window as any).webkitAudioContext)();
      const osc = ctx.createOscillator();
      const gain = ctx.createGain();
      osc.type = good ? 'sine' : 'sawtooth';
      osc.frequency.value = good ? 880 : 220;
      gain.gain.value = 0.08;
      osc.connect(gain);
      gain.connect(ctx.destination);
      osc.start();
      setTimeout(() => {
        osc.stop();
        ctx.close();
      }, good ? 140 : 320);
    } catch {
      // audio optional
    }
  }

  async function processCode(code: string) {
    const clean = code.trim();
    if (!clean || scanning) return;
    scanning = true;
    try {
      const res = await fetch('/api/admin/scanner/scan', {
        method: 'POST',
        credentials: 'same-origin',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
        body: JSON.stringify({
          code: clean,
          gate_name: gateName.trim() || 'Gate Utama A',
          event_id: selectedEventId,
        }),
      });
      const data: GateScanResponse = await res.json();
      lastResult = data;
      playBeep(data.result === 'valid');
      manualCode = '';
      await refreshScannerData();
    } catch {
      lastResult = { result: 'invalid', message: 'Koneksi ke server gate gagal.' };
    } finally {
      scanning = false;
    }
  }

  async function startCamera() {
    cameraError = '';
    if (cameraActive) return;
    try {
      const html5Qr = new Html5Qrcode('sorak-qr-reader');
      scannerInstance = html5Qr;
      await html5Qr.start(
        { facingMode: 'environment' },
        { fps: 10, qrbox: { width: 220, height: 220 } },
        (decodedText) => {
          const now = Date.now();
          if (decodedText === lastScannedKey && now - lastScannedAt < 2500) return;
          lastScannedKey = decodedText;
          lastScannedAt = now;
          processCode(decodedText);
        },
        () => {}
      );
      cameraActive = true;
    } catch (e: any) {
      cameraError = e?.message || 'Kamera tidak tersedia atau izin kamera ditolak browser. Gunakan input manual / barcode USB.';
      cameraActive = false;
    }
  }

  async function stopCamera() {
    if (scannerInstance && cameraActive) {
      try {
        await scannerInstance.stop();
        await scannerInstance.clear();
      } catch {
        // ignore
      }
    }
    cameraActive = false;
  }

  const filteredTickets = $derived.by(() => {
    const q = ticketSearch.trim().toLowerCase();
    if (!q) return tickets;
    return tickets.filter((t) =>
      `${t.ticket_code} ${t.qr_token} ${t.holder_name} ${t.order_code} ${t.seat_code}`.toLowerCase().includes(q)
    );
  });

  const gateStats = $derived.by(() => {
    const active = tickets.filter((t) => t.status === 'active' || t.status === 'checked_in').length;
    const checked = tickets.filter((t) => t.status === 'checked_in').length;
    const byGate = new Map<string, number>();
    for (const t of tickets) {
      if (t.status === 'checked_in' && t.checked_in_gate) {
        byGate.set(t.checked_in_gate, (byGate.get(t.checked_in_gate) || 0) + 1);
      }
    }
    return {
      active,
      checked,
      waiting: Math.max(0, active - checked),
      byGate: Array.from(byGate.entries()),
    };
  });

  const manifestEventId = $derived(selectedEventId > 0 ? selectedEventId : events[0]?.id || 0);

  function resultBadgeClass(res: string): string {
    switch (res) {
      case 'valid':
        return 'bg-emerald-100 text-emerald-800 border-emerald-200';
      case 'already_checked_in':
        return 'bg-amber-100 text-amber-900 border-amber-300';
      case 'unpaid':
        return 'bg-orange-100 text-orange-800 border-orange-200';
      default:
        return 'bg-rose-100 text-rose-800 border-rose-200';
    }
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D2D] font-bold">
        Live Gate Check-In Console
      </div>
      <h1 class="text-2xl sm:text-3xl font-extrabold tracking-tight text-[#0F1115]">
        Scanner Tiket QR & Anti Double-Scan
      </h1>
    </div>

    <div class="flex flex-wrap items-center gap-2">
      {#if manifestEventId > 0}
        <a
          href={`/api/admin/events/${manifestEventId}/manifest.pdf`}
          target="_blank"
          class="inline-flex items-center gap-1.5 px-4 py-2 rounded-full bg-white border border-[#DFD8CA] hover:border-[#0F1115] text-xs font-bold"
        >
          <FileDown class="w-3.5 h-3.5 text-[#FF4D2D]" />
          <span>Manifest Hadir PDF</span>
        </a>
      {/if}
      <button
        type="button"
        onclick={refreshScannerData}
        class="inline-flex items-center gap-1.5 px-4 py-2 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-bold cursor-pointer"
      >
        <RefreshCw class="w-3.5 h-3.5" />
        <span>Refresh</span>
      </button>
    </div>
  </div>

  <!-- Live Gate Occupancy Strip -->
  <div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
    <div class="rounded-2xl bg-white border border-[#DFD8CA] px-4 py-3">
      <div class="font-mono text-[10px] uppercase text-[#0F1115]/55">Pass Lunas</div>
      <div class="text-xl font-mono font-extrabold text-[#0F1115] mt-0.5">{gateStats.active}</div>
    </div>
    <div class="rounded-2xl bg-[#0F1115] text-white px-4 py-3">
      <div class="font-mono text-[10px] uppercase text-[#C8F65E]">Sudah Masuk Gate</div>
      <div class="text-xl font-mono font-extrabold text-[#C8F65E] mt-0.5">{gateStats.checked}</div>
    </div>
    <div class="rounded-2xl bg-white border border-[#DFD8CA] px-4 py-3">
      <div class="font-mono text-[10px] uppercase text-[#0F1115]/55">Belum Check-In</div>
      <div class="text-xl font-mono font-extrabold text-[#FF4D2D] mt-0.5">{gateStats.waiting}</div>
    </div>
    <div class="rounded-2xl bg-white border border-[#DFD8CA] px-4 py-3 col-span-2 lg:col-span-1">
      <div class="font-mono text-[10px] uppercase text-[#0F1115]/55">Distribusi per Gate</div>
      <div class="flex flex-wrap gap-1 mt-1">
        {#each gateStats.byGate as [gName, cnt]}
          <span class="px-2 py-0.5 rounded-full bg-[#FAF8F4] border border-[#E6E1D6] font-mono text-[10px] font-bold">
            {gName}: {cnt}
          </span>
        {:else}
          <span class="text-xs text-[#0F1115]/45">Belum ada check-in</span>
        {/each}
      </div>
    </div>
  </div>

  <!-- Gate Configuration Row -->
  <div class="rounded-2xl bg-white border border-[#DFD8CA] p-4 sm:p-5 grid md:grid-cols-12 gap-4 items-end">
    <div class="md:col-span-5 space-y-1">
      <label class="block text-xs font-bold text-[#0F1115]/70" for="scan-event">Filter Event Gate</label>
      <select
        id="scan-event"
        bind:value={selectedEventId}
        onchange={refreshScannerData}
        class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] bg-white text-sm font-semibold"
      >
        <option value={0}>Semua Event Aktif (Auto Detect)</option>
        {#each events as ev}
          <option value={ev.id}>{ev.title}</option>
        {/each}
      </select>
    </div>

    <div class="md:col-span-4 space-y-1">
      <label class="block text-xs font-bold text-[#0F1115]/70" for="scan-gate">Lokasi Gate Petugas</label>
      <select
        id="scan-gate"
        bind:value={gateName}
        class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] bg-white text-sm font-semibold"
      >
        {#each gateChoices as g}
          <option value={g}>{g}</option>
        {/each}
      </select>
    </div>

    <div class="md:col-span-3 flex gap-2">
      {#if !cameraActive}
        <button
          type="button"
          onclick={startCamera}
          class="w-full py-2.5 px-4 rounded-xl bg-[#FF4D2D] hover:bg-[#E53E20] text-white text-xs font-bold flex items-center justify-center gap-1.5 cursor-pointer"
        >
          <Camera class="w-4 h-4" />
          <span>Buka Kamera QR</span>
        </button>
      {:else}
        <button
          type="button"
          onclick={stopCamera}
          class="w-full py-2.5 px-4 rounded-xl bg-[#0F1115] text-white text-xs font-bold flex items-center justify-center gap-1.5 cursor-pointer"
        >
          <CameraOff class="w-4 h-4 text-[#FF4D2D]" />
          <span>Matikan Kamera</span>
        </button>
      {/if}
    </div>
  </div>

  <!-- Scanner + Live Validation Result -->
  <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
    <!-- Left: Camera + Manual Input -->
    <div class="lg:col-span-6 min-w-0 rounded-3xl bg-white border border-[#DFD8CA] p-5 space-y-4">
      <div id="sorak-qr-reader" class="rounded-2xl overflow-hidden bg-[#0F1115] min-h-[210px] flex items-center justify-center">
        {#if !cameraActive}
          <div class="p-6 text-center text-white/60 space-y-2">
            <ScanLine class="w-10 h-10 mx-auto text-[#C8F65E]" />
            <div class="text-xs font-mono">KAMERA SIAP DIAKTIFKAN ATAU GUNAKAN INPUT MANUAL / BARCODE USB</div>
          </div>
        {/if}
      </div>

      {#if cameraError}
        <div class="rounded-xl bg-amber-50 border border-amber-200 p-3 text-xs text-amber-800">
          {cameraError}
        </div>
      {/if}

      <form
        onsubmit={(e) => {
          e.preventDefault();
          processCode(manualCode);
        }}
        class="flex gap-2"
      >
        <input
          type="text"
          bind:value={manualCode}
          placeholder="Tempel Token QR (SRKQR-...) atau Kode Tiket (TIX-...)"
          class="flex-1 px-3.5 py-2.5 rounded-xl border border-[#DFD8CA] font-mono text-xs uppercase focus:outline-none focus:border-[#0F1115]"
        />
        <button
          type="submit"
          disabled={scanning || !manualCode.trim()}
          class="px-5 py-2.5 rounded-xl bg-[#0F1115] text-[#C8F65E] text-xs font-bold cursor-pointer disabled:opacity-40"
        >
          {scanning ? '...' : 'Validasi'}
        </button>
      </form>

      <!-- Quick Demo Tokens for instant verification -->
      <div class="rounded-2xl bg-[#FAF8F4] border border-[#E6E1D6] p-3 space-y-2">
        <div class="flex items-center gap-1.5 font-mono text-[10px] uppercase tracking-wider text-[#0F1115]/60 font-bold">
          <Sparkles class="w-3 h-3 text-[#FF4D2D]" />
          <span>Simulasi Cepat Gate (Klik untuk Tes)</span>
        </div>
        <div class="flex flex-wrap gap-1.5">
          <button
            type="button"
            onclick={() => processCode('SRKQR-FEST-8812B-READY')}
            class="px-2.5 py-1 rounded-lg bg-emerald-100 hover:bg-emerald-200 text-emerald-900 font-mono text-[11px] font-bold cursor-pointer"
          >
            Pass Aktif: FEST-8812B
          </button>
          <button
            type="button"
            onclick={() => processCode('SRKQR-FEST-8812A-VALID')}
            class="px-2.5 py-1 rounded-lg bg-amber-100 hover:bg-amber-200 text-amber-900 font-mono text-[11px] font-bold cursor-pointer"
          >
            Sudah Masuk (Double-Scan)
          </button>
          <button
            type="button"
            onclick={() => processCode('SRKQR-FEST-5510A-PEND')}
            class="px-2.5 py-1 rounded-lg bg-orange-100 hover:bg-orange-200 text-orange-900 font-mono text-[11px] font-bold cursor-pointer"
          >
            Belum Bayar
          </button>
        </div>
      </div>
    </div>

    <!-- Right: Instant Verification Feedback Card -->
    <div class="lg:col-span-6 min-w-0">
      {#if !lastResult}
        <div class="rounded-3xl bg-[#0F1115] text-white p-8 text-center space-y-3 min-h-[320px] flex flex-col items-center justify-center">
          <ScanLine class="w-12 h-12 text-[#C8F65E]" />
          <h2 class="text-xl font-extrabold">Menunggu Scan Tiket</h2>
          <p class="text-xs text-white/65 max-w-sm">
            Arahkan kamera ke QR Code E-Ticket pengunjung atau masukkan kode tiket secara manual di sisi kiri.
          </p>
        </div>
      {:else if lastResult.result === 'valid'}
        <div class="rounded-3xl bg-emerald-600 text-white p-6 sm:p-8 shadow-xl space-y-5">
          <div class="flex items-center justify-between">
            <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white text-emerald-800 text-xs font-extrabold uppercase">
              <CheckCircle2 class="w-4 h-4" />
              <span>CHECK-IN BERHASIL</span>
            </div>
            <span class="font-mono text-xs bg-black/20 px-2.5 py-1 rounded-full">{gateName}</span>
          </div>
          <div>
            <div class="text-xs font-mono uppercase text-emerald-100">Pemegang Tiket</div>
            <div class="text-2xl sm:text-3xl font-extrabold mt-0.5">{lastResult.ticket?.holder_name}</div>
          </div>
          <div class="grid grid-cols-2 gap-3 rounded-2xl bg-black/15 p-4 text-xs">
            <div>
              <div class="text-emerald-100/80 font-mono">KATEGORI</div>
              <div class="font-bold text-sm mt-0.5">{lastResult.ticket?.tier_name}</div>
            </div>
            <div>
              <div class="text-emerald-100/80 font-mono">KURSI / ZONA</div>
              <div class="font-bold text-sm mt-0.5">{lastResult.ticket?.seat_code || 'GENERAL ACCESS'}</div>
            </div>
            <div>
              <div class="text-emerald-100/80 font-mono">KODE TIKET</div>
              <div class="font-mono font-bold mt-0.5">{lastResult.ticket?.ticket_code}</div>
            </div>
            <div>
              <div class="text-emerald-100/80 font-mono">EVENT</div>
              <div class="font-bold mt-0.5 truncate">{lastResult.event?.title}</div>
            </div>
          </div>
        </div>
      {:else if lastResult.result === 'already_checked_in'}
        <div class="rounded-3xl bg-amber-500 text-[#0F1115] p-6 sm:p-8 shadow-xl space-y-4">
          <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-extrabold uppercase">
            <ShieldAlert class="w-4 h-4 text-[#FF4D2D]" />
            <span>TOLAK DOUBLE-SCAN</span>
          </div>
          <div class="text-xl font-extrabold leading-snug">{lastResult.message}</div>
          {#if lastResult.ticket}
            <div class="rounded-2xl bg-black/10 p-4 text-xs space-y-1 font-medium">
              <div>Pemegang: <strong>{lastResult.ticket.holder_name}</strong> ({lastResult.ticket.tier_name})</div>
              <div>Pertama masuk: <strong>{lastResult.ticket.checked_in_gate}</strong> · {formatDateTimeID(lastResult.ticket.checked_in_at)}</div>
            </div>
          {/if}
        </div>
      {:else}
        <div class="rounded-3xl bg-rose-600 text-white p-6 sm:p-8 shadow-xl space-y-4">
          <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white text-rose-700 text-xs font-extrabold uppercase">
            <XCircle class="w-4 h-4" />
            <span>AKSES DITOLAK ({lastResult.result.toUpperCase()})</span>
          </div>
          <div class="text-lg font-extrabold leading-snug">{lastResult.message}</div>
          {#if lastResult.ticket}
            <div class="rounded-2xl bg-black/20 p-4 text-xs space-y-1">
              <div>Tiket: {lastResult.ticket.ticket_code} · Order: {lastResult.ticket.order_code}</div>
              <div>Event: {lastResult.event?.title}</div>
            </div>
          {/if}
        </div>
      {/if}
    </div>
  </div>

  <!-- Tabs: Scan Logs & Attendance Manifest -->
  <div class="rounded-3xl bg-white border border-[#DFD8CA] overflow-hidden">
    <div class="px-5 py-4 border-b border-[#EFECE4] flex flex-wrap items-center justify-between gap-3">
      <div class="flex gap-2">
        <button
          type="button"
          onclick={() => (activeTab = 'logs')}
          class="px-4 py-1.5 rounded-full text-xs font-bold cursor-pointer {activeTab === 'logs'
            ? 'bg-[#0F1115] text-[#C8F65E]'
            : 'bg-[#FAF8F4] text-[#0F1115]/70'}"
        >
          Log Scan Gate ({logs.length})
        </button>
        <button
          type="button"
          onclick={() => (activeTab = 'tickets')}
          class="px-4 py-1.5 rounded-full text-xs font-bold cursor-pointer {activeTab === 'tickets'
            ? 'bg-[#0F1115] text-[#C8F65E]'
            : 'bg-[#FAF8F4] text-[#0F1115]/70'}"
        >
          Daftar Pass & Kehadiran ({tickets.length})
        </button>
      </div>

      {#if activeTab === 'tickets'}
        <div class="relative w-full sm:w-72">
          <Search class="w-3.5 h-3.5 text-[#0F1115]/45 absolute left-3 top-1/2 -translate-y-1/2" />
          <input
            type="text"
            bind:value={ticketSearch}
            placeholder="Cari nama, kode tiket, atau kursi..."
            class="w-full pl-9 pr-3 py-1.5 rounded-full border border-[#DFD8CA] text-xs"
          />
        </div>
      {/if}
    </div>

    {#if activeTab === 'logs'}
      <!-- Mobile Cards -->
      <div class="md:hidden divide-y divide-[#EFECE4]">
        {#each logs as log}
          <div class="p-4 space-y-1.5 text-xs">
            <div class="flex items-center justify-between gap-2">
              <span class={`px-2 py-0.5 rounded-full text-[10px] font-bold border uppercase ${resultBadgeClass(log.result)}`}>
                {log.result}
              </span>
              <span class="font-mono text-[10px] text-[#0F1115]/55">{formatDateTimeID(log.scanned_at)}</span>
            </div>
            <div class="font-bold text-[#0F1115]">{log.holder_name || log.ticket_code || log.scanned_code}</div>
            <div class="text-[11px] text-[#0F1115]/65">{log.gate_name} · {log.message}</div>
          </div>
        {:else}
          <div class="p-6 text-center text-xs text-[#0F1115]/50">Belum ada log scan pada filter ini.</div>
        {/each}
      </div>
      <!-- Desktop Table -->
      <div class="hidden md:block overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead class="bg-[#FAF8F4] font-mono uppercase text-[10px] text-[#0F1115]/60">
            <tr>
              <th class="px-4 py-3">Waktu</th>
              <th class="px-4 py-3">Hasil</th>
              <th class="px-4 py-3">Gate & Petugas</th>
              <th class="px-4 py-3">Kode / Token</th>
              <th class="px-4 py-3">Pemegang & Catatan</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[#EFECE4]">
            {#each logs as log}
              <tr class="hover:bg-[#FAF8F4]/60">
                <td class="px-4 py-3 font-mono whitespace-nowrap">{formatDateTimeID(log.scanned_at)}</td>
                <td class="px-4 py-3">
                  <span class={`px-2 py-0.5 rounded-full text-[10px] font-bold border uppercase whitespace-nowrap ${resultBadgeClass(log.result)}`}>
                    {log.result}
                  </span>
                </td>
                <td class="px-4 py-3">
                  <div class="font-bold">{log.gate_name}</div>
                  <div class="text-[#0F1115]/55">{log.scanner_name}</div>
                </td>
                <td class="px-4 py-3 font-mono font-bold whitespace-nowrap">{log.ticket_code || log.scanned_code}</td>
                <td class="px-4 py-3">
                  {#if log.holder_name}
                    <div class="font-bold">{log.holder_name} · <span class="text-[#FF4D2D]">{log.tier_name}</span></div>
                  {/if}
                  <div class="text-[#0F1115]/65">{log.message}</div>
                </td>
              </tr>
            {:else}
              <tr>
                <td colspan="5" class="px-4 py-8 text-center text-[#0F1115]/50">Belum ada log scan pada filter ini.</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {:else}
      <!-- Mobile Pass Cards -->
      <div class="md:hidden divide-y divide-[#EFECE4]">
        {#each filteredTickets as t}
          {@const tst = ticketStatusLabel(t.status)}
          <div class="p-4 space-y-2 text-xs">
            <div class="flex items-center justify-between gap-2">
              <span class="font-mono font-bold text-[#0F1115]">{t.ticket_code}</span>
              <span class={`px-2 py-0.5 rounded-full text-[10px] font-bold border ${tst.tone}`}>{tst.text}</span>
            </div>
            <div class="font-bold">{t.holder_name} · <span class="text-[#FF4D2D]">{t.tier_name}</span></div>
            <div class="font-mono text-[10px] text-[#0F1115]/55 break-all">{t.qr_token}</div>
            {#if t.status === 'active'}
              <button
                type="button"
                onclick={() => processCode(t.qr_token)}
                class="inline-flex items-center gap-1 px-3 py-1.5 rounded-full bg-[#0F1115] text-[#C8F65E] text-[11px] font-bold"
              >
                <Ticket class="w-3 h-3" />
                <span>Check-In Sekarang</span>
              </button>
            {:else if t.checked_in_at}
              <div class="text-[11px] font-bold text-emerald-700">{t.checked_in_gate} · {formatDateTimeID(t.checked_in_at)}</div>
            {/if}
          </div>
        {/each}
      </div>
      <!-- Desktop Pass Table -->
      <div class="hidden md:block overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead class="bg-[#FAF8F4] font-mono uppercase text-[10px] text-[#0F1115]/60">
            <tr>
              <th class="px-4 py-3">Kode & QR Token</th>
              <th class="px-4 py-3">Pemegang</th>
              <th class="px-4 py-3">Kategori & Kursi</th>
              <th class="px-4 py-3">Status Pass</th>
              <th class="px-4 py-3">Check-In</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[#EFECE4]">
            {#each filteredTickets as t}
              {@const tst = ticketStatusLabel(t.status)}
              <tr class="hover:bg-[#FAF8F4]/60">
                <td class="px-4 py-3 font-mono">
                  <div class="font-bold text-[#0F1115]">{t.ticket_code}</div>
                  <div class="text-[11px] text-[#0F1115]/55">{t.qr_token}</div>
                </td>
                <td class="px-4 py-3">
                  <div class="font-bold">{t.holder_name}</div>
                  <div class="text-[#0F1115]/55">{t.order_code}</div>
                </td>
                <td class="px-4 py-3">
                  <div class="font-bold">{t.tier_name}</div>
                  {#if t.seat_code}
                    <span class="font-mono text-[10px] px-2 py-0.5 rounded bg-[#0F1115] text-[#C8F65E]">
                      {t.seat_code}
                    </span>
                  {/if}
                </td>
                <td class="px-4 py-3">
                  <span class={`px-2 py-0.5 rounded-full text-[10px] font-bold border ${tst.tone}`}>
                    {tst.text}
                  </span>
                </td>
                <td class="px-4 py-3">
                  {#if t.status === 'active'}
                    <button
                      type="button"
                      onclick={() => processCode(t.qr_token)}
                      class="inline-flex items-center gap-1 px-3 py-1 rounded-full bg-[#0F1115] text-[#C8F65E] text-[11px] font-bold cursor-pointer"
                    >
                      <Ticket class="w-3 h-3" />
                      <span>Check-In</span>
                    </button>
                  {:else if t.checked_in_at}
                    <div class="font-bold text-emerald-700">{t.checked_in_gate}</div>
                    <div class="font-mono text-[10px] text-[#0F1115]/55">{formatDateTimeID(t.checked_in_at)}</div>
                  {:else}
                    <span class="text-[#0F1115]/40">-</span>
                  {/if}
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </div>
</div>
