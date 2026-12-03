import type { StudywordSchema} from './schema';

// Min and max number is included as a possibilty
export function getRandomNum(min: number, max: number): number {
	return Math.floor(Math.random() * (max - min + 1)) + min;
}

// Yo credits yo Fisher-Yates man. Cool algorithm
export function fisherYatesShuffler<T>(items: T[]) {
	for (let i = items.length - 1; i > 0; i--) {
		const j = Math.floor(Math.random() * (i + 1));

		[items[i], items[j]] = [items[j], items[i]];
	}
}

export function regenerateSequence(
	originalArr: StudywordSchema[],
	clonedArr: StudywordSchema[],
	question: StudywordSchema,
	answers: StudywordSchema[]
): boolean {
	const returnValue: boolean = clonedArr.length < 1;

	if (!clonedArr.length) {
		console.log('Refilling...');
		clonedArr.push(...structuredClone(originalArr));
	}

	answers.length = 0;

	const io = clonedArr.length - 1;
	const jo = Math.floor(Math.random() * (io + 1));
	const so = clonedArr.splice(jo, 1)[0];

	question.furigana = so.furigana;
	question.kanji = so.kanji;
	question.latin = so.latin;
	question.translations = so.translations;

	answers.push(question);

	while (answers.length < 4) {
		const il = 3;
		const jl = Math.floor(Math.random() * (il + 1));
		const selectedRandom = originalArr[jl];

		let flag = true;

		if (answers.length) {
			answers.forEach((e) => {
				if (e.kanji == selectedRandom.kanji) {
					flag = false;
				}
			});
		}

		if (flag) {
			answers.push(selectedRandom);
		}
	}

	fisherYatesShuffler<StudywordSchema>(answers);

	return returnValue;
}

export function four4444(von: string[]): string {
	const maxIndex = von.length - 1;
	const index = Math.floor(Math.random() * (maxIndex + 1));

	return von[index];
}
