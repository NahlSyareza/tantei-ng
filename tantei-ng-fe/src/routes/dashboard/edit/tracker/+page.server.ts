import { redirect } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { api } from '$lib/route';
import type { StudysetSchema, TrackerSchema } from '$lib/schema';

export const load: PageServerLoad = async ({ parent }) => {
	const { token } = await parent();

	if (!token || !token.length) {
		redirect(303, '/login');
	}

	interface Data {
        payload: {
            tracker: TrackerSchema,
            owned_studyset: StudysetSchema[]
        }
    }
    
    const data : Data = {
        payload: {
            tracker: {
                _id: '',
                last_time: null,
                owner: '',
                refresh_type: '',
                remaining_sets: [],
                tracked_sets: [],
            },
            owned_studyset: []
        }
    } 

    try {
        interface Res {
            message: string;
            payload: StudysetSchema[]
        }
        
        const res = await api.get<Res>('/studyset/owned', {
            headers: {
                Authorization: 'Bearer ' + token
            }
        })
        
        data.payload.owned_studyset = res.data.payload
    } catch(e) {
        console.error(e)
    }

	try {
		interface Res {
			message: string;
			payload: TrackerSchema;
		}

		const res = await api.get<Res>('/tracker', { headers: { Authorization: 'Bearer ' + token } });
        
        data.payload.tracker = res.data.payload
	} catch (e) {
		console.error(e);
	}

	return {...data};
};
