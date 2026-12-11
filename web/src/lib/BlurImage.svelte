<script lang="ts">
	import { decode } from 'blurhash';

	let { src, blurhash = '', alt = '', class: className = '' }: { src: string; blurhash?: string; alt?: string; class?: string } = $props();

	let loaded = $state(false);
	// A cached image loads almost at once and shows without the fade.
	const start = performance.now();
	let fade = $state(true);

	function show() {
		fade = performance.now() - start > 200;
		loaded = true;
	}

	function paint(canvas: HTMLCanvasElement, hash: string) {
		const pixels = decode(hash, 32, 32);
		const ctx = canvas.getContext('2d')!;
		const image = ctx.createImageData(32, 32);
		image.data.set(pixels);
		ctx.putImageData(image, 0, 0);
	}
</script>

<div class="relative overflow-hidden bg-raised {className}">
	{#if blurhash && !loaded}
		<canvas width="32" height="32" class="absolute inset-0 h-full w-full" aria-hidden="true" {@attach (c) => paint(c, blurhash)}></canvas>
	{/if}
	<img {src} {alt} loading="lazy" onload={show} class="relative h-full w-full object-cover {fade ? 'transition-opacity' : ''} {loaded ? 'opacity-100' : 'opacity-0'}" />
</div>
