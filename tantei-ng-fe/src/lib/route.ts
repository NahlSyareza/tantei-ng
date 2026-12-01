import axios from 'axios';

// export const api = axios.create({
//     baseURL: "https://tantei-ng-be.vercel.app",
//     withCredentials: true
// })

export const api = axios.create({
	// baseURL: 'http://127.0.0.1:28080',
	// baseURL: 'http://localhost:28080',
	// baseURL: 'http://192.168.18.16:28080',
	baseURL: 'https://tantei-ng-be.vercel.app',
	withCredentials: true
});
