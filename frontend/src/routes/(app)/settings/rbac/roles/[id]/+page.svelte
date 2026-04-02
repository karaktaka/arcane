<script lang="ts">
	import RoleEditorPage from '../../role-editor-page.svelte';

	let { data } = $props();
</script>

<RoleEditorPage {data} roleId={data.roleId} />
