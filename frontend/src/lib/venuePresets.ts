import type { TicketTier } from './api';

export type VenueLayoutType =
  | 'list'
  | 'stadium_tribune'
  | 'festival_blocks'
  | 'theater_arc'
  | 'conference_hall';

export type ZoneShape =
  | 'box'
  | 'stage_front'
  | 'tribune_left'
  | 'tribune_right'
  | 'tribune_arc'
  | 'grid';

export type ZoneMode = 'seated' | 'zone';

export interface SeatSection {
  tier_code: string;
  label: string;
  mode?: ZoneMode;
  zone_shape?: ZoneShape;
  subtitle?: string;
  rows?: string[][];
}

export interface VenueLayout {
  layout_type: VenueLayoutType;
  stage_label: string;
  sub_stage_label?: string;
  sections: SeatSection[];
}

export const LAYOUT_OPTIONS: Array<{
  id: VenueLayoutType;
  label: string;
  desc: string;
  defaultHasSeatMap: boolean;
}> = [
  {
    id: 'stadium_tribune',
    label: 'Stadion & Tribun',
    desc: 'Panggung utama, kotak depan stage, sayap tribun kiri/kanan, & tribun belakang',
    defaultHasSeatMap: true,
  },
  {
    id: 'festival_blocks',
    label: 'Festival Zona Kotak',
    desc: 'Multi-panggung dengan blok kotak Pit, VIP Deck, & area Festival bebas',
    defaultHasSeatMap: false,
  },
  {
    id: 'theater_arc',
    label: 'Teater Melengkung',
    desc: 'Panggung orkestra/pertunjukan dengan baris kursi bertingkat & tribun balkon',
    defaultHasSeatMap: true,
  },
  {
    id: 'conference_hall',
    label: 'Hall Konferensi & Expo',
    desc: 'Keynote auditorium utama + kotak pavilion booth expo/komunitas',
    defaultHasSeatMap: false,
  },
  {
    id: 'list',
    label: 'Daftar Biasa',
    desc: 'Pilihan kategori tiket sederhana tanpa peta venue (lari, pameran bebas)',
    defaultHasSeatMap: false,
  },
];

export const ZONE_SHAPES: Array<{ id: ZoneShape; label: string }> = [
  { id: 'stage_front', label: 'Kotak Depan Stage' },
  { id: 'tribune_left', label: 'Tribun Sayap Kiri' },
  { id: 'tribune_right', label: 'Tribun Sayap Kanan' },
  { id: 'grid', label: 'Blok Grid Tengah' },
  { id: 'tribune_arc', label: 'Tribun Melengkung' },
  { id: 'box', label: 'Kotak Zona Arena' },
];

export function generateSeatRows(prefix: string, numRows: number, numCols: number): string[][] {
  const cleanPrefix = prefix.trim().toUpperCase();
  const rows: string[][] = [];
  const letters = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ';
  const rCount = Math.max(1, Math.min(8, numRows));
  const cCount = Math.max(2, Math.min(12, numCols));
  for (let r = 0; r < rCount; r++) {
    const rowLetter = letters[r] || `R${r + 1}`;
    const cells: string[] = [];
    const mid = Math.floor(cCount / 2);
    for (let c = 1; c <= cCount; c++) {
      cells.push(`${cleanPrefix}${rowLetter}${c}`);
      if (c === mid && cCount >= 4) {
        cells.push('');
      }
    }
    rows.push(cells);
  }
  return rows;
}

export function parseVenueLayout(rawJson: string | undefined, hasSeatMap = false): VenueLayout {
  try {
    const p = JSON.parse(rawJson || '{}');
    if (p && typeof p === 'object') {
      const sections: SeatSection[] = Array.isArray(p.sections)
        ? p.sections.map((s: any) => ({
            tier_code: String(s.tier_code || ''),
            label: String(s.label || s.tier_code || 'Zona'),
            mode: s.mode === 'zone' || !Array.isArray(s.rows) || s.rows.length === 0 ? 'zone' : 'seated',
            zone_shape: (s.zone_shape as ZoneShape) || 'grid',
            subtitle: s.subtitle ? String(s.subtitle) : '',
            rows: Array.isArray(s.rows) ? s.rows : [],
          }))
        : [];

      const inferredType: VenueLayoutType =
        p.layout_type ||
        (sections.length > 0 ? (hasSeatMap ? 'stadium_tribune' : 'festival_blocks') : 'list');

      return {
        layout_type: inferredType,
        stage_label: String(p.stage_label || 'MAIN STAGE ARENA'),
        sub_stage_label: p.sub_stage_label ? String(p.sub_stage_label) : '',
        sections,
      };
    }
  } catch {
    // ignore malformed json
  }
  return {
    layout_type: hasSeatMap ? 'stadium_tribune' : 'list',
    stage_label: 'MAIN STAGE ARENA',
    sub_stage_label: '',
    sections: [],
  };
}

