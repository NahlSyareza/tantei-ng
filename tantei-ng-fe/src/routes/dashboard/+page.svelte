<script lang="ts">
	import { resolve } from '$app/paths';

	let { data } = $props();

	let samplePatternRecognition = [
		{
			name: 'PR1'
		},
		{
			name: 'PR2'
		},
		{
			name: 'PR3'
		},
		{
			name: 'PR4'
		}
	];
</script>

<div class="flex flex-1 flex-col space-y-6 p-6">
	<p class="text-2xl font-semibold">Recap</p>
	<div class="flex w-1/2 bg-amber-400">
		<div class="flex flex-1 flex-col items-end bg-red-200">
			<p>Remaining</p>
		</div>
		<div class="flex flex-1 flex-col bg-blue-200">
			<p>Remains</p>
		</div>
	</div>
</div>
<div class="flex flex-1 flex-col space-y-6 p-6">
	<p class="text-2xl font-semibold">Reading</p>
	<div class="flex flex-wrap gap-5">
		{#each data.payload.studyset_arr as item, index (index)}
			<a
				href={resolve(`/dashboard/${item._id}`)}
				class="flex h-50 w-50 items-center justify-center rounded-xl bg-[#D5CEBE]"
			>
				<p class="text-center text-2xl font-semibold">{item.name}</p>
			</a>
		{/each}
		<a
			href={resolve('/dashboard/create')}
			class="flex h-50 w-50 items-center justify-center rounded-xl bg-[#E6E3D1]"
		>
			<p class="text-4xl font-semibold">+</p>
		</a>
	</div>
</div>
<div class="flex flex-1 flex-col space-y-6 p-6">
	<p class="text-2xl font-semibold">Pattern Recognition</p>
	<div class="flex flex-wrap gap-5">
		{#each samplePatternRecognition as { name } (name)}
			<div class="flex h-50 w-50 items-center justify-center rounded-xl bg-[#D5CEBE]">
				<p class="text-2xl font-semibold">{name}</p>
			</div>
		{/each}
		<div class="flex h-50 w-50 items-center justify-center rounded-xl bg-[#E6E3D1]">
			<p class="text-4xl font-semibold">+</p>
		</div>
	</div>
</div>
