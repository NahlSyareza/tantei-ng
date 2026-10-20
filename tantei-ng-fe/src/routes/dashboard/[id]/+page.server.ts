import type { PageServerLoad } from './$types';
import { api } from '$lib/aux/route';
import type { Studyset } from '$lib/aux/data_interfaces';
import { isAxiosError } from 'axios';

export const load: PageServerLoad = async ({ params, cookies }) => {
	const id = params.id;
	const token = cookies.get('token');

	try {
		const res = await api.get<Studyset>(`/studyset/${id}`, {
			headers: {
				Authorization: 'Bearer ' + token
			}
		});

		return { id: id, res: res.data, token: token };
	} catch (error) {
		if (isAxiosError(error)) {
			console.error(error.message);
		}

		return { id: id, res: null };
	}
};
