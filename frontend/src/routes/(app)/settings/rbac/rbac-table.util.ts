import type { Paginated, SearchPaginationSortRequest } from '$lib/types/pagination.type';

type SortableValue = string | number | boolean | null | undefined;

export function buildLocalPage<T extends { id: string }>(
	items: T[],
	options: SearchPaginationSortRequest,
	searchText: (item: T) => string,
	getSortValue: (item: T, column: string) => SortableValue
): Paginated<T> {
	const search = options.search?.trim().toLowerCase() ?? '';
	const page = Math.max(1, options.pagination?.page ?? 1);
	const limit = Math.max(1, options.pagination?.limit ?? 20);

	let filtered = [...items];
	if (search) {
		filtered = filtered.filter((item) => searchText(item).toLowerCase().includes(search));
	}

	const sortColumn = options.sort?.column;
	if (sortColumn) {
		const direction = options.sort?.direction === 'desc' ? -1 : 1;
		filtered.sort((a, b) => compareValues(getSortValue(a, sortColumn), getSortValue(b, sortColumn)) * direction);
	}

	const totalItems = filtered.length;
	const totalPages = Math.max(1, Math.ceil(totalItems / limit));
	const currentPage = Math.min(page, totalPages);
	const start = (currentPage - 1) * limit;
	const data = filtered.slice(start, start + limit);

	return {
		data,
		pagination: {
			totalPages,
			totalItems,
			currentPage,
			itemsPerPage: limit
		}
	};
}

function compareValues(a: SortableValue, b: SortableValue): number {
	if (a == null && b == null) return 0;
	if (a == null) return 1;
	if (b == null) return -1;

	if (typeof a === 'number' && typeof b === 'number') {
		return a - b;
	}

	if (typeof a === 'boolean' && typeof b === 'boolean') {
		return Number(a) - Number(b);
	}

	return String(a).localeCompare(String(b), undefined, { sensitivity: 'base', numeric: true });
}
