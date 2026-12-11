<script lang="ts">
  import { onMount } from 'svelte';
  import { Images, X } from '@lucide/svelte';
  import { api, type GalleryAlbum, type GalleryPhoto } from '../../lib/api';

  let albums = $state<GalleryAlbum[]>([]);
  let loading = $state(true);
  let lightboxPhoto = $state<GalleryPhoto | null>(null);

  onMount(async () => {
    try {
      const res = await api.get<{ albums: GalleryAlbum[] }>('/api/public/gallery');
      albums = res.albums || [];
    } finally {
      loading = false;
    }
  });
</script>

<section class="max-w-7xl mx-auto px-4 sm:px-6 py-12 sm:py-16 space-y-10">
  <div class="space-y-3 max-w-2xl">
    <div class="inline-flex items-center gap-2 font-mono text-[11px] uppercase tracking-[0.16em] text-[#FF4D2D] font-bold">
      <Images class="w-3.5 h-3.5" />
      <span>SorakLive Archive</span>
    </div>
    <h1 class="text-3xl sm:text-5xl font-extrabold tracking-tight text-[#0F1115]">
      Galeri Momen Panggung & Festival
    </h1>
    <p class="text-sm sm:text-base text-[#0F1115]/65">
      Dokumentasi visual dari rangkaian konser, konferensi teknologi, dan pameran seni yang menggunakan sistem ticketing & gate scanner SorakLive.
    </p>
  </div>

  {#if loading}
    <div class="grid md:grid-cols-2 gap-6">
      <div class="h-80 rounded-3xl bg-[#EFEBE2] animate-pulse"></div>
      <div class="h-80 rounded-3xl bg-[#EFEBE2] animate-pulse"></div>
    </div>
  {:else}
    <div class="space-y-12">
      {#each albums as album}
        <div class="space-y-4">
          <div class="flex flex-wrap items-end justify-between gap-3 border-b border-[#DFD8CA] pb-3">
            <div>
              <div class="font-mono text-xs font-bold text-[#FF4D2D] uppercase">
                {album.event_name} · {album.album_date}
              </div>
              <h2 class="text-2xl font-extrabold text-[#0F1115] mt-0.5">{album.title}</h2>
              {#if album.description}
                <p class="text-sm text-[#0F1115]/65 mt-1">{album.description}</p>
              {/if}
            </div>
            <span class="font-mono text-xs px-3 py-1 rounded-full bg-[#0F1115] text-[#C8F65E] font-bold">
              {(album.photos || []).length} Foto
            </span>
          </div>

          <div class="grid sm:grid-cols-2 lg:grid-cols-3 gap-4">
            {#each album.photos || [] as ph}
              <button
                type="button"
                onclick={() => (lightboxPhoto = ph)}
                class="group relative rounded-2xl overflow-hidden bg-[#0F1115] aspect-[16/10] text-left cursor-pointer"
              >
                <img
                  src={ph.image_url}
                  alt={ph.title}
                  class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
                />
                <div class="absolute inset-0 bg-gradient-to-t from-black/80 via-black/15 to-transparent p-4 flex flex-col justify-end text-white">
                  <div class="font-bold text-sm">{ph.title}</div>
                  {#if ph.caption}
                    <div class="text-xs text-white/75 line-clamp-1">{ph.caption}</div>
                  {/if}
                </div>
              </button>
            {/each}
          </div>
        </div>
      {/each}
    </div>
  {/if}
</section>

{#if lightboxPhoto}
  <div
    class="fixed inset-0 z-50 bg-black/90 flex items-center justify-center p-4"
    onclick={() => (lightboxPhoto = null)}
    role="button"
    tabindex="0"
    onkeydown={(e) => e.key === 'Escape' && (lightboxPhoto = null)}
  >
    <button
      type="button"
      onclick={() => (lightboxPhoto = null)}
      class="absolute top-5 right-5 w-10 h-10 rounded-full bg-white/15 text-white flex items-center justify-center cursor-pointer"
      aria-label="Tutup"
    >
      <X class="w-5 h-5" />
    </button>
    <div class="max-w-4xl w-full space-y-3" onclick={(e) => e.stopPropagation()} role="presentation">
      <img src={lightboxPhoto.image_url} alt={lightboxPhoto.title} class="w-full max-h-[80vh] object-contain rounded-2xl" />
      <div class="text-white text-center">
        <div class="font-bold text-base">{lightboxPhoto.title}</div>
        <div class="text-xs text-white/70">{lightboxPhoto.caption}</div>
      </div>
    </div>
  </div>
{/if}
