<script lang="ts">
	import { four4444, regenerateSequence } from '$lib/helper_functions.js';
	import type { StudywordSchema } from '$lib/schema.js';

	let { data } = $props();

	let bountyHunter = $state(data.payload?.studyset.items ?? []);
	let cloneTrooper = $state(structuredClone(data.payload?.studyset.items ?? []));

	let question: StudywordSchema = $state({
		furigana: '',
		latin: '',
		kanji: '',
		translations: ['']
	});

	let answers: StudywordSchema[] = $state([]);

	function cliquer() {
		// if (!cloneTrooper.length) {
		// 	console.log('Reloading, cover me!');
		// 	cloneTrooper = structuredClone($state.snapshot(bountyHunter));
		// }

		answers = [];

		// let proxyAnswers: StudywordSchema[] = [];
		regenerateSequence($state.snapshot(bountyHunter), cloneTrooper, question, answers);

		// console.log(proxyAnswers);

		// answers = proxyAnswers;
	}

	function crossCheck(item: StudywordSchema) {
		if (item == question) {
			console.log('Correct mfer');
		}
	}
</script>

<div class="flex-1 space-y-4">
	<p>{cloneTrooper?.length} / {bountyHunter.length}</p>
	<p>Question</p>
	<p>{question.kanji}</p>
	<p>Answers</p>
	{#each answers as item, index (index)}
		<button
			class="block"
			onclick={() => {
				crossCheck(item);
			}}>{four4444(item.translations)}</button
		>
	{/each}
	<button class="rounded-xl border p-2" onclick={cliquer}>Next</button>
</div>
