<script lang="ts">
  import QRCode from 'qrcode';

  let {
    value,
    size = 136,
    darkColor = '#0F1115',
    lightColor = '#FFFFFF',
  }: {
    value: string;
    size?: number;
    darkColor?: string;
    lightColor?: string;
  } = $props();

  let svgHtml = $state('');

  $effect(() => {
    const payload = (value || 'SORAK').trim();
    QRCode.toString(payload, {
      type: 'svg',
      margin: 1,
      width: size,
      color: { dark: darkColor, light: lightColor },
    })
      .then((svg) => {
        svgHtml = svg;
      })
      .catch(() => {
        svgHtml = '';
      });
  });
</script>

<div
  class="inline-flex items-center justify-center rounded-xl overflow-hidden bg-white p-1.5 border border-[#E6E1D6]"
  style={`width:${size}px;height:${size}px;`}
>
  {@html svgHtml}
</div>
