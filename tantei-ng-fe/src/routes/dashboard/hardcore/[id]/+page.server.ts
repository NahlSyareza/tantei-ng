import type { PageServerLoad } from './$types';
import { api } from '$lib/aux/route';
import type { Studyset } from '$lib/aux/data_interfaces';

export const load: PageServerLoad = async ({ params, cookies }) => {
	const id = params.id;
	const token = cookies.get('token');

	try {
		const res = await api.get<Studyset>(`/studyset/${id}`, {
			headers: { Authorization: 'Bearer ' + token }
		});

		console.log(res.data.items);

		return { id: id, res: res.data };
	} catch (e) {
		console.error(e);

		return { res: null };
	}
};
