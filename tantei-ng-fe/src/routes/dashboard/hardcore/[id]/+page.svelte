<script lang="ts">
	import { fisherYatesShuffler, getRandomNum } from '$lib/aux/helper_functions';
	import { api } from '$lib/aux/route';
	import type { StudywordSchema } from '$lib/aux/schema.js';

	let { data } = $props();
	let itemsProxy = $state(
		data.payload?.studyset ? structuredClone(data.payload?.studyset.items) : []
	);
	let selectedAnswer = $state<StudywordSchema>();
	let optionItems = $state<StudywordSchema[]>([]);

	async function generateSequence() {
		if (!data.payload?.studyset) {
			console.log('Empty dude');
			return;
		}

		if (itemsProxy.length < 1) {
			console.log("It's empty blyat");
			itemsProxy = structuredClone(data.payload.studyset.items);

			let payload = {
				set_id: data._id,
				owner_id: data.user?.sub
			};

			const res = await api.post(`/tracker/remove_item`, payload);

			console.log(payload);
			console.log(res.data);
		}

		let diceNum: number = getRandomNum(0, itemsProxy.length - 1);
		selectedAnswer = itemsProxy[diceNum];
		let selectedAnswerProxy = itemsProxy[diceNum];
		itemsProxy.splice(diceNum, 1);

		let maxPoolLength = data.payload.studyset.items.length;
		diceNum = getRandomNum(Math.ceil(0.25 * maxPoolLength), maxPoolLength);

		let proxyArr: StudywordSchema[] = [];
		proxyArr = [];

		while (proxyArr.length < diceNum) {
			let rNum: number = getRandomNum(0, data.payload.studyset.items.length - 1);
			let selectedRandom = data.payload.studyset.items[rNum];
			if (!proxyArr.some((e) => e.kanji == selectedRandom.kanji)) {
				proxyArr.push(selectedRandom);
			} else {
				continue;
			}
		}

		let lastIndex: number = proxyArr.length - 1;

		if (!proxyArr.some((e) => e.kanji == selectedAnswerProxy.kanji)) {
			console.log('IT IS NOT INCLUDED WHAT THE FUCK????');
			proxyArr[lastIndex] = selectedAnswerProxy;
		}

		fisherYatesShuffler<StudywordSchema>(proxyArr);

		optionItems = proxyArr;
	}

	function checkClickedAnswer(ans: string) {
		if (ans == selectedAnswer?.kanji) {
			console.log('Correct ass hole');
			optionItems = [];
			generateSequence();
		} else {
			console.log('Nah, incorrect');
		}
	}
</script>

{#if data.payload?.studyset}
	<div class="flex flex-1">
		{#if selectedAnswer == null}
			{#if itemsProxy.length > 0}
				<div class="flex-1">
					<button onclick={() => generateSequence()}><p>Start</p></button>
					<p>Try generating an answer first</p>
				</div>
			{/if}
		{:else}
			<div class="flex-1">
				<p>{itemsProxy.length} / {data.payload?.studyset.items.length}</p>
			</div>
			<div class="flex flex-3 flex-col items-center">
				<p>Selected answer: {selectedAnswer.english}</p>
				<div>
					{#if itemsProxy.length > 0}
						{#each optionItems as item, index (index)}
							<button onclick={() => checkClickedAnswer(item.kanji)}>
								<p class="text-2xl">{item.kanji}</p>
							</button>
						{/each}
					{/if}
				</div>
			</div>
			<div class="flex-1"></div>
		{/if}
	</div>
{/if}
