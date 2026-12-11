<script lang="ts">
  let {
    logoUrl = '',
    alt = 'SorakLive',
    size = 38,
    variant = 'dark',
  }: {
    logoUrl?: string;
    alt?: string;
    size?: number;
    variant?: 'dark' | 'light';
  } = $props();
</script>

{#if logoUrl}
  <div
    class="inline-flex items-center justify-center rounded-xl overflow-hidden shrink-0 border {variant === 'light'
      ? 'bg-white/10 border-white/20'
      : 'bg-white border-[#E6E1D6]'}"
    style={`width:${size}px;height:${size}px;`}
  >
    <img src={logoUrl} {alt} class="w-full h-full object-contain p-0.5" />
  </div>
{:else}
  <svg
    width={size}
    height={size}
    viewBox="0 0 64 64"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    class="shrink-0"
    aria-label={alt}
  >
    <rect width="64" height="64" rx="16" fill={variant === 'light' ? '#1E222B' : '#0F1115'} />
    <path
      d="M12 20a4 4 0 0 1 4-4h32a4 4 0 0 1 4 4v6.5a5.5 5.5 0 0 0 0 11V44a4 4 0 0 1-4 4H16a4 4 0 0 1-4-4v-6.5a5.5 5.5 0 0 0 0-11V20Z"
      fill="#FF4D2D"
    />
    <rect x="21" y="27" width="5" height="14" rx="2.5" fill="#C8F65E" />
    <rect x="29.5" y="21" width="5" height="22" rx="2.5" fill="#C8F65E" />
    <rect x="38" y="25" width="5" height="16" rx="2.5" fill="#C8F65E" />
  </svg>
{/if}
