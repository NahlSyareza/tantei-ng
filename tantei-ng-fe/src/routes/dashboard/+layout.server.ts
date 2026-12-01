import { redirect } from '@sveltejs/kit';
import type { LayoutServerLoad } from './$types';
import type { JWTSchema } from '$lib/schema';
import { api } from '$lib/route';

export const load: LayoutServerLoad = async ({ cookies }) => {
	const token = cookies.get('token') ?? '';
	
	console.log(`Layout Token: ${token}`)

	if (!token.length) {
		redirect(303, '/login');
	}

	try {
		interface Res {
			message: string;
			payload: JWTSchema;
		}

		const res = await api.get<Res>('/account/verify', {
			headers: { Authorization: 'Bearer ' + token }
		});

		return { token, user: res.data.payload };

		// data.user = res.data.payload;
	} catch (e) {
		console.error(e);
		redirect(303, '/');

		return {};
	}
};
