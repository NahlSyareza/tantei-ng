import axios from 'axios';
import { dev } from '$app/environment';

// export const api = axios.create({
//     baseURL: "https://tantei-ng-be.vercel.app",
//     withCredentials: true
// })

export const api = axios.create({
	// baseURL: 'http://127.0.0.1:28080',
	baseURL: dev ? 'http://127.0.0.1:28080' : 'https://tantei-ng-be-v2.vercel.app',
	withCredentials: true
});
