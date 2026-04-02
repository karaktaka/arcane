import { rbacService } from '$lib/services/rbac-service';
import { queryKeys } from '$lib/query/query-keys';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ parent, params }) => {
	const { queryClient } = await parent();

	const rbac = await queryClient.fetchQuery({
		queryKey: queryKeys.rbac.overview(),
		queryFn: () => rbacService.getOverview()
	});

	return {
		rbac,
		bundleId: params.id
	};
};
