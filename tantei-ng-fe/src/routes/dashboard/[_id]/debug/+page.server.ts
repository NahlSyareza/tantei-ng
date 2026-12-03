import type { PageServerLoad } from './$types';
import { api } from '$lib/route';
import { isAxiosError } from 'axios';
import type { StudysetSchemaNG } from '$lib/schema';
import { redirect } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ params, cookies }) => {
    const _id = params._id;
    const token = cookies.get('token') ?? '';

    if (!token.length) {
        redirect(303, '/login');
    }

    try {
        interface Res {
            message: string;
            payload: StudysetSchemaNG;
        }

        const res = await api.get<Res>(`/east_of_all/${_id}`, {
            headers: {
                Authorization: 'Bearer ' + token
            }
        });

        return { _id, payload: { studyset: res.data.payload } };
    } catch (error) {
        if (isAxiosError(error)) {
            console.error(error.message);
        }

        return {};
    }
};
