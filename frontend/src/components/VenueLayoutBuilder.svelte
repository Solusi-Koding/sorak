<script lang="ts">
  import { Plus, Trash2, Eye, Code2, LayoutGrid } from '@lucide/svelte';
  import type { TicketTier, VenueLayoutMaster } from '../lib/api';
  import {
    LAYOUT_OPTIONS,
    ZONE_SHAPES,
    buildPresetLayout,
    generateSeatRows,
    parseVenueLayout,
    type SeatSection,
    type VenueLayout,
    type VenueLayoutType,
  } from '../lib/venuePresets';
  import VenueSeatMap from './VenueSeatMap.svelte';

  let {
    hasSeatMap = $bindable(false),
    seatMapJson = $bindable('{}'),
    tiers = [],
    masterLayouts = [],
    title = 'Bentuk Denah & Pilihan Tiket',
    allowListOption = true,
  }: {
    hasSeatMap: boolean;
    seatMapJson: string;
    tiers?: TicketTier[];
    masterLayouts?: VenueLayoutMaster[];
    title?: string;
    allowListOption?: boolean;
  } = $props();

  let showPreview = $state(true);
  let showRawJson = $state(false);
  let selectedMasterId = $state('');

  const layout = $derived(parseVenueLayout(seatMapJson, hasSeatMap));
  const availableOptions = $derived(
    allowListOption ? LAYOUT_OPTIONS : LAYOUT_OPTIONS.filter((o) => o.id !== 'list')
  );

  function writeLayout(next: VenueLayout) {
    seatMapJson = next.layout_type === 'list' ? '{}' : JSON.stringify(next, null, 2);
  }

  function applyPreset(type: VenueLayoutType) {
    const opt = LAYOUT_OPTIONS.find((o) => o.id === type);
    const next = buildPresetLayout(type, tiers);
    if (opt) hasSeatMap = opt.defaultHasSeatMap;
    selectedMasterId = '';
    writeLayout(next);
  }

  function applyMasterTemplate(idStr: string) {
    selectedMasterId = idStr;
    const found = masterLayouts.find((m) => String(m.id) === idStr);
    if (!found) return;
    hasSeatMap = Boolean(found.has_seat_map);
    seatMapJson = found.seat_map_json || '{}';
  }

  function addSection() {
    const firstTier = tiers[0];
    const mode = hasSeatMap ? 'seated' : 'zone';
    const nextSec: SeatSection = {
      tier_code: firstTier?.code || 'VIP',
      label: firstTier?.name || `Zona ${layout.sections.length + 1}`,
      mode,
      zone_shape: mode === 'seated' ? 'grid' : 'box',
      subtitle: mode === 'zone' ? 'Area standing / zona' : '',
      rows: mode === 'seated' ? generateSeatRows(firstTier?.seat_prefix || 'S-', 2, 6) : [],
    };
    writeLayout({ ...layout, sections: [...layout.sections, nextSec] });
  }

  function removeSection(idx: number) {
    writeLayout({
      ...layout,
      sections: layout.sections.filter((_, i) => i !== idx),
    });
  }

  function updateSection(idx: number, patch: Partial<SeatSection>) {
    writeLayout({
      ...layout,
      sections: layout.sections.map((s, i) => (i === idx ? { ...s, ...patch } : s)),
    });
  }

  function regenerateSeats(idx: number, tierCode: string, rowsCount: number, colsCount: number) {
    const matched = tiers.find((t) => t.code.toUpperCase() === tierCode.toUpperCase());
    const prefix = matched?.seat_prefix || `${tierCode.slice(0, 2) || 'S'}-`;
    updateSection(idx, {
      mode: 'seated',
      rows: generateSeatRows(prefix, rowsCount, colsCount),
    });
  }
</script>

