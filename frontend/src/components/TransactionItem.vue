<script lang="ts" setup>
import type { Transaction } from '@/types/Transaction';
import TimeWidget from './TimeWidget.vue';
import AmountWidget from './AmountWidget.vue';
defineProps<{
	item: Transaction;
}>()
</script>

<template>
	<tr :class="{ 'table-success': item.type === 'win', 'table-info': item.type === 'bet' }">
		<td>{{ item.type }}</td>
		<td class="text-end"><AmountWidget :value="item.amount" /></td>
		<td class="text-end"><TimeWidget :time="item.time"/></td>
	</tr>
</template>

<style lang="scss" scoped></style>