export function buildPresetLayout(type: VenueLayoutType, tiers: TicketTier[] = []): VenueLayout {
  const c0 = tiers[0]?.code || 'VVIP';
  const c1 = tiers[1]?.code || c0;
  const c2 = tiers[2]?.code || c1;
  const p0 = tiers[0]?.seat_prefix || 'V-';
  const p1 = tiers[1]?.seat_prefix || 'C1-';
  const p2 = tiers[2]?.seat_prefix || 'TR-';

  if (type === 'stadium_tribune') {
    return {
      layout_type: 'stadium_tribune',
      stage_label: 'MAIN STAGE — ARENA STADION',
      sections: [
        {
          tier_code: c0,
          label: tiers[0]?.name || 'Front Row VVIP Box',
          mode: 'seated',
          zone_shape: 'stage_front',
          subtitle: 'Kotak baris depan panggung',
          rows: generateSeatRows(p0, 2, 6),
        },
        {
          tier_code: c2,
          label: 'Tribun Barat',
          mode: 'seated',
          zone_shape: 'tribune_left',
          subtitle: 'Tribun elevasi sisi kiri',
          rows: [
            [`${p2}A1`, `${p2}A2`],
            [`${p2}A3`, `${p2}A4`],
          ],
        },
        {
          tier_code: c1,
          label: tiers[1]?.name || 'Arena Tengah CAT-1',
          mode: 'seated',
          zone_shape: 'grid',
          subtitle: 'Kursi arena tengah',
          rows: generateSeatRows(p1, 2, 6),
        },
        {
          tier_code: c2,
          label: 'Tribun Timur',
          mode: 'seated',
          zone_shape: 'tribune_right',
          subtitle: 'Tribun elevasi sisi kanan',
          rows: [
            [`${p2}B1`, `${p2}B2`],
            [`${p2}B3`, `${p2}B4`],
          ],
        },
      ],
    };
  }

  if (type === 'festival_blocks') {
    return {
      layout_type: 'festival_blocks',
      stage_label: 'MAIN STAGE A',
      sub_stage_label: 'SECOND STAGE B',
      sections: [
        {
          tier_code: c0,
          label: tiers[0]?.name || 'Front Pit Zone',
          mode: 'zone',
          zone_shape: 'stage_front',
          subtitle: 'Zona depan panggung utama',
        },
        {
          tier_code: c1,
          label: tiers[1]?.name || 'VIP Viewing Deck',
          mode: 'zone',
          zone_shape: 'tribune_right',
          subtitle: 'Dek elevasi + gate khusus',
        },
        {
          tier_code: c2,
          label: tiers[2]?.name || 'Regular Festival Field',
          mode: 'zone',
          zone_shape: 'box',
          subtitle: 'Area festival & booth kuliner',
        },
      ],
    };
  }

  if (type === 'theater_arc') {
    return {
      layout_type: 'theater_arc',
      stage_label: 'PROSCENIUM STAGE',
      sections: [
        {
          tier_code: c0,
          label: tiers[0]?.name || 'Orchestra Front',
          mode: 'seated',
          zone_shape: 'stage_front',
          rows: generateSeatRows(p0, 2, 6),
        },
        {
          tier_code: c1,
          label: tiers[1]?.name || 'Dress Circle',
          mode: 'seated',
          zone_shape: 'grid',
          rows: generateSeatRows(p1, 2, 8),
        },
        {
          tier_code: c2,
          label: tiers[2]?.name || 'Tribun Balkon',
          mode: 'seated',
          zone_shape: 'tribune_arc',
          rows: generateSeatRows(p2, 1, 8),
        },
      ],
    };
  }

  if (type === 'conference_hall') {
    return {
      layout_type: 'conference_hall',
      stage_label: 'KEYNOTE AUDITORIUM',
      sections: [
        {
          tier_code: c1,
          label: tiers[1]?.name || 'Pro Conference Hall',
          mode: 'zone',
          zone_shape: 'box',
          subtitle: 'Auditorium utama & workshop room',
        },
        {
          tier_code: c0,
          label: tiers[0]?.name || 'Expo Pavilion',
          mode: 'zone',
          zone_shape: 'tribune_arc',
          subtitle: 'Area pameran & networking terbuka',
        },
      ],
    };
  }

  return {
    layout_type: 'list',
    stage_label: 'MAIN STAGE ARENA',
    sections: [],
  };
}
