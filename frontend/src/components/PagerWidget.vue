<script lang="ts" setup>
import { computed } from 'vue';
import type { Paging } from '@/types/Paging';

const props = defineProps<{
	paging: Paging<object>;
}>();

const pages = computed<number[]>((): number[] => {
	const result: number[] = [];
	for (let i = 1; i <= props.paging.last_page; i++) {
		result.push(i);
	}
	return result;
});

const emit = defineEmits<{
	change: [page: number];
}>();

function changePage(page: number): void {
	emit('change', page);
}
</script>

<template>
	<nav>
		<ul class="pagination justify-content-center mt-3">
			<li v-for="page in pages" :key="`page-${page}`" class="page-item">
				<a
					class="page-link"
					:class="{ active: page === paging.page }"
					href="javascript:void(0)"
					@click.prevent="changePage(page)">
					{{ page }}
				</a>
			</li>
		</ul>
	</nav>
</template>

<style lang="scss" scoped></style>
