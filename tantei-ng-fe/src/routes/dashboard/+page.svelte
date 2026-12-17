<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import EditButton from '$lib/assets/EditButton.svelte';
	import RefreshButton from '$lib/assets/RefreshButton.svelte';
	import { api } from '$lib/route.js';
	import type { StudysetSchema } from '$lib/schema.js';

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

	function checkDone(_id: string): boolean {
		return (
			!data.payload.tracker.remaining_sets.includes(_id) &&
			data.payload.tracker.tracked_sets.includes(_id)
		);
	}

	function checkNotDone(_id: string): boolean {
		return (
			data.payload.tracker.remaining_sets.includes(_id) &&
			data.payload.tracker.remaining_sets.includes(_id)
		);
	}

	function checkUntracked(_id: string): boolean {
		return !data.payload.tracker.tracked_sets.includes(_id);
	}

	async function queryResetTracker() {
		try {
			await api.put('/tracker/reset', {}, { headers: { Authorization: 'Bearer ' + data.token } });
		} catch (e) {
			console.error(e);
		}

		await invalidateAll();
	}

	function findCorrespondingStudyset(_id: string): StudysetSchema | null {
		let foundables: StudysetSchema | null = null;

		data.payload.studyset_arr.find((v) => {
			if (v._id == _id) {
				foundables = v;
			}
		});

		return foundables;
	}
</script>

<div class="flex flex-1 flex-col space-y-6 p-6">
	<div class="flex space-x-2">
		<p class="text-2xl font-semibold">Tracker Statistics</p>
		<a href={resolve('/dashboard/edit/tracker')} class="rounded-xl bg-yellow-500 p-2">
			<EditButton height="20" width="20" stroke="white" />
		</a>
		<button onclick={queryResetTracker} class="rounded-xl bg-red-500 p-2">
			<RefreshButton height="20" width="20" stroke="white" />
		</button>
	</div>

	<div class="flex w-fit flex-col rounded-xl bg-[#D5CEBE] p-4">
		<p class="text-xl font-semibold">Remaining:</p>
		{#if !data.payload.tracker.remaining_sets.length}
			<p class="text-xl font-semibold">Mission complete!</p>
		{:else}
			<ul>
				{#each data.payload.tracker.remaining_sets as item, index (index)}
					<li class="flex space-x-2">
						<p class="text-xl">
							({findCorrespondingStudyset(item) ? findCorrespondingStudyset(item)?.name : ''})
						</p>
						<p class="text-xl">{item}</p>
					</li>
				{/each}
			</ul>
		{/if}
	</div>
</div>
<div class="flex flex-1 flex-col space-y-6 p-6">
	<p class="text-2xl font-semibold">Reading</p>
	<div class="flex flex-wrap gap-5">
		{#each data.payload.studyset_arr as item, index (index)}
			<a
				href={resolve(`/dashboard/${item._id}`)}
				class="flex h-50 w-50 items-center justify-center rounded-xl bg-[#D5CEBE] p-2"
			>
				<p
					title={checkUntracked(item._id)
						? 'This set is not inside the tracked list!'
						: checkDone(item._id)
							? 'You have done this set today!'
							: 'You have not done this set today!'}
					class="rounded-xl p-2 text-center text-2xl font-semibold text-wrap break-after-all"
					class:text-green-800={checkDone(item._id)}
					class:bg-green-200={checkDone(item._id)}
					class:text-yellow-800={checkNotDone(item._id)}
					class:bg-yellow-200={checkNotDone(item._id)}
					class:text-red-800={checkUntracked(item._id)}
					class:bg-red-200={checkUntracked(item._id)}
				>
					{item.name}
				</p>
			</a>
		{/each}
		<a
			href={resolve('/dashboard/create/studyset')}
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
