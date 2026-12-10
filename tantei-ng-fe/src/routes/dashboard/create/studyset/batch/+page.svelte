<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { api } from '$lib/route';
	import type { StudysetSchema } from '$lib/schema.js';

	let fileName = $state('');
	let fileContent = $state('');

	let isLoading = $state(false);

	let { data } = $props();

	async function handleFileChange(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];

		if (!file) {
			return;
		}

		fileName = file.name;
		fileContent = await file.text();

		input.value = '';
	}

	async function handleCreateStudyset() {
		isLoading = true;

		let fc = JSON.parse(fileContent) as StudysetSchema;

		console.log(fc.items);

		try {
			await api.post(
				'/studyset',
				{
					name: fc.name,
					items: fc.items
				},
				{ headers: { Authorization: 'Bearer ' + data.token } }
			);

			goto(resolve('/dashboard'));
		} catch (e) {
			console.error(e);
		}

		isLoading = false;
	}
</script>

{#if isLoading}
	<div class="fixed h-screen w-screen bg-gray-500/75"></div>
{/if}

<div class="flex-1 space-y-2 p-2">
	<input
		type="file"
		accept=".txt,.json"
		onchange={handleFileChange}
		class="rounded-xl bg-[#8a2e32] p-2 text-white"
	/>

	<p class="">
		File name: {fileName}
	</p>
	<p>Contents:</p>

	{#if fileContent.length}
		<p>{JSON.stringify(JSON.parse(fileContent), null, 2)}</p>
		<button class="rounded-xl bg-[#8a2e32] p-2 px-4 text-white" onclick={handleCreateStudyset}> Try </button>
	{/if}
</div>
