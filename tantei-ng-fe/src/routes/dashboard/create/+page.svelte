<script lang="ts">
	import { api } from '../../../lib/aux/route.js';
	import { type Studyword } from '../../../lib/aux/data_interfaces.js';
	import { invalidateAll } from '$app/navigation';

	let { data } = $props();

	let studysetName = $state('');
	let studysetItems = $state<Studyword[]>([{ kanji: '', furigana: '', latin: '', english: '' }]);

	function handleAddNgItem() {
		studysetItems.push({ kanji: '', furigana: '', latin: '', english: '' });
	}

	// function handleRemoveNgItem() {
	// 	if (studysetItems.length > 1) {
	// 		studysetItems.pop();
	// 	}
	// }

	function handleRemoveNgItem(index: number) {
		studysetItems.splice(index, 1);
	}

	async function queryInsert() {
		try {
			const res = await api.post(
				'/studyset',
				{
					name: studysetName,
					items: studysetItems,
					// Stil hardcoded, not good
					owner: '6a74bac987651dbbb3c2e71f'
				},
				{
					headers: {
						'Content-Type': 'application/json',
						Authorization: 'Bearer ' + data.token
					}
				}
			);

			console.log(res.data);

			await invalidateAll();
		} catch (e) {
			console.error(e);
		}
	}
</script>

<div class="flex flex-1 flex-col p-3">
	<div class="mb-2 space-y-2 p-2">
		<p class="text-2xl font-semibold">Set Name</p>
		<input
			type="text"
			bind:value={studysetName}
			placeholder="Insert name"
			class="flex border-b outline-none"
		/>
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
		{#each studysetItems as item, index (index)}
			<div class="flex items-end space-x-2">
				<p class="w-8 text-end">{index + 1}.</p>
				<input
					class="flex-1 border-b px-2 outline-none"
					type="text"
					placeholder="Kanji"
					bind:value={item.kanji}
				/>
				<input
					class="flex-1 border-b px-2 outline-none"
					type="text"
					placeholder="Furigana"
					bind:value={item.furigana}
				/>
				<input
					class="flex-1 border-b px-2 outline-none"
					type="text"
					placeholder="Latin"
					bind:value={item.latin}
				/>
				<input
					class="flex-1 border-b px-2 outline-none"
					type="text"
					placeholder="English"
					bind:value={item.english}
				/>
				{#if studysetItems.length > 1}
					<button
						class="w-30 rounded-xl bg-red-500 p-2 text-white"
						onclick={() => handleRemoveNgItem(index)}>Remove Item</button
					>
				{:else}
					<div class="w-30"></div>
				{/if}
			</div>
		{/each}
	</div>
	<div class="mt-4 flex flex-col items-start space-y-2">
		<button class="rounded-xl bg-yellow-500 p-2 text-white" onclick={handleAddNgItem}
			>Add Item</button
		>
		<button class="rounded-xl bg-green-500 p-2 text-white" onclick={queryInsert}>Create</button>
	</div>
</div>
