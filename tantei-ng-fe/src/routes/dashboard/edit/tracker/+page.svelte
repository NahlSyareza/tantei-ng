<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { api } from '$lib/route.js';
	import type { StudysetSchema } from '$lib/schema.js';

	let { data } = $props();

	let trackerMutable = $state(data.payload.tracker);

	function addToTrackedSets(_id: string) {
		trackerMutable.tracked_sets.push(_id);
	}

	async function queryUpdateTracker() {
		try {
			await api.put(
				'/tracker',
				{
					tracked_sets: trackerMutable.tracked_sets
				},
				{ headers: { Authorization: 'Bearer ' + data.token } }
			);

			goto(resolve('/dashboard'));
		} catch (e) {
			console.error(e);
		}
	}

	function findCorrespondingStudyset(_id: string): StudysetSchema | null {
		let foundables: StudysetSchema | null = null;

		data.payload.owned_studyset.find((v) => {
			if (v._id == _id) {
				foundables = v;
			}
		});

		return foundables;
	}
</script>

<div class="flex flex-1 flex-col items-start space-y-4 p-2">
	<p class="text-3xl font-semibold">Edit Tracker</p>

	<div class="space-y-2">
		<p class="text-xl font-semibold">Currently tracked sets</p>
		<ol class="space-y-4 p-2">
			{#each trackerMutable.tracked_sets as item, index (index)}
				<li>
					<button
						class="font-semibold text-sky-600 text-xl"
						onclick={() => {
							trackerMutable.tracked_sets.splice(index, 1);
						}}
					>
						({findCorrespondingStudyset(item) ? findCorrespondingStudyset(item)?.name : ''}) {item}
					</button>
				</li>
			{/each}
		</ol>
	</div>

	<div class="space-y-2">
		<p class="text-xl font-semibold">Owned sets</p>
		<ol class="space-y-4 p-2">
			{#each data.payload.owned_studyset as item, index (index)}
				<li>
					<button
						class="text-xl"
						onclick={() => addToTrackedSets(item._id)}
						class:text-green-600={trackerMutable.tracked_sets.includes(item._id)}
						class:font-semibold={trackerMutable.tracked_sets.includes(item._id)}
					>
						({item.name}) {item._id}
						<!-- <p class="text-green-600"> -->
						<!-- {trackerMutable.tracked_sets.includes(item._id) ? '(already tracked)' : ''} -->
						<!-- </p> -->
					</button>
				</li>
			{/each}
		</ol>
	</div>

	<button class="rounded-xl bg-[#8a2e32] p-2 font-semibold text-white" onclick={queryUpdateTracker}
		>Update</button
	>
</div>
