<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import type { Studyword } from '../../../../lib/aux/data_interfaces';
	import { api } from '../../../../lib/aux/route';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let items: Studyword[] = $state(data.res!.items);
	let name: string = $state(data.res!.name);

	function addItem() {
		items.push({ kanji: '', furigana: '', latin: '', english: '' });
	}

	function removeItem(index: number) {
		items.splice(index, 1);
	}

	async function updateStudyset() {
		try {
			const res = await api.put(
				`/studyset/${data.id}`,
				{
					name: name,
					items: items
				},
				{
					headers: {
						'Content-Type': 'application/json',
						Authorization: 'Bearer ' + data.token
					}
				}
			);

			console.log(res.data);

			goto(resolve(`/dashboard/${data.id}`));
		} catch (e) {
			console.error(e);
		}
	}
</script>

<div class="flex flex-1 flex-col">
	<div class="mb-2 space-y-2 p-2">
		<p class="text-2xl font-semibold">Studyset name</p>
		<input name="name" placeholder="name" bind:value={name} class="flex border-b outline-none" />
	</div>
	<div class="space-y-2 p-2">
		<p class="text-2xl font-semibold">Items</p>
		<div class="flex items-end space-x-2">
			<p class="w-8 text-xl font-semibold">No.</p>
			<p class="flex-1 px-2 text-xl font-semibold">Kanji</p>
			<p class="flex-1 px-2 text-xl font-semibold">Furigana</p>
			<p class="flex-1 px-2 text-xl font-semibold">Latin</p>
			<p class="flex-1 px-2 text-xl font-semibold">Translation</p>
			<p class="w-30"></p>
		</div>
		{#if items != null}
			{#each items as item, index (index)}
				<!-- <p>{item.kanji}</p> -->
				<div class="flex items-end space-x-2">
					<p class="w-8 text-end">{index + 1}.</p>
					<input
						placeholder="kanji"
						class="flex-1 border-b px-2 outline-none"
						bind:value={item.kanji}
					/>
					<input
						placeholder="furigana"
						class="flex-1 border-b px-2 outline-none"
						bind:value={item.furigana}
					/>
					<input
						placeholder="latin"
						class="flex-1 border-b px-2 outline-none"
						bind:value={item.latin}
					/>
					<input
						placeholder="english"
						class="flex-1 border-b px-2 outline-none"
						bind:value={item.english}
					/>
					<button
						onclick={() => removeItem(index)}
						class="w-30 rounded-xl bg-red-500 p-2 text-white">Remove Item</button
					>
				</div>
			{/each}
		{/if}
	</div>

	<div class="flex flex-col items-start space-y-2 p-2">
		<button class="rounded-xl bg-yellow-500 p-2 text-white" onclick={addItem}>Add Item</button>
		<button class="rounded-xl bg-green-500 p-2 text-white" onclick={updateStudyset}
			>Update Studyset</button
		>
	</div>
</div>
