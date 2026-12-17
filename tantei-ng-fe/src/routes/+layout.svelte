<script lang="ts">
	import './layout.css';
	import logo from '$lib/assets/meitanteisan.svg';
	import { resolve } from '$app/paths';
	import { afterNavigate, beforeNavigate } from '$app/navigation';
	import InfoBox from '$lib/components/InfoBox.svelte';

	let { data, children } = $props();

	let isLoading = $state(false);

	beforeNavigate(() => {
		// console.log('BefNav');
		isLoading = true;
	});

	afterNavigate(() => {
		// console.log('AfNav');
		isLoading = false;
	});

	let showMobileMenu = $state(false);

	let meitanteisan = '名探偵さん';

	function mobileMenuToggle() {
		showMobileMenu = !showMobileMenu;
	}
</script>

<svelte:head><link rel="icon" href={logo} /></svelte:head>
{#if data.isMobile}
	<meta name="viewport" content="width=720" />
{/if}

<meta />
<main class="relative flex min-h-screen w-full flex-col bg-[#FFFFEF] font-noto-sans-jp">
	{#if data.isMobile}
		{#if showMobileMenu}
			<div class="fixed h-full w-screen flex-2 bg-gray-400/50" onclick={mobileMenuToggle}></div>
			<button
				onclick={mobileMenuToggle}
				class="fixed flex h-full w-1/2 flex-1 flex-col items-start space-y-12 bg-[#83151b] p-4 text-white"
			>
				<a href={resolve('/')} class="text-4xl">
					{meitanteisan}
				</a>
				<a href={resolve('/dashboard')} class="text-2xl font-semibold">Dashboard</a>
				<a href={resolve('/register')} class="text-2xl font-semibold">Register</a>
				<a href={resolve('/login')} class="text-2xl font-semibold">Login</a>
			</button>
		{/if}
		<div class="flex h-24 w-full bg-[#B94047] p-2">
			<button
				class="flex h-full flex-1 items-center justify-start space-x-2"
				onclick={mobileMenuToggle}
			>
				<p class="font-noto-sans-jp text-4xl text-white">{meitanteisan}</p>
			</button>
		</div>
	{:else}
		<div class="relative flex h-24 w-full bg-[#B94047]">
			<a href={resolve('/')} class="relative flex h-full w-[50%] justify-start">
				<img src={logo} alt="meitanteisan.svg" class="mx-2 my-auto h-18" />
				<p class="mx-2 my-auto font-noto-sans-jp text-4xl text-white">
					{meitanteisan}
				</p>
			</a>
			<div class="relative flex h-full w-[50%] justify-end">
				<a
					href={resolve('/dashboard')}
					class="mx-4 my-auto flex h-14 cursor-pointer items-center justify-center rounded-4xl bg-[#8a2e32] px-4"
				>
					<p class="font-noto-sans text-white">Dashboard</p>
				</a>
				<a
					href={resolve('/register')}
					class="mx-4 my-auto flex h-14 cursor-pointer items-center justify-center rounded-4xl bg-[#8a2e32] px-4"
				>
					<p class="font-noto-sans text-white">Register</p>
				</a>
				<a
					href={resolve('/login')}
					class="mx-4 my-auto flex h-14 cursor-pointer items-center justify-center rounded-4xl bg-[#8a2e32] px-4"
					><p class="font-noto-sans text-white">Login</p>
				</a>
			</div>
		</div>
	{/if}

	{#if isLoading}
		<div class="fixed h-screen w-screen bg-gray-500/75"></div>
	{/if}

	<InfoBox />

	{@render children()}

	<div class="flex h-20 items-center justify-center bg-[#264348]">
		<p class="font-noto-sans text-sm text-white">© Eszaray 2026</p>
	</div>
</main>
