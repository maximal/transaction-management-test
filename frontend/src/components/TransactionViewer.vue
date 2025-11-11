<script lang="ts" setup>
import type { Transaction, TransactionType } from '@/types/Transaction';
import { onMounted, ref, toRef, watch } from 'vue';
import axios, { type AxiosResponse } from 'axios';
import TransactionItem from './TransactionItem.vue';
import { API_BASE_URL } from '@/config';
import type { Paging } from '@/types/Paging';
import PagerWidget from './PagerWidget.vue';

const props = defineProps<{
	user: number;
	type: TransactionType | '';
}>();

const page = ref<number>(1);
const paging = ref<Paging<Transaction> | null>(null);

onMounted(() => {
	changePage(1);
});

watch(
	toRef(props, 'user'),
	(newUserId, oldUserId) => {
		if (newUserId !== oldUserId) {
			changePage(1);
		}
	},
	{ immediate: false },
);

watch(
	toRef(props, 'type'),
	(newType, oldType) => {
		if (newType !== oldType) {
			changePage(1);
		}
	},
	{ immediate: false },
);

function changePage(number: number): void {
	page.value = number;
	axios
		.get(
			props.type !== ''
				? `${API_BASE_URL}/api/v1/transactions?user_id=${props.user}&type=${props.type}&page=${page.value}`
				: `${API_BASE_URL}/api/v1/transactions?user_id=${props.user}&page=${page.value}`,
		)
		.then((response: AxiosResponse<Paging<Transaction>>) => {
			paging.value = response.data;
		});
}
</script>

<template>
	<section class="transactions my-3">
		<table v-if="paging" class="table table-sm table-hover table-responsive">
			<thead>
				<tr>
					<th>Type</th>
					<th class="text-end">Amount</th>
					<th class="text-end">Time</th>
				</tr>
			</thead>
			<tbody>
				<TransactionItem v-for="item of paging.data" :key="item.id" :item="item" />
			</tbody>
			<tfoot>
				<tr>
					<td :colspan="3">
						<PagerWidget :paging="paging" @change="changePage" />
					</td>
				</tr>
			</tfoot>
		</table>
		<div v-else class="text-center">
			<div class="spinner-border text-primary" role="status">
				<span class="visually-hidden">Loading...</span>
			</div>
		</div>
	</section>
</template>

<style lang="scss" scoped></style>
