<script lang="ts">
	import { api } from '$lib/route';
	import { resolve } from '$app/paths';
	import { fisherYatesShuffler, getRandomNum } from '$lib/helper_functions';
	import { isAxiosError } from 'axios';
	import { goto } from '$app/navigation';
	import type { StudywordSchema } from '$lib/schema';
	import DeleteButton from '$lib/assets/DeleteButton.svelte';
	import PlayButton from '$lib/assets/PlayButton.svelte';
	import EditButton from '$lib/assets/EditButton.svelte';
	import HardcoreButton from '$lib/assets/HardcoreButton.svelte';
	import { onMount } from 'svelte';

	let { data } = $props();
	let selectedAnswer = $state<StudywordSchema | null>(null);
	let availableAnswers: StudywordSchema[] = $state([]);
	let hasStarted: boolean = $state(false);
	let itemsProxy: StudywordSchema[] = $state(
		data.payload?.studyset.items ? structuredClone(data.payload?.studyset.items) : []
	);

	async function generateNewSequence() {
		if (!data.payload?.studyset.items || !itemsProxy) {
			return;
		}

		if (itemsProxy.length < 1) {
			itemsProxy = structuredClone(data.payload?.studyset.items);

			let payload = {
				set_id: data._id,
				owner_id: data.user?.sub
			};

			await api.post(`/tracker/remove_item`, payload, {
				headers: {
					Authorization: 'Bearer ' + data.token
				}
			});
		}

		let randomNumber: number = getRandomNum(0, itemsProxy.length - 1);
		selectedAnswer = itemsProxy[randomNumber];
		let selectedAnswerProxy: StudywordSchema = itemsProxy[randomNumber];
		itemsProxy.splice(randomNumber, 1);

		let availableAnswersProxy: StudywordSchema[] = [];
		availableAnswersProxy = [];

		while (availableAnswersProxy.length < 4) {
			let randomNumber: number = getRandomNum(0, data.payload?.studyset.items.length - 1);
			let rolledItem: StudywordSchema = data.payload?.studyset.items[randomNumber];
			if (!availableAnswersProxy.some((e) => e.kanji == rolledItem.kanji)) {
				availableAnswersProxy.push(rolledItem);
			}
		}

		if (!availableAnswersProxy.some((e) => e.kanji == selectedAnswerProxy.kanji)) {
			let lastIndex: number = availableAnswersProxy.length - 1;
			availableAnswersProxy[lastIndex] = selectedAnswerProxy;
		}

		fisherYatesShuffler<StudywordSchema>(availableAnswersProxy);

		availableAnswers = availableAnswersProxy;
	}

	function handleStartButton() {
		if (!data.payload?.studyset.items) {
			return;
		}

		if (data.payload?.studyset.items.length < 4) {
			console.log('Items must be AT LEATST 5');
			return;
		}

		generateNewSequence();
		hasStarted = true;
	}

	function handleAnswerButtonClick(answer: string) {
		if (selectedAnswer!.translations === answer) {
			generateNewSequence();
		}
	}

	let practiceMode = $state(false);

	function getStyle(item: StudywordSchema) {
		if (practiceMode) {
			if (item.translations === selectedAnswer!.translations) {
				return 'flex flex-1 text-2xl flex-1 rounded-xl bg-green-600 justify-center items-center';
			} else {
				return 'flex flex-1 text-2xl flex-1 rounded-xl bg-red-600 justify-center items-center';
			}
		}

		return 'flex flex-1 text-2xl rounded-xl bg-[#D5CEBE] justify-center items-center';
	}

	// qdt for Question Display Type
	let questionDisplayType = $state('');

	function getQuestionDisplayType(item: StudywordSchema) {
		if (questionDisplayType == 'furigana') {
			return item.furigana;
		}

		if (questionDisplayType == 'kanji') {
			return item.kanji;
		}

		return item.translations;
	}

	// adt for Answer Display Type
	let answerDisplayType = $state('');

	function getAnswerDisplayType(item: StudywordSchema) {
		if (answerDisplayType == 'furigana') {
			return item.furigana;
		}

		if (answerDisplayType == 'kanji') {
			return item.kanji;
		}

		return item.translations;
	}

	onMount(() => {
		answerDisplayType = localStorage.getItem('adt') ?? 'kanji';
		questionDisplayType = localStorage.getItem('qdt') ?? 'translations';
	});

	async function queryDelete() {
		try {
			const res = await api.delete(`/studyset/${data._id}`, {
				headers: {
					Authorization: 'Bearer ' + data.token
				}
			});

			if (res.status == 200) {
				goto(resolve('/dashboard'));
			}
		} catch (e) {
			if (isAxiosError(e)) {
				console.error(e);
			}
		}
	}
