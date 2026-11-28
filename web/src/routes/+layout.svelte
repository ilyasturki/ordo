<script lang="ts">
	import '../app.css';
	import { loadAnalytics } from '#lib/analytics.ts';

	let { children } = $props();

	$effect(() => loadAnalytics());
</script>

{@render children()}
