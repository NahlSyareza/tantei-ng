import type { PageServerLoad } from './$types';
import { api } from '$lib/aux/route';
import type { StudysetSchema } from '$lib/aux/schema';
import { redirect } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ params, cookies }) => {
	const id = params.id;
	const token = cookies.get('token') ?? '';

	if (!token.length) {
		redirect(303, '/login');
	}

	try {
		interface Res {
			message: string;
			payload: StudysetSchema;
		}

		const res = await api.get<Res>(`/studyset/${id}`, {
			headers: { Authorization: 'Bearer ' + token }
		});

		// console.log(res.data.items);

		return {
			_id: id,
			payload: {
				studyset: res.data.payload
			}
		};
	} catch (e) {
		console.error(e);

		return {};
	}
};