</script>

{#if data.payload?.studyset.items}
	<div class="flex flex-1">
		<!-- {#if data.payload?.studyset.items.length > 0}{:else}{/if} -->

		{#if !hasStarted}
			<div class="flex flex-1 flex-col">
				<div class="mb-10 flex flex-col rounded-b-2xl bg-[#E6E3D1]">
					<div class="flex flex-col items-center justify-center space-y-4 p-8">
						<p class="text-4xl font-bold">{data.payload?.studyset.name}</p>
						<p class="text-2xl font-bold">{data.payload?.studyset.items.length} words</p>
					</div>
					<div class="flex items-center justify-center space-x-8 p-8">
						<button onclick={handleStartButton} class="rounded-full bg-green-600 p-4">
							<PlayButton height="35" width="35" stroke="white" />
						</button>

						<a href={resolve(`/dashboard/${data._id}/edit`)} class="rounded-full bg-yellow-600 p-4">
							<EditButton height="35" width="35" stroke="white" />
						</a>

						<button onclick={queryDelete} class="rounded-full bg-red-600 p-4">
							<DeleteButton height="35" width="35" stroke="white" />
						</button>

						<a
							href={resolve(`/dashboard/${data._id}/hardcore`)}
							class="rounded-full bg-purple-600 p-4"
						>
							<HardcoreButton width="35" height="35" stroke="white" />
						</a>
					</div>
				</div>

				<div class="mb-8 flex flex-wrap justify-center gap-5">
					{#each data.payload?.studyset.items as item, index (index)}
						<div
							class="flex h-50 w-50 flex-col items-center justify-center rounded-xl bg-[#D5CEBE]"
						>
							<p class="text-2xl font-semibold">{item.kanji}</p>
							<p class="text-center text-xl font-semibold">({item.translations})</p>
						</div>
					{/each}
				</div>
			</div>
		{:else}
			<div class="flex flex-1 flex-col space-y-4 p-2">
				<p class="rounded-xl bg-[#D5CEBE] p-2 font-semibold">
					{itemsProxy.length} / {data.payload?.studyset.items.length}
				</p>
				<select
					class="rounded-xl bg-[#8a2e32] p-2 text-white focus:outline-none"
					bind:value={questionDisplayType}
					onclick={() => {
						localStorage.setItem('qdt', questionDisplayType);
					}}
				>
					<option value="kanji"> Kanji </option>
					<option value="furigana"> Furigana </option>
					<option value="translations"> English </option>
				</select>
				<select
					class="rounded-xl bg-[#8a2e32] p-2 text-white focus:outline-none"
					bind:value={answerDisplayType}
					onclick={() => {
						localStorage.setItem('adt', answerDisplayType);
					}}
				>
					<option value="kanji"> Kanji </option>
					<option value="furigana"> Furigana </option>
					<option value="translations"> English </option>
				</select>
				<div class="flex justify-start">
					<button
						class:bg-slate-600={practiceMode}
						class:text-white={practiceMode}
						class:bg-slate-300={!practiceMode}
						class="rounded-xl p-2"
						onclick={() => {
							practiceMode = !practiceMode;
						}}
					>
						Practice mode ({practiceMode ? 'On' : 'Off'})
					</button>
				</div>
			</div>
			<div class="flex flex-3 flex-col">
				<div class="m-4 flex flex-1">
					<div
						class="flex flex-1 flex-col items-center justify-center space-y-2 rounded-xl bg-[#D5CEBE]"
					>
						<p class="text-4xl font-semibold">{getQuestionDisplayType(selectedAnswer!)}</p>
						{#if practiceMode}
							<p class="text-2xl font-semibold">{selectedAnswer?.furigana}</p>
						{/if}
					</div>
				</div>
				<div class="m-4 grid flex-1 grid-cols-2 gap-4">
					{#each availableAnswers as item, index (index)}
						<button
							onclick={() => handleAnswerButtonClick(item.translations)}
							class={getStyle(item)}
						>
							<p class="text-3xl font-semibold">{getAnswerDisplayType(item)}</p>
						</button>
					{/each}
				</div>
				{#if data.isMobile}
					<div class="flex-1"></div>
				{/if}
			</div>
			{#if !data.isMobile}
				<div class="flex-1"></div>
			{/if}
		{/if}
	</div>
{/if}
