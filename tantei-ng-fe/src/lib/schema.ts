export interface JWTSchema {
	exp: number;
	iat: number;
	iss: string;
	name: string;
	sub: string;
}

export interface StudywordSchema {
	kanji: string;
	furigana: string;
	latin: string;
	translations: string[];
}

export interface StudysetSchema {
	_id: string;
	owner: string;
	name: string;
	items: StudywordSchema[];
}

export interface TrackerSchema {
	_id: string;
	owner: string;
	remaining_sets: string[];
	tracked_sets: string[];
	last_time: string | null;
	refresh_type: string;
}

// export interface StudywordSchemaNG {
// 	kanji: string;
// 	furigana: string;
// 	latin: string;
// 	translations: string[];
// }

// export interface StudysetSchemaNG {
// 	_id: string;
// 	owner: string;
// 	name: string;
// 	items: StudywordSchemaNG[];
// }