import type { PageServerLoad } from './$types';
import { api } from '../../../../aux/route';
import type { Studyset } from '../../../../aux/data_interfaces';
import { isAxiosError } from 'axios';

export const load: PageServerLoad = async ({ params, cookies }) => {
	const id = params.id;
	const token = cookies.get('token');

	try {
		const res = await api.get<Studyset>(`/studyset/${id}`, {
			headers: { Authorization: 'Bearer ' + token }
		});

		console.log(res.data);

		return { id: id, res: res.data, token: token };
	} catch (e) {
		if (isAxiosError(e)) {
			console.error(e.message);
		}

		return {};
	}
};
