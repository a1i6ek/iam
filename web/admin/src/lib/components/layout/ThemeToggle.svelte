<script lang="ts">
	import { COOKIES } from '#lib/brand.js';
	import { ThemeToggle } from '#lib/ui/index.js';
	import { rememberChoice } from '#lib/utils/cookies.js';
</script>

<ThemeToggle onchoose={(theme) => rememberChoice(COOKIES.theme, theme)} />
