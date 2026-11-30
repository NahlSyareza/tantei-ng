import type { PageServerLoad } from './$types';
import { api } from '$lib/route';
import { isAxiosError } from 'axios';
import { redirect } from '@sveltejs/kit';
import type { StudysetSchema, TrackerSchema } from '$lib/schema';
// import type { Studyset } from '$lib/aux/data_interfaces';

export const load: PageServerLoad = async ({ cookies }) => {
	const token = cookies.get('token') ?? '';

	interface DataSchema {
		payload: {
			studyset_arr: StudysetSchema[];
			tracker: TrackerSchema;
		};
	}

	const data: DataSchema = {
		payload: {
			studyset_arr: [],
			tracker: {
				_id: '',
				owner: '',
				refresh_type: '',
				last_time: '',
				remaining_sets: [],
				tracked_sets: []
			}
		}
	};

	if (!token.length) {
		redirect(303, '/');
	}

	try {
		interface Res {
			message: string;
			payload: TrackerSchema;
		}

		const res = await api.get<Res>('/tracker', { headers: { Authorization: 'Bearer ' + token } });

		data.payload.tracker = res.data.payload;
	} catch (error) {
		if (isAxiosError(error)) {
			console.error(error.message);
		}
	}

	try {
		interface Res {
			message: string;
			payload: StudysetSchema[];
		}

		const res = await api.get<Res>('/studyset/owned', {
			headers: {
				Authorization: 'Bearer ' + token
			}
		});

		data.payload.studyset_arr = res.data.payload;
	} catch (error) {
		if (isAxiosError(error)) {
			console.error(error.message);
		}
	}

	return data;
};
