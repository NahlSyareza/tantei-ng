import { api } from '$lib/aux/route';
import type { StudysetSchema } from '$lib/aux/schema';
import type { PageServerLoad } from './$types';
import { isAxiosError } from 'axios';

export const load: PageServerLoad = async ({ params, cookies }) => {
	const _id = params._id;
	const token = cookies.get('token');

	try {
		interface Res {
			message: string;
			payload: StudysetSchema;
		}

		const res = await api.get<Res>(`/studyset/${_id}`, {
			headers: { Authorization: 'Bearer ' + token }
		});

		return { _id, res: res.data.payload, token: token };
	} catch (e) {
		if (isAxiosError(e)) {
			console.error(e.message);
		}

		return {};
	}
};
