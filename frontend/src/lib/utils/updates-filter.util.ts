import type { SearchPaginationSortRequest } from '$lib/types/pagination.type';

export const updatesFilter = 'has_update';

export function ensureUpdatesFilter<T extends SearchPaginationSortRequest>(options: T): T {
	return {
		...options,
		filters: {
			...(options.filters ?? {}),
			updates: updatesFilter
		}
	};
}
