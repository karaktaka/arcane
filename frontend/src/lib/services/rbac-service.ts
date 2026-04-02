import BaseAPIService from './api-service';
import type { AuthorizationRole, RoleGroup } from '$lib/types/authorization.type';
import type { RBACOverview } from '$lib/types/rbac.type';

class RBACService extends BaseAPIService {
	async getOverview(): Promise<RBACOverview> {
		return this.handleResponse(this.api.get('/rbac'));
	}

	async createRole(role: AuthorizationRole): Promise<AuthorizationRole> {
		return this.handleResponse(this.api.post('/rbac/roles', role));
	}

	async updateRole(roleId: string, role: AuthorizationRole): Promise<AuthorizationRole> {
		return this.handleResponse(this.api.put(`/rbac/roles/${roleId}`, role));
	}

	async deleteRole(roleId: string): Promise<void> {
		await this.api.delete(`/rbac/roles/${roleId}`);
	}

	async createBundle(bundle: RoleGroup): Promise<RoleGroup> {
		return this.handleResponse(this.api.post('/rbac/bundles', bundle));
	}

	async updateBundle(bundleId: string, bundle: RoleGroup): Promise<RoleGroup> {
		return this.handleResponse(this.api.put(`/rbac/bundles/${bundleId}`, bundle));
	}

	async deleteBundle(bundleId: string): Promise<void> {
		await this.api.delete(`/rbac/bundles/${bundleId}`);
	}
}

export const rbacService = new RBACService();
