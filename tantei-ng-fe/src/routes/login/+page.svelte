<script lang="ts">
	import { api } from '$lib/route';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';

	let { data } = $props();

	let emailInput: string = $state('');
	let passwordInput: string = $state('');

	async function attemptSignIn() {
		try {
			interface Res {
				message: string;
				token: string;
			}

			const res = await api.post<Res>(
				'/account/login',
				{
					email: emailInput,
					password: passwordInput
				},
				{
					withCredentials: true
				}
			);

			if (data.isMobile) {
				document.cookie = `token=${res.data.token}; Path=/; Max-Age=1800; SameSite=Lax; Secure`;
			}

			goto(resolve('/dashboard'));
		} catch (e) {
			console.error(e);
		}
	}
</script>

<div class="flex flex-1">
	<div class="flex-3"></div>
	<div class="flex flex-4 items-center justify-center">
		<div class="m-2 flex flex-col space-y-6 rounded-2xl bg-[#E6E3D1] p-4">
			<p class="text-2xl font-semibold">Login</p>
			<div class="flex flex-col justify-center space-y-2">
				<p class="font-semibold">Email</p>
				<input
					bind:value={emailInput}
					placeholder="name@email.com"
					class="w-70 border-b px-1 focus:outline-none"
				/>
			</div>
			<div class="flex flex-col justify-center space-y-2">
				<p class="font-semibold">Password</p>
				<input
					bind:value={passwordInput}
					placeholder="password"
					class="w-70 border-b px-1 focus:outline-none"
				/>
			</div>
			<div class="flex items-end justify-center">
				<button onclick={attemptSignIn} class="cursor-pointer rounded-4xl bg-[#8a2e32] px-4 py-2">
					<p class="text-white">Sign In</p>
				</button>
			</div>
		</div>
	</div>
	<div class="flex-3"></div>
</div>
