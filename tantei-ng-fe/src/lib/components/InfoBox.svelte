<script lang="ts">
	import { infoBoxContent, infoBoxShow } from '$lib/crossover';

	let mX = $state(0);
	let mY = $state(0);
</script>

<svelte:window
	onmousemove={(e) => {
		mX = e.clientX;
		mY = e.clientY;
	}}
/>

{#if $infoBoxShow}
	<div
		class="pointer-events-none fixed rounded-xl bg-[#8a2e32] p-2"
		style="transform: translate({mX + 12}px, {mY + 12}px)"
	>
		<p class=" text-md font-noto-sans-jp font-semibold text-white">
			{$infoBoxContent}
		</p>
	</div>
{/if}