<div class="space-y-3 rounded-2xl bg-[#FAF8F4] border border-[#E6E1D6] p-3.5 text-xs">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <div class="inline-flex items-center gap-1.5 font-bold text-[#0F1115]">
      <LayoutGrid class="w-4 h-4 text-[#FF4D2D]" />
      <span>{title}</span>
    </div>
    {#if layout.layout_type !== 'list'}
      <div class="flex items-center gap-2">
        <button
          type="button"
          onclick={() => (showPreview = !showPreview)}
          class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-white border border-[#DFD8CA] text-[11px] font-bold cursor-pointer"
        >
          <Eye class="w-3 h-3" />
          <span>{showPreview ? 'Tutup Preview' : 'Preview'}</span>
        </button>
        <button
          type="button"
          onclick={() => (showRawJson = !showRawJson)}
          class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-white border border-[#DFD8CA] text-[11px] font-bold cursor-pointer"
        >
          <Code2 class="w-3 h-3" />
          <span>JSON</span>
        </button>
      </div>
    {/if}
  </div>

  {#if masterLayouts.length > 0}
    <div class="rounded-xl bg-white border border-[#DFD8CA] p-2.5 flex flex-col sm:flex-row sm:items-center gap-2">
      <label class="font-bold text-[11px] text-[#0F1115] shrink-0" for="pick-master-layout">
        Ambil dari Master Denah:
      </label>
      <select
        id="pick-master-layout"
        value={selectedMasterId}
        onchange={(ev) => applyMasterTemplate(ev.currentTarget.value)}
        class="flex-1 px-2.5 py-1.5 rounded-lg border border-[#DFD8CA] bg-[#FAF8F4] text-[11px] font-semibold"
      >
        <option value="">-- Pilih template master tersimpan atau atur manual --</option>
        {#each masterLayouts as m}
          <option value={String(m.id)}>
            [{m.code}] {m.name} ({m.has_seat_map ? 'Kursi Bernomor' : 'Zona Kotak'})
          </option>
        {/each}
      </select>
    </div>
  {/if}

  <div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
    {#each availableOptions as opt}
      <button
        type="button"
        onclick={() => applyPreset(opt.id)}
        class="text-left rounded-xl p-2.5 border transition-all cursor-pointer {layout.layout_type === opt.id
          ? 'bg-[#0F1115] border-[#0F1115] text-white shadow-xs'
          : 'bg-white border-[#DFD8CA] text-[#0F1115] hover:border-[#0F1115]'}"
      >
        <div class="font-bold text-[11px] {layout.layout_type === opt.id ? 'text-[#C8F65E]' : ''}">
          {opt.label}
        </div>
        <div class="text-[10px] mt-0.5 leading-snug {layout.layout_type === opt.id ? 'text-white/70' : 'text-[#0F1115]/55'}">
          {opt.desc}
        </div>
      </button>
    {/each}
  </div>

  {#if layout.layout_type !== 'list'}
    <div class="grid sm:grid-cols-2 gap-2.5 pt-1">
      <div>
        <label class="block font-bold text-[11px] mb-1" for="vb-stage-label">Label Panggung Utama</label>
        <input
          id="vb-stage-label"
          type="text"
          value={layout.stage_label}
          oninput={(ev) => writeLayout({ ...layout, stage_label: ev.currentTarget.value })}
          class="w-full px-3 py-2 rounded-xl border border-[#DFD8CA] bg-white text-xs font-mono"
        />
      </div>
      {#if layout.layout_type === 'festival_blocks'}
        <div>
          <label class="block font-bold text-[11px] mb-1" for="vb-substage-label">Label Panggung Kedua</label>
          <input
            id="vb-substage-label"
            type="text"
            value={layout.sub_stage_label || ''}
            oninput={(ev) => writeLayout({ ...layout, sub_stage_label: ev.currentTarget.value })}
            class="w-full px-3 py-2 rounded-xl border border-[#DFD8CA] bg-white text-xs font-mono"
          />
        </div>
      {:else}
        <label class="flex items-center gap-2 font-semibold pt-4 sm:pt-5">
          <input type="checkbox" bind:checked={hasSeatMap} />
          <span>Wajib pilih nomor kursi per tiket</span>
        </label>
      {/if}
    </div>

    <div class="space-y-2 pt-1">
      <div class="flex items-center justify-between">
        <span class="font-bold text-[11px] text-[#0F1115]/75">
          Blok Zona / Tribun ({layout.sections.length})
        </span>
        <button
          type="button"
          onclick={addSection}
          class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-[#FF4D2D] text-white text-[11px] font-bold cursor-pointer"
        >
          <Plus class="w-3 h-3" />
          <span>Tambah Blok</span>
        </button>
      </div>

      {#each layout.sections as sec, idx}
        <div class="rounded-xl bg-white border border-[#E6E1D6] p-2.5 space-y-2">
          <div class="grid grid-cols-1 sm:grid-cols-12 gap-2 items-center">
            <input
              type="text"
              placeholder="Nama Zona / Tribun"
              value={sec.label}
              oninput={(ev) => updateSection(idx, { label: ev.currentTarget.value })}
              class="sm:col-span-4 px-2.5 py-1.5 rounded-lg border border-[#DFD8CA] text-[11px] font-bold"
            />
            <select
              value={sec.zone_shape || 'box'}
              onchange={(ev) => updateSection(idx, { zone_shape: ev.currentTarget.value as any })}
              class="sm:col-span-3 px-2 py-1.5 rounded-lg border border-[#DFD8CA] text-[11px] bg-white"
            >
              {#each ZONE_SHAPES as zs}
                <option value={zs.id}>{zs.label}</option>
              {/each}
            </select>
            {#if tiers.length > 0}
              <select
                value={sec.tier_code}
                onchange={(ev) => updateSection(idx, { tier_code: ev.currentTarget.value })}
                class="sm:col-span-3 px-2 py-1.5 rounded-lg border border-[#DFD8CA] text-[11px] font-mono bg-white"
              >
                {#each tiers as tr}
                  <option value={tr.code}>{tr.code} ({tr.name})</option>
                {/each}
              </select>
            {:else}
              <input
                type="text"
                placeholder="Kode Tier (mis. VVIP)"
                value={sec.tier_code}
                oninput={(ev) =>
                  updateSection(idx, { tier_code: ev.currentTarget.value.toUpperCase() })}
                class="sm:col-span-3 px-2 py-1.5 rounded-lg border border-[#DFD8CA] text-[11px] font-mono"
              />
            {/if}
            <div class="sm:col-span-2 flex items-center justify-end gap-1">
              <select
                value={sec.mode || (hasSeatMap ? 'seated' : 'zone')}
                onchange={(ev) => {
                  const mode = ev.currentTarget.value as 'seated' | 'zone';
                  updateSection(idx, {
                    mode,
                    rows:
                      mode === 'seated' && (!sec.rows || sec.rows.length === 0)
                        ? generateSeatRows(`${sec.tier_code.slice(0, 2) || 'S'}-`, 2, 4)
                        : sec.rows,
                  });
                }}
                class="px-1.5 py-1.5 rounded-lg border border-[#DFD8CA] text-[10px] font-bold bg-[#FAF8F4]"
              >
                <option value="seated">Kursi</option>
                <option value="zone">Kotak</option>
              </select>
              <button
                type="button"
                onclick={() => removeSection(idx)}
                class="p-1.5 rounded-lg text-rose-600 hover:bg-rose-50 cursor-pointer"
                title="Hapus blok"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>

          {#if sec.mode === 'seated'}
            <div class="flex flex-wrap items-center gap-2 text-[10px] text-[#0F1115]/60 pt-0.5">
              <span class="font-mono">Kursi: {(sec.rows || []).flat().filter(Boolean).length} slot</span>
              <button
                type="button"
                onclick={() => regenerateSeats(idx, sec.tier_code, 2, 6)}
                class="px-2 py-0.5 rounded bg-[#FAF8F4] border border-[#DFD8CA] font-bold text-[#0F1115] hover:border-[#0F1115] cursor-pointer"
              >
                2×6 Kursi
              </button>
              <button
                type="button"
                onclick={() => regenerateSeats(idx, sec.tier_code, 2, 2)}
                class="px-2 py-0.5 rounded bg-[#FAF8F4] border border-[#DFD8CA] font-bold text-[#0F1115] hover:border-[#0F1115] cursor-pointer"
              >
                Sayap 2×2
              </button>
            </div>
          {:else}
            <input
              type="text"
              placeholder="Keterangan singkat zona (opsional)"
              value={sec.subtitle || ''}
              oninput={(ev) => updateSection(idx, { subtitle: ev.currentTarget.value })}
              class="w-full px-2.5 py-1 rounded-lg border border-[#EFECE4] text-[10px] text-[#0F1115]/75"
            />
          {/if}
        </div>
      {/each}
    </div>

    {#if showPreview}
      <VenueSeatMap {seatMapJson} {hasSeatMap} {tiers} />
    {/if}

    {#if showRawJson}
      <div>
        <label class="block font-bold text-[11px] mb-1" for="vb-raw-json">JSON Konfigurasi Venue</label>
        <textarea
          id="vb-raw-json"
          rows="5"
          bind:value={seatMapJson}
          class="w-full px-3 py-2 rounded-xl border border-[#DFD8CA] bg-white font-mono text-[10px]"
        ></textarea>
      </div>
    {/if}
  {/if}
</div>
