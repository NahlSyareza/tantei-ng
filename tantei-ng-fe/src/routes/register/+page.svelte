<script lang="ts">
	import HidePassword from '$lib/assets/HidePassword.svelte';
	import ShowPassword from '$lib/assets/ShowPassword.svelte';
	import { api } from '$lib/route';

	let nameInput = $state('');
	let emailInput: string = $state('');
	let passwordInput: string = $state('');

	let showPassword = $state(false);

	let isLoading = $state(false);

	async function attemptRegister() {
		isLoading = true;

		try {
			await api.post('/account/register', {
				name: nameInput,
				email: emailInput,
				password: passwordInput
			});
		} catch (e) {
			console.error(e);
		}

		isLoading = false;
	}
</script>

{#if isLoading}
	<div class="fixed h-screen w-screen bg-gray-500/75"></div>
{/if}

<div class="flex flex-1 flex-col">
	<div class="flex-3"></div>
	<div class="flex flex-4 items-center justify-center">
		<div class="m-2 flex w-80 flex-col space-y-6 rounded-2xl bg-[#E6E3D1] p-4">
			<p class="text-2xl font-semibold">Register</p>
			<div class="flex flex-col justify-center space-y-2">
				<p class="font-semibold">name</p>
				<input
					bind:value={nameInput}
					placeholder="Name"
					class="w-full border-b px-1 focus:outline-none"
				/>
			</div>
			<div class="flex flex-col justify-center space-y-2">
				<p class="font-semibold">Email</p>
				<input
					bind:value={emailInput}
					placeholder="Email"
					class="w-full border-b px-1 focus:outline-none"
				/>
			</div>
			<div class="flex flex-col justify-center space-y-2">
				<p class="font-semibold">Password</p>
				<div class="flex w-full">
					<input
						bind:value={passwordInput}
						placeholder="Password"
						class="w-full border-b px-1 focus:outline-none"
						type={showPassword ? 'text' : 'password'}
					/>
					<label>
						<input type="checkbox" bind:checked={showPassword} class="sr-only" />
						{#if showPassword}
							<ShowPassword width="25" height="25" />
						{:else}
							<HidePassword width="25" height="25" />
						{/if}
					</label>
				</div>
			</div>
			<div class="flex items-end justify-center">
				<button onclick={attemptRegister} class="cursor-pointer rounded-4xl bg-[#8a2e32] px-4 py-2">
					<p class="text-white">Register</p>
				</button>
			</div>
		</div>
	</div>
	<div class="flex-3"></div>
</div>
