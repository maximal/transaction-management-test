<script setup lang="ts">
import { ref } from 'vue';
import FooterWidget from './components/FooterWidget.vue';
import HeaderWidget from './components/HeaderWidget.vue';
import TransactionViewer from './components/TransactionViewer.vue';
import TransactionGenerator from './components/TransactionGenerator.vue';
import type { TransactionType } from './types/Transaction';

const userId = ref<number>(1);
const type = ref<TransactionType | ''>('');
const generatorShown = ref<boolean>(false);

function showGeneratorModal(): void {
	generatorShown.value = true;
}

function hideGeneratorModal(): void {
	generatorShown.value = false;
}

function transactionsGenerated(generatedUserId: number): void {
	if (generatedUserId !== userId.value) {
		//userId.value = undefined;
	}
}
</script>

<template>
	<header>
		<HeaderWidget />
	</header>

	<main class="container-fluid">
		<form class="mt-2">
			<div class="input-group d-flex justify-content-center">
				<div class="input-group-text">User ID</div>
				<input
					v-model="userId"
					type="number"
					class="form-control"
					placeholder="1 &le; ID &le; 99"
					:min="1"
					:max="99"
					autocomplete="off"
					data-1p-ignore
					data-bwignore
					title="User ID" />
				<select v-model="type" class="form-select" title="Transaction Type">
					<option value="">all</option>
					<option value="bet">bet</option>
					<option value="win">win</option>
				</select>
				<button
					class="btn btn-primary"
					data-bs-toggle="modal"
					data-bs-target="#transactionGenerator"
					@click.prevent="showGeneratorModal">
					Generate
				</button>
			</div>
		</form>

		<TransactionViewer :user="userId ?? 1" :type="type" />
	</main>

	<footer>
		<FooterWidget />
	</footer>

	<TransactionGenerator
		:shown="generatorShown"
		@close="hideGeneratorModal"
		@generated="transactionsGenerated" />
</template>

<style lang="scss" scoped>
input[type='number'] {
	max-width: 5rem;
}
select {
	max-width: 5rem;
}
</style>
