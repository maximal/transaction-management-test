export interface Paging<T> {
	data: T[];
	page: number;
	per_page: number;
	last_page: number;
	total: number;
}
