<script lang="ts">
	import { api } from '$lib/aux/route';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';

	let emailInput: string = $state('');
	let passwordInput: string = $state('');

	async function attemptSignIn() {
		try {
			const res = await api.post(
				'/account/login',
				{
					email: emailInput,
					password: passwordInput
				},
				{
					withCredentials: true
				}
			);

			if (res.status == 200) {
				console.log(res.data);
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
		<div class="m-2 flex flex-col space-y-4 rounded-2xl bg-[#E6E3D1] p-4">
			<div class="flex items-center">
				<p class="text-2xl font-semibold">Sign In</p>
			</div>
			<div class="flex flex-col justify-center">
				<p class="font-semibold">Email</p>
				<input
					bind:value={emailInput}
					placeholder="name@email.com"
					class="h-8 w-70 border-b px-1 focus:outline-none"
				/>
			</div>
			<div class="flex flex-col justify-center">
				<p class="font-semibold">Password</p>
				<input
					bind:value={passwordInput}
					placeholder="password"
					class="h-8 w-70 border-b px-1 focus:outline-none"
				/>
			</div>
			<div class="flex items-end justify-center">
				<button onclick={attemptSignIn} class="h-14 cursor-pointer rounded-4xl bg-[#8a2e32] px-4"
					><p class="text-white">Sign In</p>
				</button>
			</div>
		</div>
	</div>
	<div class="flex-3"></div>
</div>
