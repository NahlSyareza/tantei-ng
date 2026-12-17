<script lang="ts">
	import { api } from '$lib/route.js';
	import { goto } from '$app/navigation';
	import type { StudywordSchema } from '$lib/schema.js';
	import DeleteButton from '$lib/assets/DeleteButton.svelte';
	import { resolve } from '$app/paths';
	import ShowPassword from '$lib/assets/ShowPassword.svelte';
	import HidePassword from '$lib/assets/HidePassword.svelte';

	let { data } = $props();

	let studysetName = $state('');
	let studysetItems = $state<StudywordSchema[]>([
		{ kanji: '', furigana: '', latin: '', translations: [''] }
	]);

	function addItem() {
		studysetItems.push({ kanji: '', furigana: '', latin: '', translations: [''] });
	}

	function removeItem(index: number) {
		studysetItems.splice(index, 1);
	}

	async function queryInsert() {
		try {
			await api.post(
				'/studyset',
				{
					name: studysetName,
					items: studysetItems,
					owner: data.user?.sub
				},
				{
					headers: {
						'Content-Type': 'application/json',
						Authorization: 'Bearer ' + data.token
					}
				}
			);

			goto(resolve('/dashboard'));
		} catch (e) {
			console.error(e);
		}
	}

	async function handleFileChange(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];

		if (!file) {
			return;
		}

		studysetName = file.name;
		let objectString = await file.text();

		studysetItems = JSON.parse(objectString) as StudywordSchema[];

		input.value = '';
	}

	const itemRowTableClass = 'p-2 space-y-2';
	const itemInputClass = 'w-full flex-1 focus:border-b px-2 outline-none';

	let showBatchAddOptions = $state(false);
</script>

<div class="flex flex-1 flex-col p-3">
	<div class="space-y-2 p-2">
		<div class="flex items-center space-x-2">
			<p class="text-2xl font-semibold">Batch add</p>
			<label>
				<input class="sr-only" type="checkbox" bind:checked={showBatchAddOptions} />
				{#if showBatchAddOptions}
					<ShowPassword height="20" width="20" />
				{:else}
					<HidePassword height="20" width="20" />
				{/if}
			</label>
		</div>

		<a href={resolve(`/dashboard/create/studyset/batch`)} class="text-blue-500 underline">
			Click here
		</a>

		{#if showBatchAddOptions}
			<div class="rounded-xl bg-[#D5CEBE] p-2">
				<input
					type="file"
					accept=".txt,.json"
					onchange={handleFileChange}
					class="rounded-xl bg-[#8a2e32] p-2 text-white"
				/>
			</div>
		{/if}
	</div>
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

		<table>
			<tbody>
				<tr>
					<td class="w-5 p-2 text-xl font-semibold">No.</td>
					<td class="w-150 p-2 text-xl font-semibold">Kanji</td>
					<td class="w-150 p-2 text-xl font-semibold">Furigana</td>
					<td class="w-150 p-2 text-xl font-semibold">Latin</td>
					<td class="w-150 p-2 text-xl font-semibold">Translation</td>
					<td class="p-2"></td>
				</tr>
				{#each studysetItems as item, index (index)}
					<tr class="border-b">
						<td class={itemRowTableClass}>
							{index + 1}.
						</td>
						<td class={itemRowTableClass}>
							<input placeholder="Kanji" class={itemInputClass} bind:value={item.kanji} />
						</td>
						<td class={itemRowTableClass}>
							<input placeholder="Furigana" class={itemInputClass} bind:value={item.furigana} />
						</td>
						<td class={itemRowTableClass}>
							<input placeholder="Latin" class={itemInputClass} bind:value={item.latin} />
						</td>
						<td class={itemRowTableClass}>
							{#each item?.translations, index (index)}
								<div class="flex items-start space-x-4">
									<input
										placeholder="Translation"
										class={itemInputClass}
										bind:value={item.translations[index]}
									/>
									{#if item.translations.length > 1}
										<button
											class="rounded-xl bg-red-500 p-2 text-white"
											onclick={() => {
												item.translations.splice(index, 1);
											}}><DeleteButton height="20" width="20" stroke="white" /></button
										>
									{/if}
								</div>
							{/each}
							<button
								class="rounded-xl bg-yellow-500 p-2 text-white"
								onclick={() => {
									item.translations.push('');
								}}
							>
								Add Translation
							</button>
						</td>
						<td class={itemRowTableClass}>
							{#if studysetItems.length > 1}
								<button onclick={() => removeItem(index)} class="rounded-xl bg-red-500 p-2">
									<DeleteButton height="20" width="20" stroke="white" />
								</button>
							{/if}
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
	<div class="mt-4 flex flex-col items-start space-y-2">
		<button class="rounded-xl bg-yellow-500 p-2 text-white" onclick={addItem}>Add Item</button>
		<button class="rounded-xl bg-green-500 p-2 text-white" onclick={queryInsert}>Create</button>
	</div>
</div>
