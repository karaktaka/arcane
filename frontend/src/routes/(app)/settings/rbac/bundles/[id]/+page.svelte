<script lang="ts">
	import BundleEditorPage from '../../bundle-editor-page.svelte';

	let { data } = $props();
</script>

<BundleEditorPage {data} bundleId={data.bundleId} />
