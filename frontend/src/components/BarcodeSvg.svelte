<script lang="ts">
  import JsBarcode from 'jsbarcode';

  let {
    value,
    height = 38,
    lineColor = '#0F1115',
  }: {
    value: string;
    height?: number;
    lineColor?: string;
  } = $props();

  let svgEl: SVGSVGElement | undefined = $state();

  $effect(() => {
    if (!svgEl || !value) return;
    try {
      JsBarcode(svgEl, value, {
        format: 'CODE128',
        displayValue: false,
        height,
        margin: 0,
        width: 1.45,
        background: 'transparent',
        lineColor,
      });
    } catch {
      // ignore render error
    }
  });
</script>

<svg bind:this={svgEl} class="max-w-full" style={`height:${height}px;`}></svg>
