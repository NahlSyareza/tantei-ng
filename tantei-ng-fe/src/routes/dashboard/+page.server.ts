import type { PageServerLoad } from './$types';
import { api } from '$lib/aux/route';
import { isAxiosError } from 'axios';

export const load: PageServerLoad = async ({ cookies }) => {
	const token = cookies.get('token');

	try {
		// let data;
		const res = await api.get('/studysets', {
			headers: {
				Authorization: 'Bearer ' + token
			}
		});

		// console.log(res.data);
		return { res: res.data };
	} catch (error) {
		if (isAxiosError(error)) {
			console.error(error.message);
		}
		return { res: [] };
	}
};
