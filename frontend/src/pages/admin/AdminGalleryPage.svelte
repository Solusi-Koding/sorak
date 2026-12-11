<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus, Trash2, Upload, X } from '@lucide/svelte';
  import { api, type GalleryAlbum } from '../../lib/api';

  let albums = $state<GalleryAlbum[]>([]);
  let loading = $state(true);

  let showAlbumModal = $state(false);
  let aTitle = $state('');
  let aEventName = $state('');
  let aDate = $state('Desember 2025');
  let aDesc = $state('');

  let photoTargetAlbum = $state<GalleryAlbum | null>(null);
  let pTitle = $state('');
  let pCaption = $state('');
  let pUrl = $state('/api/public/media/gallery/seed-festival-stage.jpg');

  onMount(loadAlbums);

  async function loadAlbums() {
    loading = true;
    try {
      const res = await api.get<{ albums: GalleryAlbum[] }>('/api/admin/gallery');
      albums = res.albums || [];
    } finally {
      loading = false;
    }
  }

  async function createAlbum(e: Event) {
    e.preventDefault();
    await api.post('/api/admin/gallery/albums', {
      title: aTitle,
      event_name: aEventName,
      album_date: aDate,
      description: aDesc,
      cover_url: '/api/public/media/gallery/seed-festival-stage.jpg',
      is_published: true,
    });
    showAlbumModal = false;
    aTitle = '';
    aEventName = '';
    aDesc = '';
    await loadAlbums();
  }

  async function deleteAlbum(a: GalleryAlbum) {
    if (!confirm(`Hapus album "${a.title}"?`)) return;
    await api.del(`/api/admin/gallery/albums/${a.id}`);
    await loadAlbums();
  }

  async function uploadPhoto(ev: Event) {
    const file = (ev.currentTarget as HTMLInputElement).files?.[0];
    if (!file) return;
    const res = await api.upload<{ url: string }>('/api/admin/gallery/upload', file);
    pUrl = res.url;
  }

  async function addPhoto(e: Event) {
    e.preventDefault();
    if (!photoTargetAlbum) return;
    await api.post(`/api/admin/gallery/albums/${photoTargetAlbum.id}/photos`, {
      title: pTitle,
      caption: pCaption,
      image_url: pUrl,
    });
    photoTargetAlbum = null;
    pTitle = '';
    pCaption = '';
    await loadAlbums();
  }

  async function deletePhoto(photoId: number) {
    await api.del(`/api/admin/gallery/photos/${photoId}`);
    await loadAlbums();
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="font-mono text-[11px] uppercase tracking-[0.14em] text-[#FF4D2D] font-bold">
        Media & Dokumentasi
      </div>
      <h1 class="text-2xl sm:text-3xl font-extrabold tracking-tight">Manajemen Galeri Momen</h1>
    </div>

    <button
      type="button"
      onclick={() => (showAlbumModal = true)}
      class="inline-flex items-center gap-1.5 px-5 py-2.5 rounded-full bg-[#0F1115] text-[#C8F65E] text-xs font-bold cursor-pointer"
    >
      <Plus class="w-4 h-4" />
      <span>Buat Album Baru</span>
    </button>
  </div>

  {#if loading}
    <div class="h-44 rounded-3xl bg-[#EFEBE2] animate-pulse"></div>
  {:else}
    <div class="space-y-6">
      {#each albums as album}
        <div class="rounded-3xl bg-white border border-[#DFD8CA] p-5 space-y-4">
          <div class="flex flex-wrap items-center justify-between gap-3 border-b border-[#EFECE4] pb-3">
            <div>
              <div class="font-mono text-[11px] font-bold text-[#FF4D2D] uppercase">
                {album.event_name} · {album.album_date}
              </div>
              <h2 class="text-lg font-extrabold">{album.title}</h2>
            </div>
            <div class="flex gap-2">
              <button
                type="button"
                onclick={() => (photoTargetAlbum = album)}
                class="inline-flex items-center gap-1 px-3.5 py-1.5 rounded-full bg-[#FF4D2D] text-white text-xs font-bold cursor-pointer"
              >
                <Plus class="w-3.5 h-3.5" />
                <span>Tambah Foto</span>
              </button>
              <button
                type="button"
                onclick={() => deleteAlbum(album)}
                class="p-2 rounded-full border border-rose-200 text-rose-600 cursor-pointer"
              >
                <Trash2 class="w-4 h-4" />
              </button>
            </div>
          </div>

          <div class="grid sm:grid-cols-3 lg:grid-cols-4 gap-3">
            {#each album.photos || [] as ph}
              <div class="relative rounded-2xl overflow-hidden bg-[#0F1115] aspect-[4/3] group">
                <img src={ph.image_url} alt={ph.title} class="w-full h-full object-cover" />
                <button
                  type="button"
                  onclick={() => deletePhoto(ph.id)}
                  class="absolute top-2 right-2 p-1.5 rounded-full bg-black/70 text-rose-300 opacity-0 group-hover:opacity-100 transition-opacity cursor-pointer"
                  aria-label="Hapus"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
                <div class="absolute bottom-0 inset-x-0 bg-gradient-to-t from-black/80 p-2.5 text-white text-xs">
                  <div class="font-bold truncate">{ph.title}</div>
                </div>
              </div>
            {/each}
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

{#if showAlbumModal}
  <div class="fixed inset-0 z-50 bg-black/65 backdrop-blur-xs flex items-end sm:items-center justify-center p-0 sm:p-4">
    <form onsubmit={createAlbum} class="max-w-md w-full rounded-t-3xl sm:rounded-3xl bg-white p-5 sm:p-6 pb-[max(1.5rem,env(safe-area-inset-bottom))] space-y-4 shadow-2xl text-xs">
      <div class="w-10 h-1 rounded-full bg-slate-300 mx-auto sm:hidden"></div>
      <div class="flex items-center justify-between border-b border-[#EFECE4] pb-3">
        <h2 class="text-base font-extrabold">Buat Album Galeri</h2>
        <button type="button" onclick={() => (showAlbumModal = false)} class="p-1 cursor-pointer"><X class="w-5 h-5" /></button>
      </div>
      <input type="text" required bind:value={aTitle} placeholder="Judul Album" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
      <input type="text" bind:value={aEventName} placeholder="Nama Event" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
      <input type="text" bind:value={aDate} placeholder="Bulan & Tahun" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
      <textarea rows="2" bind:value={aDesc} placeholder="Deskripsi singkat" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]"></textarea>
      <div class="flex justify-end gap-2">
        <button type="button" onclick={() => (showAlbumModal = false)} class="px-4 py-2 rounded-full border border-[#DFD8CA] font-bold">Batal</button>
        <button type="submit" class="px-5 py-2 rounded-full bg-[#0F1115] text-[#C8F65E] font-bold">Buat Album</button>
      </div>
    </form>
  </div>
{/if}

{#if photoTargetAlbum}
  <div class="fixed inset-0 z-50 bg-black/65 backdrop-blur-xs flex items-end sm:items-center justify-center p-0 sm:p-4">
    <form onsubmit={addPhoto} class="max-w-md w-full rounded-t-3xl sm:rounded-3xl bg-white p-5 sm:p-6 pb-[max(1.5rem,env(safe-area-inset-bottom))] space-y-4 shadow-2xl text-xs">
      <div class="w-10 h-1 rounded-full bg-slate-300 mx-auto sm:hidden"></div>
      <div class="flex items-center justify-between border-b border-[#EFECE4] pb-3">
        <h2 class="text-base font-extrabold">Tambah Foto ke {photoTargetAlbum.title}</h2>
        <button type="button" onclick={() => (photoTargetAlbum = null)} class="p-1 cursor-pointer"><X class="w-5 h-5" /></button>
      </div>
      <input type="text" required bind:value={pTitle} placeholder="Judul Foto" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
      <input type="text" bind:value={pCaption} placeholder="Keterangan" class="w-full px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
      <div class="flex items-center gap-2">
        <input type="text" required bind:value={pUrl} placeholder="URL Gambar" class="flex-1 px-3.5 py-2.5 rounded-xl border border-[#DFD8CA]" />
        <label class="inline-flex items-center gap-1 px-3 py-2.5 rounded-xl bg-[#FAF8F4] border border-[#DFD8CA] font-bold cursor-pointer">
          <Upload class="w-3.5 h-3.5" />
          <span>Upload</span>
          <input type="file" accept=".jpg,.jpeg,.png,.webp" class="hidden" onchange={uploadPhoto} />
        </label>
      </div>
      <div class="flex justify-end gap-2">
        <button type="button" onclick={() => (photoTargetAlbum = null)} class="px-4 py-2 rounded-full border border-[#DFD8CA] font-bold">Batal</button>
        <button type="submit" class="px-5 py-2 rounded-full bg-[#FF4D2D] text-white font-bold">Tambahkan</button>
      </div>
    </form>
  </div>
{/if}
