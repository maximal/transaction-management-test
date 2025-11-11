<script lang="ts" setup>
import { computed } from 'vue';

const props = defineProps<{
	value: number;
}>();

const int = computed<string>((): string => {
	return Math.floor(props.value / 100).toLocaleString();
});

const frac = computed<string>((): string => {
	const frac = props.value % 100;
	return (frac > 10 ? '' : '0') + frac;
});
</script>

<template>
	<span class="amount"
		><span class="int">{{ int }}</span
		><span class="separator">.</span><span class="frac">{{ frac }}</span></span
	>
</template>

<style lang="scss" scoped>
.separator, .frac {
	opacity: 0.5;
	font-size: 80%;
}
</style>
