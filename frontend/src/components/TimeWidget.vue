<script lang="ts" setup>
import { ref } from 'vue';

const props = defineProps<{
	time: string;
}>();

const typed = ref<Date>(new Date(props.time));
</script>

<template>
	<time :datetime="typed.toISOString()" :title="typed.toISOString()">{{ typed.toLocaleString() }}</time>
</template>

<style lang="scss" scoped></style>
