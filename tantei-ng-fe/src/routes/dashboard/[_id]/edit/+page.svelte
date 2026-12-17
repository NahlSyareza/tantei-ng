<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import DeleteButton from '$lib/assets/DeleteButton.svelte';
	import type { StudywordSchema } from '$lib/schema';
	import { api } from '$lib/route';

	let { data } = $props();

	let items: StudywordSchema[] = $state(data.res!.items);
	let name: string = $state(data.res!.name);

	function addItem() {
		items.push({ kanji: '', furigana: '', latin: '', translations: [''] });
	}

	function removeItem(index: number) {
		items.splice(index, 1);
	}

	async function updateStudyset() {
		try {
			const res = await api.put(
				`/studyset`,
				{
					_id: data._id,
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

			goto(resolve(`/dashboard/${data._id}`));
		} catch (e) {
			console.error(e);
		}
	}

	const itemRowTableClass = 'p-2 space-y-2';
	const itemInputClass = 'w-full flex-1 focus:border-b px-2 outline-none';
</script>

<div class="flex flex-1 flex-col">
	<div class="mb-2 space-y-2 p-2">
		<p class="text-2xl font-semibold">Studyset name</p>
		<input name="name" placeholder="name" bind:value={name} class="flex border-b outline-none" />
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
				{#if items != null}
					{#each items as item, index (index)}
						<tr class="border-b">
							<td class={itemRowTableClass}>
								{index + 1}.
							</td>
							<td class={itemRowTableClass}>
								<input placeholder="kanji" class={itemInputClass} bind:value={item.kanji} />
							</td>
							<td class={itemRowTableClass}>
								<input placeholder="kanji" class={itemInputClass} bind:value={item.furigana} />
							</td>
							<td class={itemRowTableClass}>
								<input placeholder="kanji" class={itemInputClass} bind:value={item.latin} />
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
								<button onclick={() => removeItem(index)} class="rounded-xl bg-red-500 p-2">
									<DeleteButton height="20" width="20" stroke="white" />
								</button>
							</td>
						</tr>
					{/each}
				{/if}
			</tbody>
		</table>
	</div>

	<div class="flex flex-col items-start space-y-2 p-2">
		<button class="rounded-xl bg-yellow-500 p-2 text-white" onclick={addItem}> Add Item </button>
		<button class="rounded-xl bg-green-500 p-2 text-white" onclick={updateStudyset}>
			Update Studyset
		</button>
	</div>
</div>
