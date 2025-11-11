<script lang="ts" setup>
import { API_BASE_URL } from '@/config';
import axios from 'axios';
import { ref } from 'vue';

const props = defineProps<{
	shown: boolean;
}>();

const emit = defineEmits<{
	close: [];
	generated: [userId: number];
}>();

interface Form {
	user_id: number;
	count: number;
}

const show = ref<boolean>(props.shown);
const form = ref<Form>({ user_id: 0, count: 10 });
const submitting = ref<boolean>(false);
const success = ref<boolean>(false);
const errorText = ref<string>('');

function close(): void {
	show.value = false;
	emit('close');
}

function generateTransactions(): void {
	submitting.value = true;
	success.value = false;
	errorText.value = '';
	axios
		.post(`${API_BASE_URL}/api/v1/transactions`, form.value)
		.then(() => {
			errorText.value = '';
			success.value = true;
			emit('generated', form.value.user_id);
		})
		.catch((error) => {
			errorText.value = error.response.data.error ?? error.response.message;
		})
		.finally(() => {
			submitting.value = false;
		});
}
</script>

<template>
	<!-- Modal -->
	<div
		class="modal"
		:class="{ 'd-flex': shown }"
		id="transactionGenerator"
		tabindex="-1"
		aria-labelledby="exampleModalLabel"
		aria-hidden="true">
		<div class="modal-dialog">
			<form @submit.prevent="generateTransactions" class="modal-content">
				<div class="modal-header">
					<h1 class="modal-title fs-5" id="exampleModalLabel">Transactions Generator</h1>
					<button
						type="button"
						class="btn-close"
						data-bs-dismiss="modal"
						aria-label="Close"
						@click.prevent="close" />
				</div>
				<div class="modal-body">
					<div class="mb-2">
						<label for="user_id" class="form-label">User ID</label>
						<input
							v-model="form.user_id"
							type="number"
							class="form-control"
							id="user_id"
							name="user_id"
							:min="0"
							:max="99"
							autocomplete="off"
							data-1p-ignore
							data-bwignore />
						<div class="form-text"></div>
					</div>
					<div class="mb-2">
						<label for="count" class="form-label">Transactions Count</label>
						<input
							v-model="form.count"
							type="number"
							class="form-control"
							id="count"
							name="count"
							:min="1"
							:max="100"
							autocomplete="off"
							data-1p-ignore
							data-bwignore />
						<div class="form-text"></div>
						<div v-if="errorText !== ''" class="form-text text-danger">
							{{ errorText }}
						</div>
						<div v-else-if="success" class="form-text text-success">
							<i class="bi bi-check-lg" />
							Done
						</div>
					</div>
				</div>
				<div class="modal-footer">
					<button
						type="button"
						class="btn btn-secondary"
						data-bs-dismiss="modal"
						@click.prevent="close">
						Close
					</button>
					<button type="submit" class="btn btn-primary" :disabled="submitting">
						<span
							v-if="submitting"
							class="spinner-border spinner-border-sm"
							aria-hidden="true" />
						Generate Random
					</button>
				</div>
			</form>
		</div>
	</div>
</template>

<style lang="scss" scoped>
.modal {
	background-color: rgba(0 0 0 / 50%);

	.modal-content {
		width: 300px;
	}
}
</style>
