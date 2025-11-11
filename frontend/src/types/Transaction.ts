export interface Transaction {
	id: string;
	user_id: number;
	amount: number;
	type: TransactionType;
	time: string;
}

export type TransactionType = 'bet' | 'win';
